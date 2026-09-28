package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

// UnitFailure 失败用例明细（修复闭环）。
type UnitFailure struct {
	Package string
	Test    string
	File    string
	Line    int
	Elapsed float64
	Output  string
	FixHint string
}

// unitMetrics 与平台 unit_test 证据字段对齐。
type unitMetrics struct {
	Total      int
	Passed     int
	Failed     int
	Skipped    int
	PassRate   float64
	DurationMs int64
	Failures   []UnitFailure
	Cases      []common.UnitCase // 含通过/失败/跳过，供产品报告列表
}

const maxUnitCases = 500

type goTestEvent struct {
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Elapsed float64 `json:"Elapsed"`
	Output  string  `json:"Output"`
}

// parseGoTestJSON 解析 `go test -json` 的 NDJSON。
func parseGoTestJSON(r io.Reader) (unitMetrics, error) {
	var m unitMetrics
	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 4*1024*1024)

	var maxElapsed float64
	outBuf := map[string]*strings.Builder{} // package\x00test -> output
	keyOf := func(pkg, test string) string { return pkg + "\x00" + test }

	appendCase := func(c common.UnitCase) {
		if len(m.Cases) >= maxUnitCases {
			return
		}
		m.Cases = append(m.Cases, c)
	}

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev goTestEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		if ev.Test != "" && strings.EqualFold(ev.Action, "output") && ev.Output != "" {
			k := keyOf(ev.Package, ev.Test)
			b := outBuf[k]
			if b == nil {
				b = &strings.Builder{}
				outBuf[k] = b
			}
			if b.Len() < 4000 {
				b.WriteString(ev.Output)
			}
			continue
		}
		if ev.Test == "" {
			if ev.Elapsed > maxElapsed {
				maxElapsed = ev.Elapsed
			}
			continue
		}
		switch strings.ToLower(ev.Action) {
		case "pass":
			m.Passed++
			m.Total++
			appendCase(common.UnitCase{
				Package: ev.Package,
				Test:    ev.Test,
				Status:  "pass",
				Elapsed: ev.Elapsed,
			})
		case "fail":
			m.Failed++
			m.Total++
			out := ""
			if b := outBuf[keyOf(ev.Package, ev.Test)]; b != nil {
				out = strings.TrimSpace(b.String())
				if len(out) > 1200 {
					out = out[:1200] + "…"
				}
			}
			hint := unitFixHint(ev.Package, ev.Test, out)
			m.Failures = append(m.Failures, UnitFailure{
				Package: ev.Package,
				Test:    ev.Test,
				Elapsed: ev.Elapsed,
				Output:  out,
				FixHint: hint,
			})
			appendCase(common.UnitCase{
				Package: ev.Package,
				Test:    ev.Test,
				Status:  "fail",
				Elapsed: ev.Elapsed,
				Output:  out,
				FixHint: hint,
			})
		case "skip":
			m.Skipped++
			m.Total++
			appendCase(common.UnitCase{
				Package: ev.Package,
				Test:    ev.Test,
				Status:  "skip",
				Elapsed: ev.Elapsed,
			})
		}
		if ev.Elapsed > 0 {
			m.DurationMs += int64(ev.Elapsed * 1000)
		}
	}
	if err := sc.Err(); err != nil {
		return m, err
	}
	if m.DurationMs == 0 && maxElapsed > 0 {
		m.DurationMs = int64(maxElapsed * 1000)
	}
	m.PassRate = passRate(m.Passed, m.Total)
	return m, nil
}

func unitFixHint(pkg, test, output string) string {
	base := fmt.Sprintf("在包 %s 修复用例 %s：本地执行 `go test %s -run '^%s$' -v` 复现", pkg, test, pkg, test)
	low := strings.ToLower(output)
	switch {
	case strings.Contains(low, "nil pointer") || strings.Contains(low, "invalid memory"):
		return base + "；先查空指针/未初始化依赖"
	case strings.Contains(low, "timeout") || strings.Contains(low, "deadline"):
		return base + "；检查是否死锁、阻塞或测试超时过短"
	case strings.Contains(low, "want") && strings.Contains(low, "got"):
		return base + "；对照断言 want/got，修正业务逻辑或期望值"
	case strings.Contains(low, "not equal") || strings.Contains(low, "assertequal"):
		return base + "；核对期望值与实际返回"
	default:
		return base + "；根据失败输出定位断言/依赖，修完再跑全量确认 pass_rate 回升"
	}
}

func passRate(passed, total int) float64 {
	if total <= 0 {
		return 1.0
	}
	return float64(passed) / float64(total)
}

func (m unitMetrics) summary() string {
	return fmt.Sprintf("tests total=%d passed=%d failed=%d skipped=%d pass_rate=%.2f duration=%s",
		m.Total, m.Passed, m.Failed, m.Skipped, m.PassRate, time.Duration(m.DurationMs)*time.Millisecond)
}

func (m unitMetrics) status() string {
	if m.Failed > 0 {
		return "failed"
	}
	return "succeeded"
}

func (m unitMetrics) extra() map[string]any {
	return map[string]any{
		"total":       m.Total,
		"passed":      m.Passed,
		"failed":      m.Failed,
		"skipped":     m.Skipped,
		"pass_rate":   m.PassRate,
		"duration_ms": m.DurationMs,
	}
}

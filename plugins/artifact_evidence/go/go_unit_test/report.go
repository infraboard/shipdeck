package main

import (
	"github.com/infraboard/shipdeck/plugins/artifact_evidence/common"
)

func buildUnitProductReport(cfg common.ReportConfig, m unitMetrics) common.UnitProductReport {
	hint := "全部通过。下方「通过」页可核对跑过哪些用例；改代码后本地 `go test ./...` 再推送。"
	if m.Failed > 0 {
		hint = "优先修失败用例：按提示本地复现 → 修断言/逻辑 → 再跑流水线，确认 failed 降为 0、pass_rate 回升。"
	}
	failures := make([]common.UnitFailure, 0, len(m.Failures))
	for _, f := range m.Failures {
		failures = append(failures, common.UnitFailure{
			Package: f.Package,
			Test:    f.Test,
			File:    f.File,
			Line:    f.Line,
			Elapsed: f.Elapsed,
			Output:  f.Output,
			FixHint: f.FixHint,
		})
	}
	return common.UnitProductReport{
		Tool:       cfg.Tool,
		RepoURL:    cfg.RepoURL,
		GitSHA:     cfg.GitSHA,
		GitRef:     cfg.GitRef,
		Total:      m.Total,
		Passed:     m.Passed,
		Failed:     m.Failed,
		Skipped:    m.Skipped,
		PassRate:   m.PassRate,
		DurationMs: m.DurationMs,
		Failures:   failures,
		Cases:      append([]common.UnitCase(nil), m.Cases...),
		Hint:       hint,
	}
}

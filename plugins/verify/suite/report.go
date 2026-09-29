package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const suiteReportLogLimit = 32 * 1024

type suiteCase struct {
	Name      string `json:"name"`
	Method    string `json:"method"`
	URL       string `json:"url"`
	Expect    string `json:"expect"`
	Actual    string `json:"actual"`
	Passed    bool   `json:"passed"`
	ElapsedMs int    `json:"elapsed_ms"`
	Detail    string `json:"detail,omitempty"`
}

// attachSuiteReport 读套件写下的用例和日志。没有这两份文件时保持原来的摘要。
func attachSuiteReport(dir string, body EvidenceBody) EvidenceBody {
	cases, log := readSuiteReport(dir)
	if len(cases) == 0 && log == "" {
		return body
	}
	if body.Payload == nil {
		body.Payload = map[string]any{}
	}
	if len(cases) > 0 {
		passed, failed := 0, 0
		for _, item := range cases {
			if item.Passed {
				passed++
			} else {
				failed++
			}
		}
		summary := fmt.Sprintf("通过 %d，失败 %d", passed, failed)
		body.Summary = summary
		body.Payload["report"] = summary
		body.Payload["cases"] = cases
	}
	return body
}

// writeSuiteTranscript 把每次请求的命令和响应写到插件标准输出，任务终端里的这段就是执行日志。
func writeSuiteTranscript(w io.Writer, dir string) {
	if w == nil {
		return
	}
	cases, log := readSuiteReport(dir)
	if len(cases) == 0 && strings.TrimSpace(log) == "" {
		return
	}
	fmt.Fprintln(w, "----- suite cases -----")
	for _, item := range cases {
		mark := "PASS"
		if !item.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "%s %s %s %s %s elapsed_ms=%d\n", mark, item.Name, item.Method, item.URL, item.Actual, item.ElapsedMs)
		if item.Detail != "" {
			fmt.Fprintf(w, "  %s\n", item.Detail)
		}
	}
	if strings.TrimSpace(log) != "" {
		fmt.Fprintln(w, "----- suite log -----")
		fmt.Fprintln(w, log)
	}
}

func readSuiteReport(dir string) ([]suiteCase, string) {
	cases := readSuiteCases(filepath.Join(dir, "shipdeck-verify-cases.tsv"))
	log := readSuiteLog(filepath.Join(dir, "shipdeck-verify.log"))
	return cases, log
}

func readSuiteCases(path string) []suiteCase {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var cases []suiteCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 7 {
			continue
		}
		elapsed, _ := strconv.Atoi(strings.TrimSpace(cols[6]))
		item := suiteCase{
			Name:      strings.TrimSpace(cols[0]),
			Method:    strings.TrimSpace(cols[1]),
			URL:       strings.TrimSpace(cols[2]),
			Expect:    strings.TrimSpace(cols[3]),
			Actual:    strings.TrimSpace(cols[4]),
			Passed:    strings.TrimSpace(cols[5]) == "1",
			ElapsedMs: elapsed,
		}
		if len(cols) > 7 {
			item.Detail = strings.TrimSpace(cols[7])
		}
		if item.Name == "" && item.URL == "" {
			continue
		}
		cases = append(cases, item)
	}
	return cases
}

func readSuiteLog(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > suiteReportLogLimit {
		text = text[:suiteReportLogLimit]
	}
	return text
}

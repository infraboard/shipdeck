package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// installCurlTrace 在套件目录前插入一个 curl。仓库脚本自己的 curl 会把命令和响应记进报告文件，任务终端再把这份文件打出来。
func installCurlTrace(dir, kind string, env []string) ([]string, error) {
	bin := filepath.Join(dir, ".shipdeck-bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return env, err
	}
	exe, err := os.Executable()
	if err != nil {
		return env, err
	}
	script := "#!/bin/sh\n" +
		"export SUITE_CURL_SHIM=1\n" +
		"export SUITE_REPORT_DIR=" + shQuote(dir) + "\n" +
		"export SUITE_TRACK_KIND=" + shQuote(kind) + "\n" +
		"exec " + shQuote(exe) + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "curl"), []byte(script), 0o755); err != nil {
		return env, err
	}
	_ = os.WriteFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"), nil, 0o644)
	_ = os.WriteFile(filepath.Join(dir, "shipdeck-verify.log"), nil, 0o644)
	return prependPath(env, bin), nil
}

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func prependPath(env []string, dir string) []string {
	prefix := dir + string(os.PathListSeparator)
	out := make([]string, 0, len(env)+1)
	found := false
	for _, item := range env {
		k, v, ok := strings.Cut(item, "=")
		if ok && k == "PATH" {
			out = append(out, "PATH="+prefix+v)
			found = true
			continue
		}
		out = append(out, item)
	}
	if !found {
		out = append(out, "PATH="+prefix+"/usr/bin")
	}
	return out
}

func runCurlShim(args []string) int {
	real := realCurl()
	if real == "" {
		fmt.Fprintln(os.Stderr, "curl not found")
		return 127
	}
	call, rewritten, bodyPath := rewriteCurlArgs(args)
	if bodyPath != "" {
		defer os.Remove(bodyPath)
	}
	header, err := os.CreateTemp("", "suite-curl-hdr-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "curl trace: %v\n", err)
		return 1
	}
	header.Close()
	defer os.Remove(header.Name())
	rewritten = append([]string{"-D", header.Name()}, rewritten...)

	cmd := exec.Command(real, rewritten...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdout)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)
	started := time.Now()
	err = cmd.Run()
	elapsed := time.Since(started)
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			code = 1
		}
	}
	body := ""
	if bodyPath != "" {
		raw, _ := os.ReadFile(bodyPath)
		body = string(raw)
	} else {
		body = stdout.String()
	}
	status := httpStatus(header.Name())
	if status == "" {
		status = "000"
	}
	recordCurl(call, args, status, body, stderr.String(), elapsed, code == 0)
	return code
}

func realCurl() string {
	for _, path := range []string{"/usr/bin/curl", "/usr/local/bin/curl"} {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path
		}
	}
	return ""
}

type curlCall struct {
	method   string
	url      string
	failHard bool
	hasData  bool
}

func rewriteCurlArgs(args []string) (curlCall, []string, string) {
	call := curlCall{method: "GET"}
	var rewritten []string
	var positionals []string
	bodyPath := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			positionals = append(positionals, a)
			continue
		}
		flags, attached, hasAttached := expandCurlFlag(a)
		for n, name := range flags {
			value := ""
			hasValue := false
			if n == len(flags)-1 && hasAttached {
				value = attached
				hasValue = true
			} else if curlTakesValue(name) {
				if i+1 < len(args) {
					i++
					value = args[i]
					hasValue = true
				}
			}
			switch name {
			case "-f", "--fail", "--fail-with-body":
				call.failHard = true
			case "-X", "--request":
				if hasValue {
					call.method = strings.ToUpper(value)
				}
			case "-d", "--data", "--data-raw", "--data-binary", "--data-ascii", "--data-urlencode":
				call.hasData = true
			case "-o", "--output":
				if hasValue && (value == "/dev/null" || value == os.DevNull) {
					f, err := os.CreateTemp("", "suite-curl-body-*")
					if err == nil {
						f.Close()
						bodyPath = f.Name()
						value = bodyPath
					}
				}
			}
			rewritten = append(rewritten, name)
			if hasValue {
				rewritten = append(rewritten, value)
			}
		}
	}
	if call.method == "GET" && call.hasData {
		call.method = "POST"
	}
	if len(positionals) > 0 {
		call.url = positionals[len(positionals)-1]
	}
	rewritten = append(rewritten, positionals...)
	return call, rewritten, bodyPath
}

func expandCurlFlag(a string) (flags []string, attached string, hasAttached bool) {
	if strings.HasPrefix(a, "--") {
		name, value, ok := strings.Cut(a, "=")
		return []string{name}, value, ok
	}
	if len(a) > 2 && curlTakesValue("-"+a[1:2]) {
		return []string{a[:2]}, a[2:], true
	}
	for _, r := range a[1:] {
		flags = append(flags, "-"+string(r))
	}
	return flags, "", false
}

func curlTakesValue(name string) bool {
	switch name {
	case "-o", "--output", "-w", "--write-out", "-X", "--request", "-H", "--header",
		"-d", "--data", "--data-raw", "--data-binary", "--data-ascii", "--data-urlencode",
		"-m", "--max-time", "--connect-timeout", "-D", "--dump-header", "-A", "--user-agent",
		"-e", "--referer", "-u", "--user", "-b", "--cookie", "--url", "--retry", "--retry-delay":
		return true
	default:
		return false
	}
}

func httpStatus(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "HTTP/") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			return fields[1]
		}
	}
	return ""
}

var curlSecret = regexp.MustCompile(`(?i)(password|secret|api_key)=[^&\s]*`)

func redactCurl(s string) string {
	return curlSecret.ReplaceAllString(s, "$1=<redacted>")
}

func recordCurl(call curlCall, args []string, status, body, errText string, elapsed time.Duration, curlOK bool) {
	dir := strings.TrimSpace(os.Getenv("SUITE_REPORT_DIR"))
	if dir == "" {
		dir = "."
	}
	kind := strings.TrimSpace(os.Getenv("SUITE_TRACK_KIND"))
	body = redactCurl(body)
	errText = redactCurl(strings.TrimSpace(errText))
	snippet := oneLine(body, 180)
	ms := int(elapsed / time.Millisecond)
	passed := curlPassed(kind, status, body, call.failHard, curlOK)
	name := curlCaseName(kind, nextCaseNumber(dir))
	expect := "服务有响应（2xx、3xx，或 404/405）"
	if kind == "security" {
		expect = "服务有响应，且正文没有 password=、secret=、api_key="
	}
	actual := "HTTP " + status
	detail := ""
	if snippet != "" {
		detail = "响应：" + snippet
	} else if errText != "" {
		detail = oneLine(errText, 180)
	}
	if !passed && status != "000" && status != "" && !httpAccepted(status) {
		detail = strings.TrimSpace("HTTP " + status + "，入口没有打到本次发布的服务。 " + detail)
	}
	line := strings.Join([]string{
		tsv(name), tsv(call.method), tsv(call.url), tsv(expect), tsv(actual),
		passedBit(passed), strconv.Itoa(ms), tsv(detail),
	}, "\t")
	_ = appendFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"), line+"\n")
	var log bytes.Buffer
	fmt.Fprintf(&log, "$ curl %s\n%s %dms\n", redactCurl(strings.Join(args, " ")), actual, ms)
	if snippet != "" {
		fmt.Fprintf(&log, "%s\n", snippet)
	}
	if errText != "" {
		fmt.Fprintf(&log, "%s\n", oneLine(errText, 400))
	}
	fmt.Fprintln(&log)
	_ = appendFile(filepath.Join(dir, "shipdeck-verify.log"), log.String())
}

func curlPassed(kind, status, body string, failHard, curlOK bool) bool {
	if status == "" || status == "000" {
		return false
	}
	if kind == "security" {
		if failHard && !curlOK {
			return false
		}
		if !httpAccepted(status) {
			return false
		}
		return !curlSecret.MatchString(body)
	}
	if failHard {
		return curlOK && httpAccepted(status)
	}
	return httpAccepted(status)
}

func httpAccepted(code string) bool {
	if code == "404" || code == "405" {
		return true
	}
	return len(code) == 3 && (code[0] == '2' || code[0] == '3')
}

func curlCaseName(kind string, n int) string {
	switch kind {
	case "e2e":
		return "端到端"
	case "api":
		return "接口"
	case "security":
		return "安全"
	case "loadtest":
		return fmt.Sprintf("第 %d 次", n)
	case "integration":
		if n <= 1 {
			return "入口"
		}
		return "依赖服务"
	default:
		if n <= 1 {
			return "请求"
		}
		return fmt.Sprintf("请求 %d", n)
	}
}

func nextCaseNumber(dir string) int {
	raw, err := os.ReadFile(filepath.Join(dir, "shipdeck-verify-cases.tsv"))
	if err != nil {
		return 1
	}
	n := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n + 1
}

func passedBit(ok bool) string {
	if ok {
		return "1"
	}
	return "0"
}

func tsv(s string) string {
	return strings.NewReplacer("\t", " ", "\r", " ", "\n", " ").Replace(s)
}

func oneLine(s string, n int) string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	if len(s) > n {
		s = s[:n]
	}
	return s
}

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.WriteString(f, text)
	return err
}

package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var goTestFuncRe = regexp.MustCompile(`^func\s+(Test[A-Za-z0-9_]+)\s*\(`)

type testLoc struct {
	File string
	Line int
}

// indexGoTestLocations 扫描 workspace 下 *_test.go，按用例名定位 file:line（同名取先扫到的）。
func indexGoTestLocations(workspace string) map[string]testLoc {
	out := map[string]testLoc{}
	if strings.TrimSpace(workspace) == "" {
		return out
	}
	_ = filepath.WalkDir(workspace, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == "vendor" || name == ".git" || name == "node_modules" || name == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(workspace, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		lineNo := 0
		for sc.Scan() {
			lineNo++
			m := goTestFuncRe.FindStringSubmatch(sc.Text())
			if len(m) < 2 {
				continue
			}
			fn := m[1]
			if _, exists := out[fn]; exists {
				continue
			}
			out[fn] = testLoc{File: rel, Line: lineNo}
		}
		return nil
	})
	return out
}

func attachTestLocations(m *unitMetrics, workspace string) {
	idx := indexGoTestLocations(workspace)
	if len(idx) == 0 {
		return
	}
	for i := range m.Cases {
		if loc, ok := idx[m.Cases[i].Test]; ok {
			m.Cases[i].File = loc.File
			m.Cases[i].Line = loc.Line
		}
	}
	for i := range m.Failures {
		if loc, ok := idx[m.Failures[i].Test]; ok {
			m.Failures[i].File = loc.File
			m.Failures[i].Line = loc.Line
		}
	}
}

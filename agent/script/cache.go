package script

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var cacheNSSafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// SanitizeCacheNamespace maps a business namespace to a safe cache subdirectory name.
// Empty → "_default".
func SanitizeCacheNamespace(ns string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return "_default"
	}
	out := cacheNSSafe.ReplaceAllString(ns, "_")
	out = strings.Trim(out, "._-")
	if out == "" || out == "." || out == ".." {
		return "_default"
	}
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

// CacheScopeRel returns relative path under cache root for a namespace scope.
// Examples: ns/demo/buildkit, ns/_default/lang
func CacheScopeRel(namespace, sub string) string {
	base := filepath.Join("ns", SanitizeCacheNamespace(namespace))
	sub = strings.TrimSpace(strings.TrimPrefix(sub, "/"))
	if sub == "" {
		return base
	}
	return filepath.Join(base, sub)
}

// ResolveCacheScopeAbs returns absolute path under agent cache for namespace + optional sub
// (buildkit / lang / lang/go/…). Rejects path escape.
func (s *ScriptExcutor) ResolveCacheScopeAbs(namespace, sub string) (string, error) {
	root, err := s.GetCacheDirAbsPath("")
	if err != nil {
		return "", err
	}
	rel := CacheScopeRel(namespace, sub)
	abs := filepath.Join(root, rel)
	clean, err := filepath.Abs(abs)
	if err != nil {
		return "", err
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	relCheck, err := filepath.Rel(rootAbs, clean)
	if err != nil || strings.HasPrefix(relCheck, "..") {
		return "", fmt.Errorf("cache path escapes cache root: %s", clean)
	}
	return clean, nil
}

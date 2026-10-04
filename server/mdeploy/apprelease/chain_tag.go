package apprelease

import (
	"fmt"
	"strings"
	"unicode"
)

const chainTagPrePrefix = "pre"

// EnsureChainTagPre 本单本环境预发共用染色主键。空则按发版单+环境短号写入，已有值只读。
// 格式确定、不含时间戳，并发两次开会话也会得到同一串。
func (s *ReleaseStage) EnsureChainTagPre(applicationReleaseID string) string {
	if s == nil {
		return ""
	}
	if tag := strings.TrimSpace(s.ChainTagPre); tag != "" {
		return tag
	}
	s.ChainTagPre = GenerateChainTagPre(applicationReleaseID, s.EnvironmentId)
	return s.ChainTagPre
}

// ApplyChainTagPre 预发会话抄阶段 tag。非预发不写。
func ApplyChainTagPre(applicationReleaseID string, stage *ReleaseStage, releasePhase, currentTag string) (tag string, stageWrote, sessionChanged bool) {
	if stage == nil {
		return "", false, false
	}
	if !strings.EqualFold(strings.TrimSpace(releasePhase), string(RELEASE_PHASE_PRE)) {
		return "", false, false
	}
	before := strings.TrimSpace(stage.ChainTagPre)
	tag = stage.EnsureChainTagPre(applicationReleaseID)
	if tag == "" {
		return "", false, false
	}
	stageWrote = before == ""
	sessionChanged = strings.TrimSpace(currentTag) != tag
	return tag, stageWrote, sessionChanged
}

// GenerateChainTagPre 形如 pre-{发版单id前8}-{environmentId前8}，只含字母数字和连字符。
func GenerateChainTagPre(applicationReleaseID, environmentID string) string {
	ar := shortChainID(applicationReleaseID, "ar")
	env := shortChainID(environmentID, "env")
	return fmt.Sprintf("%s-%s-%s", chainTagPrePrefix, ar, env)
}

func shortChainID(raw, fallback string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			if b.Len() == 8 {
				break
			}
		}
	}
	if b.Len() == 0 {
		return fallback
	}
	return b.String()
}

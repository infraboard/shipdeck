package watch

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

// Fingerprint 用于判断运行详情是否变化（避免重复推送相同快照）。
func Fingerprint(p *pipeline.PipelineTask) string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "s=%s|u=%s|m=%s", p.Status, timeKey(p.UpdateAt), strings.TrimSpace(p.Message))
	for _, t := range p.Tasks {
		if t == nil {
			continue
		}
		fmt.Fprintf(&b, "|t:%s:%s:%s:%s", t.Id, t.Status, timeKey(t.UpdateAt), strings.TrimSpace(t.Message))
	}
	return b.String()
}

func timeKey(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

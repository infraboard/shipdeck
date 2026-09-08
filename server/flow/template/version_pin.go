package template

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
)

const LabelJobVersion = "job_version"

// SetTaskJobVersion 写入步骤硬钉版本（参与指纹）。
func SetTaskJobVersion(t *task.Task, ver string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.Label == nil {
		t.Label = map[string]string{}
	}
	ver = strings.TrimSpace(ver)
	if ver == "" {
		delete(t.Label, LabelJobVersion)
		delete(t.Label, "version")
		if t.Extras != nil {
			delete(t.Extras, LabelJobVersion)
			delete(t.Extras, "version")
		}
		return
	}
	t.Label[LabelJobVersion] = ver
}

// PinJobVersionsFromJobs 按 RefJobName 查询 Job.Version 钉到步骤（Fork/Sync）。
func PinJobVersionsFromJobs(ctx context.Context, tasks []*task.Task, jobNS string) error {
	jobNS = strings.TrimSpace(jobNS)
	if jobNS == "" {
		jobNS = namespace.SYSTEM_NS_CODE
	}
	svc := job.GetService()
	for _, t := range tasks {
		if t == nil {
			continue
		}
		ref := strings.TrimSpace(t.RefJobName)
		if ref == "" {
			continue
		}
		j, err := svc.DescribeJob(ctx, job.NewDescribeJobRequest(ref).SetNamespace(jobNS))
		if err != nil {
			return fmt.Errorf("pin job_version for %q: %w", ref, err)
		}
		SetTaskJobVersion(t, j.Version)
	}
	return nil
}

// AssertPinnedJobVersion Expand 物化前：有钉则必须与 live Job 一致（撤回/变更禁止静默换用）。
func AssertPinnedJobVersion(taskDef *task.Task, live *job.Job) error {
	if taskDef == nil || live == nil {
		return nil
	}
	pinned := TaskJobVersion(taskDef)
	if pinned == "" {
		return nil // 旧 Fork 未硬钉：兼容放行
	}
	liveVer := strings.TrimSpace(live.Version)
	if liveVer == "" {
		return fmt.Errorf(
			"job %q 钉死版本 %s，但当前已无发布版本（可能已撤回）；请 Sync 升级 Fork 或恢复该版本，禁止静默换用其它内容",
			live.Name, pinned,
		)
	}
	if liveVer != pinned {
		return fmt.Errorf(
			"job %q 钉死版本 %s 与当前 %s 不一致（平台已变更）；请 Sync 升级 Fork，禁止静默换用其它内容",
			live.Name, pinned, liveVer,
		)
	}
	return nil
}

// versionLess 是否 a < b（降级检测）。优先点分数字 semver 前缀，否则字典序。
func versionLess(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	if cmp, ok := compareDotNumeric(a, b); ok {
		return cmp < 0
	}
	return a < b
}

func compareDotNumeric(a, b string) (int, bool) {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	numeric := true
	for i := 0; i < n; i++ {
		var ai, bi int
		var aOk, bOk bool
		if i < len(as) {
			ai, aOk = parseLeadingInt(as[i])
			if !aOk {
				numeric = false
				break
			}
		}
		if i < len(bs) {
			bi, bOk = parseLeadingInt(bs[i])
			if !bOk {
				numeric = false
				break
			}
		}
		if ai < bi {
			return -1, true
		}
		if ai > bi {
			return 1, true
		}
	}
	if !numeric {
		return 0, false
	}
	return 0, true
}

func parseLeadingInt(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, true
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	v, err := strconv.Atoi(s[:end])
	if err != nil {
		return 0, false
	}
	return v, true
}

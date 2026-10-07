package script

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
)

type reapRecord struct {
	TaskID    string    `json:"task_id"`
	PGID      int       `json:"pgid"`
	WorkDir   string    `json:"work_dir,omitempty"`
	StartedAt time.Time `json:"started_at"`
}

func ReapOnStart() {
	defer func() { _ = recover() }()
	ex, ok := ioc.Controller().Get(APP_NAME).(*ScriptExcutor)
	if !ok || ex == nil {
		return
	}
	ex.ReapOnStart()
}

func (e *ScriptExcutor) reapDir() string {
	if e == nil || strings.TrimSpace(e.ReapDirPrefix) == "" {
		return "data/reap"
	}
	return e.ReapDirPrefix
}

func (e *ScriptExcutor) reapPath(taskID string) string {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		taskID = "unknown"
	}
	safe := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' {
			return -1
		}
		return r
	}, taskID)
	return filepath.Join(e.reapDir(), safe+".json")
}

func (e *ScriptExcutor) writeReap(taskID string, pgid int, workDir string) {
	if e == nil || pgid <= 0 {
		return
	}
	if err := os.MkdirAll(e.reapDir(), 0755); err != nil {
		if e.log != nil {
			e.logger().Warn().Err(err).Msg("创建 reap 目录失败")
		}
		return
	}
	rec := reapRecord{TaskID: taskID, PGID: pgid, WorkDir: workDir, StartedAt: time.Now()}
	data, err := json.Marshal(rec)
	if err != nil {
		return
	}
	if err := os.WriteFile(e.reapPath(taskID), data, 0644); err != nil && e.log != nil {
		e.logger().Warn().Err(err).Str("task_id", taskID).Msg("写入 reap 账本失败")
	}
}

func (e *ScriptExcutor) deleteReap(taskID string) {
	if e == nil {
		return
	}
	_ = os.Remove(e.reapPath(taskID))
}

func (e *ScriptExcutor) ReapOnStart() {
	if e == nil {
		return
	}
	dir := e.reapDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) && e.log != nil {
			e.logger().Warn().Err(err).Str("dir", dir).Msg("读取 reap 目录失败")
		}
	} else {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
				continue
			}
			e.reapFile(filepath.Join(dir, ent.Name()))
		}
	}
	e.reapDockerByLabel()
}

func (e *ScriptExcutor) reapFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var rec reapRecord
	if json.Unmarshal(data, &rec) != nil {
		_ = os.Remove(path)
		return
	}
	if rec.PGID > 0 {
		_ = syscall.Kill(-rec.PGID, syscall.SIGKILL)
	}
	if rec.TaskID != "" {
		_ = exec.Command("docker", "rm", "-f", DockerContainerName(rec.TaskID)).Run()
	}
	_ = os.Remove(path)
	if e.log != nil {
		e.logger().Info().Str("task_id", rec.TaskID).Int("pgid", rec.PGID).Msg("启动收尸：已清理残留进程")
	}
}

func (e *ScriptExcutor) reapDockerByLabel() {
	agentID := strings.TrimSpace(os.Getenv("AGENT_ID"))
	if agentID == "" {
		return
	}
	out, err := exec.Command("docker", "ps", "-aq", "--filter", "label=devops.agent_id="+agentID).Output()
	if err != nil {
		return
	}
	for _, id := range strings.Fields(string(out)) {
		_ = exec.Command("docker", "rm", "-f", id).Run()
	}
}

func DockerContainerName(taskID string) string {
	id := strings.ReplaceAll(strings.TrimSpace(taskID), "-", "")
	if id == "" {
		id = "unknown"
	}
	if len(id) > 48 {
		id = id[:48]
	}
	return "devops-" + id
}

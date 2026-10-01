package apprelease

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// StageUsesSessionPhases 预发或灰度写在会话上。正式波次可以把已有会话并进全链路。
func StageUsesSessionPhases(stage *ReleaseStage) bool {
	if stage == nil || len(stage.Phases) > 0 {
		return false
	}
	for _, phase := range stage.RequiredPhases {
		switch strings.ToLower(strings.TrimSpace(phase)) {
		case string(RELEASE_PHASE_PRE), string(RELEASE_PHASE_GRAY):
			return true
		}
	}
	return false
}

// AssertOneRolloutPath 这一环境只走一条路。
// 已有各自发布的会话时不能再开全链路；已有全链路时不能再单独去发布。
// 各自发布里继续开下一个服务、以及强制重开已有全链路，不在这里拦。
func AssertOneRolloutPath(stage *ReleaseStage, fullLink bool) error {
	if stage == nil {
		return nil
	}
	programID := ""
	if stage.ExecutionRef != nil {
		programID = strings.TrimSpace(stage.ExecutionRef.ReleaseProgramId)
	}
	sessions := 0
	for _, b := range stage.Bindings {
		if strings.TrimSpace(b.SessionId) != "" {
			sessions++
		}
	}
	if fullLink {
		if programID == "" && sessions > 0 && !StageUsesSessionPhases(stage) {
			return exception.NewBadRequest("这一环境已有服务各自发布，不能再开全链路")
		}
		return nil
	}
	if programID != "" {
		return exception.NewBadRequest("这一环境已走全链路，不能再单独去发布")
	}
	return nil
}

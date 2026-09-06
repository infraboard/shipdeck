package apprelease

import (
	"fmt"
	"net/http"

	"github.com/infraboard/mcube/v2/exception"
)

// 发版业务错误 reason（ApiException.Reason），供前端按码引导。
const (
	ReasonNoAvailableArtifact = "APPRELEASE_NO_AVAILABLE_ARTIFACT"
)

// NoAvailableArtifactData 无可用制品时的引导上下文。
type NoAvailableArtifactData struct {
	ServiceID     string `json:"service_id"`
	ServiceName   string `json:"service_name,omitempty"`
	ApplicationID string `json:"application_id,omitempty"`
	EnvironmentID string `json:"environment_id"`
	StageKey      string `json:"stage_key,omitempty"`
	Namespace     string `json:"namespace,omitempty"`
}

// ErrNoAvailableArtifact 当前环境对某服务无 status=available 制品。
func ErrNoAvailableArtifact(msg string, data NoAvailableArtifactData) error {
	if msg == "" {
		name := data.ServiceName
		if name == "" {
			name = data.ServiceID
		}
		msg = fmt.Sprintf("%s 在当前环境无可用制品，请先登记或晋升制品后再绑定", name)
	}
	return exception.NewApiException(http.StatusBadRequest, ReasonNoAvailableArtifact).
		WithMessage(msg).
		WithData(data)
}

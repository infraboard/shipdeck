package discovery

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	GetCatalog(context.Context) (*DiscoveryCatalog, error)
	ListRegistries(context.Context, string) ([]RegistryFacilityItem, error)
	PreviewInject(context.Context, *InjectPreviewRequest) (*InjectPreview, error)
}

type RegistryFacilityItem struct {
	FacilityId    string            `json:"facility_id" description:"设施 Id"`
	Name          string            `json:"name" description:"名称"`
	Provider      string            `json:"provider" description:"provider"`
	Address       string            `json:"address,omitempty" description:"地址"`
	EnvironmentId string            `json:"environment_id" description:"环境 Id"`
	Labels        map[string]string `json:"labels,omitempty" description:"标签"`
	Enabled       bool              `json:"enabled" description:"是否启用"`
}

type InjectPreviewRequest struct {
	ReleaseSessionId string `json:"release_session_id" description:"发布会话 Id"`
	DeployUnitId     string `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace        string `json:"namespace" description:"所属空间 code"`
}

type InjectPreview struct {
	ReleaseTag string            `json:"release_tag,omitempty" description:"将注入的发布标签"`
	Env        map[string]string `json:"env" description:"环境变量"`
}

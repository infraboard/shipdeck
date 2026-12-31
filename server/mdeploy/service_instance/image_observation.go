package serviceinstance

import (
	"regexp"
	"strings"
	"time"
)

// CONTAINER_TYPE 是 containerStatuses 中的容器类别。
type CONTAINER_TYPE string

const (
	CONTAINER_TYPE_APP       CONTAINER_TYPE = "app"
	CONTAINER_TYPE_INIT      CONTAINER_TYPE = "init"
	CONTAINER_TYPE_EPHEMERAL CONTAINER_TYPE = "ephemeral"
)

// ServiceInstanceImage 是 kubelet 实际观测到的容器镜像（每个容器一行）。
// 它不是期望态 WorkloadSpec/ServiceDeploy 的数据，不能由 spec 反向填充。
type ServiceInstanceImage struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	Namespace         string         `json:"namespace" gorm:"column:namespace;type:varchar(100);index:idx_sii_namespace_digest,priority:1;index:idx_sii_instance_id,priority:1" description:"所属空间 code"`
	ServiceInstanceId string         `json:"service_instance_id" gorm:"column:service_instance_id;type:varchar(64);index:idx_sii_instance_id,priority:2;uniqueIndex:idx_sii_instance_container,priority:1" description:"服务实例 Id"`
	ContainerName     string         `json:"container_name" gorm:"column:container_name;type:varchar(256);uniqueIndex:idx_sii_instance_container,priority:2" description:"容器名称"`
	ContainerType     CONTAINER_TYPE `json:"container_type" gorm:"column:container_type;type:varchar(32);uniqueIndex:idx_sii_instance_container,priority:3" description:"容器类型 app|init|ephemeral"`
	Image             string         `json:"image" gorm:"column:image;type:varchar(1024)" description:"containerStatuses[].image 原始观测值"`
	ImageID           string         `json:"image_id" gorm:"column:image_id;type:varchar(1024)" description:"containerStatuses[].imageID 原始观测值"`
	ObservedDigest    string         `json:"observed_digest" gorm:"column:observed_digest;type:varchar(128);index:idx_sii_namespace_digest,priority:2" description:"规范化的 sha256:<hex>；解析不了为空"`
	ObservedAt        time.Time      `json:"observed_at" gorm:"column:observed_at" description:"本次 kubelet 状态观测时间"`
}

func (s *ServiceInstanceImage) TableName() string { return "mdeploy_service_instance_images" }

var observedDigestPattern = regexp.MustCompile(`(?i)sha256:[0-9a-f]{64}`)

// NormalizeObservedDigest 从观测到的 image / imageID 中提取唯一的 sha256 digest。
// 多个不同候选（或非法格式）返回空，不能猜测；tag-only 也返回空。
func NormalizeObservedDigest(image, imageID string) string {
	candidates := map[string]struct{}{}
	for _, raw := range []string{image, imageID} {
		for _, match := range observedDigestPattern.FindAllString(raw, -1) {
			candidates[strings.ToLower(match)] = struct{}{}
		}
	}
	if len(candidates) != 1 {
		return ""
	}
	for candidate := range candidates {
		return candidate
	}
	return ""
}

package impl

import (
	"context"
	"strings"
	"time"

	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
	"github.com/infraboard/shipdeck/server/pkg/kube"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// replaceInstanceImages 把一次 kubelet 观测到的全部容器镜像替换到子表（同事务内先删后插）。
// 由 synck8sPodInstance 调用；只接受观测值，不从 spec 反向填充。
func replaceInstanceImages(ctx context.Context, instanceID, namespace string, images []kube.PodContainerImage, observedAt time.Time) error {
	db := datasource.DBFromCtx(ctx)
	if err := db.Where("service_instance_id = ?", instanceID).Delete(&serviceinstance.ServiceInstanceImage{}).Error; err != nil {
		return err
	}
	rows := make([]*serviceinstance.ServiceInstanceImage, 0, len(images))
	seen := map[string]struct{}{}
	for _, img := range images {
		name := strings.TrimSpace(img.Name)
		if name == "" {
			continue
		}
		kind := strings.TrimSpace(img.Kind)
		if kind == "" {
			kind = string(serviceinstance.CONTAINER_TYPE_APP)
		}
		key := kind + "\x00" + name
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		now := observedAt
		rows = append(rows, &serviceinstance.ServiceInstanceImage{
			Id:                uuid.NewString(),
			CreateAt:          now,
			UpdateAt:          &now,
			Namespace:         namespace,
			ServiceInstanceId: instanceID,
			ContainerName:     name,
			ContainerType:     serviceinstance.CONTAINER_TYPE(kind),
			Image:             strings.TrimSpace(img.Image),
			ImageID:           strings.TrimSpace(img.ImageID),
			ObservedDigest:    serviceinstance.NormalizeObservedDigest(img.Image, img.ImageID),
			ObservedAt:        now,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return db.Create(&rows).Error
}

// deleteServiceInstanceCascade 删除实例同时清理其 image 观测子表（无 DB 外键，应用层负责）。
func deleteServiceInstanceCascade(ctx context.Context, instanceID string) error {
	return datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("service_instance_id = ?", instanceID).Delete(&serviceinstance.ServiceInstanceImage{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", instanceID).Delete(&serviceinstance.ServiceInstance{}).Error
	})
}

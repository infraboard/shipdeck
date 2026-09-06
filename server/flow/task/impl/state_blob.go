package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

type stateBlobStore struct{}

func (stateBlobStore) UpsertTaskStateBlob(ctx context.Context, taskID, content string) (string, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return "", exception.NewBadRequest("task_id required")
	}
	db := datasource.DBFromCtx(ctx)
	var existing task.TaskStateBlob
	err := db.Where("task_id = ?", taskID).Order("updated_at DESC").First(&existing).Error
	now := time.Now()
	if err == nil && existing.Id != "" {
		existing.Content = content
		existing.ByteSize = len(content)
		existing.UpdatedAt = now
		if err := db.Save(&existing).Error; err != nil {
			return "", err
		}
		return existing.Id, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return "", err
	}
	ins := task.TaskStateBlob{
		Id:        task.NewTaskStateBlobID(),
		TaskId:    taskID,
		Content:   content,
		ByteSize:  len(content),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.Create(&ins).Error; err != nil {
		return "", err
	}
	return ins.Id, nil
}

func (stateBlobStore) GetTaskStateBlob(ctx context.Context, id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", exception.NewBadRequest("blob id required")
	}
	var ins task.TaskStateBlob
	if err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(&ins).Error; err != nil {
		return "", err
	}
	return ins.Content, nil
}

func (stateBlobStore) DeleteTaskStateBlobsByTask(ctx context.Context, taskID string) error {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil
	}
	return datasource.DBFromCtx(ctx).Where("task_id = ?", taskID).Delete(&task.TaskStateBlob{}).Error
}

package task

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// MaxInlineTaskStateBytes task_state JSON 列内联上限（超出则整包 spill）。
	MaxInlineTaskStateBytes = 64 * 1024
	// MaxInlineValueBytes 单键内联上限。
	MaxInlineValueBytes = 16 * 1024

	OutputKeyStateArtifact   = "_state_artifact"
	StatusExtraStateArtifact = "state_artifact"
)

// TaskStateBlob 有状态步骤大体量 state 外置（DB longtext；后续可换对象存储，指针约定不变）。
type TaskStateBlob struct {
	Id        string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	TaskId    string    `json:"task_id" gorm:"column:task_id;type:varchar(64);index;not null" description:"task Id"`
	Content   string    `json:"content" gorm:"column:content;type:longtext;not null" description:"正文内容"`
	ByteSize  int       `json:"byte_size" gorm:"column:byte_size;type:int;default:0"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at" description:"created 时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at" description:"更新时间"`
}

func (TaskStateBlob) TableName() string { return "devops_task_state_blobs" }

// StateBlobStore 外置 state 读写（IOC 未就绪时 Spill/Hydrate 静默跳过）。
type StateBlobStore interface {
	UpsertTaskStateBlob(ctx context.Context, taskID, content string) (id string, err error)
	GetTaskStateBlob(ctx context.Context, id string) (content string, err error)
	DeleteTaskStateBlobsByTask(ctx context.Context, taskID string) error
}

var stateBlobStore StateBlobStore

// SetStateBlobStore 由 task/impl 注册。
func SetStateBlobStore(s StateBlobStore) { stateBlobStore = s }

func stateBlobStoreOrNil() StateBlobStore {
	defer func() { _ = recover() }()
	return stateBlobStore
}

// TaskStateApproxBytes 估算内联体积。
func TaskStateApproxBytes(m map[string]string) int {
	if len(m) == 0 {
		return 0
	}
	n := 2
	for k, v := range m {
		n += len(k) + len(v) + 6
	}
	return n
}

// NeedsTaskStateSpill 是否需要外置。
func NeedsTaskStateSpill(m map[string]string) bool {
	if TaskStateApproxBytes(m) > MaxInlineTaskStateBytes {
		return true
	}
	for _, v := range m {
		if len(v) > MaxInlineValueBytes {
			return true
		}
	}
	return false
}

func keepInlineStateKey(key, value string) bool {
	if key == OutputKeyStateArtifact {
		return true
	}
	if len(value) > MaxInlineValueBytes {
		return false
	}
	switch key {
	case "ticket_id", "cursor", "batch_size", "total",
		OutputKeyPhase, OutputKeyProgress, OutputKeyLogMode, OutputKeyWakeAfterSec,
		OutputKeyCallbackToken:
		return true
	}
	if strings.HasPrefix(key, "_") && len(value) <= 512 {
		return true
	}
	return len(value) <= 256 && !strings.Contains(key, "list") && !strings.Contains(key, "items")
}

// SpillTaskStateIfNeeded 超限时整包写入 blob，task_state 保留指针 + 小键（UI/观测）。
func (t *Task) SpillTaskStateIfNeeded(ctx context.Context) {
	if t == nil || t.Id == "" || len(t.TaskState) == 0 {
		return
	}
	t.InitEmbeddedFields()
	if !NeedsTaskStateSpill(t.TaskState) {
		return
	}
	store := stateBlobStoreOrNil()
	if store == nil {
		return
	}
	raw, err := json.Marshal(t.TaskState)
	if err != nil {
		return
	}
	id, err := store.UpsertTaskStateBlob(ctx, t.Id, string(raw))
	if err != nil || id == "" {
		return
	}
	inline := map[string]string{OutputKeyStateArtifact: id}
	for k, v := range t.TaskState {
		if keepInlineStateKey(k, v) && k != OutputKeyStateArtifact {
			inline[k] = v
		}
	}
	t.TaskState = inline
	t.StatusExtras[StatusExtraStateArtifact] = id
}

// HydrateTaskState  Resume 前将 blob 合并回内存（不写回 DB 列，避免撑爆 JSON）。
func (t *Task) HydrateTaskState(ctx context.Context) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	id := strings.TrimSpace(t.TaskState[OutputKeyStateArtifact])
	if id == "" {
		id = strings.TrimSpace(t.StatusExtras[StatusExtraStateArtifact])
	}
	if id == "" {
		return
	}
	store := stateBlobStoreOrNil()
	if store == nil {
		return
	}
	content, err := store.GetTaskStateBlob(ctx, id)
	if err != nil || content == "" {
		return
	}
	var full map[string]string
	if err := json.Unmarshal([]byte(content), &full); err != nil || len(full) == 0 {
		return
	}
	if t.TaskState == nil {
		t.TaskState = map[string]string{}
	}
	for k, v := range full {
		if k == OutputKeyStateArtifact {
			continue
		}
		t.TaskState[k] = v
	}
	t.TaskState[OutputKeyStateArtifact] = id
}

// ClearTaskStateBlobs 清空外置 blob（显式 Rerun）。
func (t *Task) ClearTaskStateBlobs(ctx context.Context) {
	if t == nil || t.Id == "" {
		return
	}
	if store := stateBlobStoreOrNil(); store != nil {
		_ = store.DeleteTaskStateBlobsByTask(ctx, t.Id)
	}
}

// NewTaskStateBlobID 生成 blob 主键。
func NewTaskStateBlobID() string {
	return uuid.New().String()
}

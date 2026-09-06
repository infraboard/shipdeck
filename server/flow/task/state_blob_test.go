package task

import (
	"context"
	"strings"
	"testing"
)

type memBlobStore struct {
	byID   map[string]string
	byTask map[string]string // task -> blob id
}

func newMemBlobStore() *memBlobStore {
	return &memBlobStore{byID: map[string]string{}, byTask: map[string]string{}}
}

func (m *memBlobStore) UpsertTaskStateBlob(_ context.Context, taskID, content string) (string, error) {
	id := m.byTask[taskID]
	if id == "" {
		id = NewTaskStateBlobID()
		m.byTask[taskID] = id
	}
	m.byID[id] = content
	return id, nil
}

func (m *memBlobStore) GetTaskStateBlob(_ context.Context, id string) (string, error) {
	return m.byID[id], nil
}

func (m *memBlobStore) DeleteTaskStateBlobsByTask(_ context.Context, taskID string) error {
	if id := m.byTask[taskID]; id != "" {
		delete(m.byID, id)
		delete(m.byTask, taskID)
	}
	return nil
}

func TestNeedsTaskStateSpill(t *testing.T) {
	small := map[string]string{"ticket_id": "WO-1", "cursor": "10"}
	if NeedsTaskStateSpill(small) {
		t.Fatal("small should not spill")
	}
	bigVal := strings.Repeat("x", MaxInlineValueBytes+1)
	if !NeedsTaskStateSpill(map[string]string{"items": bigVal}) {
		t.Fatal("large value should spill")
	}
}

func TestSpillAndHydrateTaskState(t *testing.T) {
	store := newMemBlobStore()
	SetStateBlobStore(store)
	defer SetStateBlobStore(nil)

	tk := NewTask(NewTaskSpec())
	tk.Id = "task-spill-1"
	tk.InitEmbeddedFields()
	big := strings.Repeat("y", MaxInlineValueBytes+8)
	tk.TaskState = map[string]string{
		"ticket_id": "WO-9",
		"items":     big,
		"_progress": "3/10",
	}
	tk.SpillTaskStateIfNeeded(context.Background())
	if tk.TaskState[OutputKeyStateArtifact] == "" {
		t.Fatal("missing artifact pointer")
	}
	if tk.TaskState["ticket_id"] != "WO-9" {
		t.Fatal("ticket_id should stay inline")
	}
	if _, ok := tk.TaskState["items"]; ok {
		t.Fatal("large items should not stay inline")
	}

	tk.HydrateTaskState(context.Background())
	if tk.TaskState["items"] != big {
		t.Fatalf("hydrate items len=%d", len(tk.TaskState["items"]))
	}
	if tk.TaskState["ticket_id"] != "WO-9" {
		t.Fatal("ticket lost")
	}
}

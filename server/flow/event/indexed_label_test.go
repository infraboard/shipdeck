package event

import (
	"reflect"
	"strings"
	"testing"
)

func TestSyncIndexedLabels(t *testing.T) {
	spec := NewEventSpec().
		SetLabel(LabelApplicationID, "app-1").
		SetLabel(LabelServiceID, "svc-1").
		SetLabel(LabelSecretID, "sec-1").
		SetLabel("resource_id", "consumer-1").
		SetLabel(LabelBlueprintID, "bp-1")
	spec.SyncIndexedLabels()

	if spec.ApplicationID != "app-1" || spec.ServiceID != "svc-1" || spec.SecretID != "sec-1" {
		t.Fatalf("indexed labels not copied: %+v", spec)
	}
	if spec.JobID != "" || spec.TokenID != "" {
		t.Fatalf("unset filters should stay empty: job=%q token=%q", spec.JobID, spec.TokenID)
	}
	if spec.Label["resource_id"] != "consumer-1" || spec.Label[LabelBlueprintID] != "bp-1" {
		t.Fatalf("non-column labels should remain in JSON")
	}
	if _, ok := IndexedLabelColumn(LabelCredentialID); ok {
		t.Fatal("credential_id is a stored value, not a filter")
	}
	if _, ok := IndexedLabelColumn(LabelApplicationID); !ok {
		t.Fatal("application_id should be a column")
	}
}

func TestClipIndexedID(t *testing.T) {
	long := make([]byte, 80)
	for i := range long {
		long[i] = 'a'
	}
	got := ClipIndexedID("  " + string(long) + "  ")
	if len(got) != indexedLabelIDLen {
		t.Fatalf("len=%d", len(got))
	}
}

// 生成式守卫：**每一个会被当作筛选条件的 label 键，都必须是独立列**。
//
// 这条防的正是本次性能事故的成因：当初把 ID 类键提升成了独立列，
// 但 actor_kind / operator / via / credential_kind / blueprint_id /
// pipeline_task_id / task_id / template_id 这些"看着不像 ID"的键被漏在 label JSON 里，
// 于是过滤它们只能用 JSON_UNQUOTE(JSON_EXTRACT(...)) = ? —— 78 万行表上 9 秒（命中仅 2 行）。
//
// 做法是从 ApplyConvenienceFilters 反推"哪些键会被当筛选条件"，
// 这样以后新增一个便捷过滤字段却忘了拆列，测试会直接失败。
func TestAllConvenienceFilterLabelsArePromoted(t *testing.T) {
	req := &QueryEventRequest{
		Operator: "u", ActorKind: "user",
		BlueprintID: "bp", PipelineTaskID: "pt", TaskID: "tk", TemplateID: "tpl",
		JobID: "job", TriggerPolicyID: "tp", SecretID: "sec", TokenID: "tok",
		AgentID: "ag", ApplicationID: "app", ServiceID: "svc", EnvironmentID: "env",
		FacilityID: "fac", ResourceID: "rid", NamespaceID: "ns",
		CronScheduleID: "cron", DeployUnitID: "du",
	}
	req.ApplyConvenienceFilters()
	if len(req.Label) == 0 {
		t.Fatal("没有收集到任何筛选键，测试本身失效了")
	}
	for k := range req.Label {
		if _, ok := IndexedLabelColumn(k); !ok {
			t.Errorf("筛选键 %q 仍只存在 label JSON 里：过滤它会退化成全表扫描 + 逐行 JSON 提取\n"+
				"（真实事故：78 万行 9 秒）。请加入 indexedLabelColumns，并在 SyncIndexedLabels 里同步、建 (列,time) 索引", k)
		}
	}
}

// 生成式守卫：indexedLabelColumns 里的每一条映射，都必须真的有一个同名列会被同步填充。
// 防的是"只加了映射、忘了同步"（那样查询走列、写入不填列，过滤会查不到数据 —— 比慢更糟）。
func TestSyncIndexedLabelsFillsEveryMappedColumn(t *testing.T) {
	spec := NewEventSpec()
	for key := range indexedLabelColumns {
		spec.SetLabel(key, "v-"+key)
	}
	spec.SyncIndexedLabels()

	typ := reflect.TypeOf(*spec)
	val := reflect.ValueOf(spec).Elem()
	for key, col := range indexedLabelColumns {
		want := ClipIndexedID("v-" + key)
		found := false
		for i := 0; i < typ.NumField(); i++ {
			tag := typ.Field(i).Tag.Get("gorm")
			if !strings.Contains(tag, "column:"+col+";") {
				continue
			}
			found = true
			if got := val.Field(i).String(); got != want {
				t.Errorf("键 %q → 列 %s 未同步：got %q want %q", key, col, got, want)
			}
			break
		}
		if !found {
			t.Errorf("映射里的列 %s（键 %q）在 EventSpec 上不存在：查询会走一个没有写入的列", col, key)
		}
	}
}

// 反向守卫：**不被接口接受为筛选条件**的键不要提升成列，避免无谓的列与索引开销。
func TestNonFilterLabelsStayInJSON(t *testing.T) {
	// credential_id 只是取值保存（写入方记录用了哪把凭证），没有被暴露成筛选字段
	if _, ok := IndexedLabelColumn(LabelCredentialID); ok {
		t.Fatal("credential_id 只是取值、不是筛选键，不应提升为列")
	}
}

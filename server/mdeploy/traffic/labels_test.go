package traffic_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

// APISIX 校验 label 值至少 1 个字符。空值必须省略，否则创建 upstream/route 直接 400。
func TestManagedLabelsOmitsEmptyValues(t *testing.T) {
	labels := traffic.ManagedLabels("", "")
	if !traffic.IsManagedLabels(labels) {
		t.Fatal("空泳道也必须保留 managed-by，接管标记不能丢")
	}
	if len(labels) != 1 {
		t.Fatalf("空值不应写进 labels，实际 %v", labels)
	}
	if _, ok := labels[traffic.LabelLaneID]; ok {
		t.Fatalf("空泳道不应带 %s", traffic.LabelLaneID)
	}
	if _, ok := labels[traffic.LabelServiceID]; ok {
		t.Fatalf("空服务不应带 %s", traffic.LabelServiceID)
	}
}

func TestManagedLabelsKeepsNonEmptyValues(t *testing.T) {
	labels := traffic.ManagedLabels("demo-shop-web-prod", " svc-1 ")
	if labels[traffic.LabelLaneID] != "demo-shop-web-prod" {
		t.Fatalf("lane label %q", labels[traffic.LabelLaneID])
	}
	if labels[traffic.LabelServiceID] != "svc-1" {
		t.Fatalf("service label 应去掉首尾空格，实际 %q", labels[traffic.LabelServiceID])
	}
	if !traffic.IsManagedLabels(labels) {
		t.Fatal("应判定为 mdeploy 接管")
	}
}

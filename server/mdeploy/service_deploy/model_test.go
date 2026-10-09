package servicedeploy_test

import (
	"testing"
	"time"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestIsConfigOnlyDeploy(t *testing.T) {
	releaseNo := uint64(3)
	spec := servicedeploy.NewCreateServiceDeploySpec()
	spec.DeployUnitId = "unit-1"
	spec.ConfigReleaseNo = &releaseNo

	if !spec.IsConfigOnlyDeploy() {
		t.Fatal("expected config-only when only config_release_no set")
	}

	spec.ArtifactTag = "v1.0.0"
	if spec.IsConfigOnlyDeploy() {
		t.Fatal("artifact_tag present should not be config-only")
	}
}

func TestValidateRequiresArtifactOrConfigOnly(t *testing.T) {
	spec := servicedeploy.NewCreateServiceDeploySpec()
	spec.DeployUnitId = "unit-1"
	if err := spec.Validate(); err == nil {
		t.Fatal("expected artifact required")
	}
}

func TestLatestImageArtifactIDSkipsScaleOnly(t *testing.T) {
	scale := &servicedeploy.ServiceDeploy{}
	scale.SpecSnapshot = map[string]any{servicedeploy.SpecKeyScaleOnly: true}
	scale.ArtifactId = "should-ignore"
	roll := &servicedeploy.ServiceDeploy{}
	roll.ArtifactId = "baf4bf8d"
	got := servicedeploy.LatestImageArtifactID([]*servicedeploy.ServiceDeploy{scale, nil, roll})
	if got != "baf4bf8d" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateScaleOnlySkipsArtifact(t *testing.T) {
	spec := servicedeploy.NewCreateServiceDeploySpec()
	// 空间由 API 从 Token 注入 ✓（`validate:"required"` ✓）：单测要补齐这个前置，
	// 否则校验先卡在 namespace 上 ✗，测不到"仅扩缩容不要求制品"这条规则 ✓。
	spec.Namespace = "system"
	spec.DeployUnitId = "unit-1"
	spec.Strategy = servicedeploy.STRATEGY_ROLLING
	spec.ScaleOnly = true
	if err := spec.Validate(); err != nil {
		t.Fatalf("scale_only should not require artifact: %v", err)
	}
	if !spec.IsScaleOnly() {
		t.Fatal("expected IsScaleOnly")
	}
}

// 会话办结的判据是"该单元**现在**是否还停在失败态"，不是"历史上是否失败过"。
//
// 真实踩到：灰度槽第一次部署超时失败，用户点「重试部署」并且**重试已经成功**，
// 但旧失败记录仍留在会话的 progress.deploy_ids 里 ⇒ 之后每次「发布成功」都被
// 400 挡回（"存在失败的部署记录，请先重试部署，或标记发布会话为失败"）——
// 而重试已经做过了，用户只剩"标失败"这一条路，灰度流程就此走不通。
func TestBlockingFailedDeploysOnlyCountsLatestPerUnit(t *testing.T) {
	base := time.Date(2026, 10, 8, 10, 0, 0, 0, time.UTC)

	failedOld := &servicedeploy.ServiceDeploy{
		Id:       "dep-failed-old",
		CreateAt: base,
		ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
			Status:  servicedeploy.DEPLOY_STATUS_FAILED,
			Message: "等待就绪超时",
		},
	}
	failedOld.DeployUnitId = "unit-gray"

	rerollOK := &servicedeploy.ServiceDeploy{
		Id:       "dep-reroll-ok",
		CreateAt: base.Add(10 * time.Minute),
		ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
			Status: servicedeploy.DEPLOY_STATUS_SUCCESS,
		},
	}
	rerollOK.DeployUnitId = "unit-gray"

	failedPending := &servicedeploy.ServiceDeploy{
		Id:       "dep-failed-now",
		CreateAt: base.Add(20 * time.Minute),
		ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
			Status:  servicedeploy.DEPLOY_STATUS_FAILED,
			Message: "镜像拉取失败",
		},
	}
	failedPending.DeployUnitId = "unit-worker"

	t.Run("旧失败已被重试成功取代 ⇒ 不再阻塞", func(t *testing.T) {
		got := servicedeploy.BlockingFailedDeploys([]*servicedeploy.ServiceDeploy{failedOld, rerollOK})
		if len(got) != 0 {
			t.Fatalf("superseded failure must not block, got %d", len(got))
		}
	})

	t.Run("最新一条仍是失败 ⇒ 阻塞（且按单元去重）", func(t *testing.T) {
		got := servicedeploy.BlockingFailedDeploys([]*servicedeploy.ServiceDeploy{
			failedOld, rerollOK, failedPending, failedPending,
		})
		if len(got) != 1 || got[0].Id != "dep-failed-now" {
			t.Fatalf("want only dep-failed-now, got %+v", got)
		}
	})

	t.Run("乱序输入也按创建时间取最新", func(t *testing.T) {
		got := servicedeploy.BlockingFailedDeploys([]*servicedeploy.ServiceDeploy{rerollOK, failedOld})
		if len(got) != 0 {
			t.Fatalf("out-of-order input must still pick latest by create_at, got %d", len(got))
		}
	})

	t.Run("无单元 id 时退化为按记录 id 分组，不漏报", func(t *testing.T) {
		orphan := &servicedeploy.ServiceDeploy{
			Id:       "dep-no-unit",
			CreateAt: base,
			ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
				Status: servicedeploy.DEPLOY_STATUS_FAILED,
			},
		}
		got := servicedeploy.BlockingFailedDeploys([]*servicedeploy.ServiceDeploy{nil, orphan})
		if len(got) != 1 || got[0].Id != "dep-no-unit" {
			t.Fatalf("orphan failed deploy must still block, got %+v", got)
		}
	})
}

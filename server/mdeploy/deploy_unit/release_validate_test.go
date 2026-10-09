package deployunit_test

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func TestIsRollbackSideUnit(t *testing.T) {
	pre := &deployunit.DeployUnit{}
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	if !deployunit.IsRollbackSideUnit(pre) {
		t.Fatal("pre slot is not a rollback target")
	}
	gray := &deployunit.DeployUnit{}
	gray.SlotRole = deployunit.SLOT_GRAY
	if !deployunit.IsRollbackSideUnit(gray) {
		t.Fatal("gray slot is not a rollback target")
	}
	main := &deployunit.DeployUnit{}
	main.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	main.SlotRole = "slot_a"
	if deployunit.IsRollbackSideUnit(main) {
		t.Fatal("standard slot is a rollback target")
	}
}

func TestValidateReleaseProfileDefaults(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT

	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if spec.CapacityClass != deployunit.CAPACITY_STANDARD {
		t.Fatalf("capacity_class=%s", spec.CapacityClass)
	}
	if spec.ReleaseShape != deployunit.SHAPE_SINGLE {
		t.Fatalf("release_shape=%s", spec.ReleaseShape)
	}
	if spec.SlotRole != deployunit.SLOT_STABLE {
		t.Fatalf("slot_role=%s", spec.SlotRole)
	}
	if spec.LaneId != "" {
		t.Fatalf("lane_id should be empty for single")
	}
	if spec.TrafficBinding == nil || !spec.TrafficBinding.IsActive {
		t.Fatal("single stable should be active")
	}
}

func TestValidateReleaseProfileBlueGreenRequiresLane(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-blue"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_BLUE_GREEN
	spec.SlotRole = deployunit.SLOT_BLUE

	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("expected lane_id required")
	}

	spec.LaneId = "order-api-prod-serving"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.11:8080",
		IsActive:   true,
	}
	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatalf("blue green: %v", err)
	}
}

func TestValidateReleaseProfileApisixRequiresBackendRef(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-blue"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_BLUE_GREEN
	spec.SlotRole = deployunit.SLOT_BLUE
	spec.LaneId = "lane-1"
	spec.TrafficBinding = &deployunit.TrafficBinding{Provider: deployunit.TRAFFIC_PROVIDER_APISIX}
	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("expected backend_ref required for apisix blue_green")
	}
	spec.TrafficBinding.BackendRef = "10.0.1.11:8080"
	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatal(err)
	}
}

func TestValidateReleaseProfileMultiSlotGrayRejected(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-slot-a"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	spec.SlotRole = deployunit.SLOT_A
	spec.LaneId = "order-api-prod-canary"
	spec.IntendedSessionType = "gray"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.21:8080",
	}
	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("multi_slot intended=gray must be rejected (use release_shape=gray for gray archive)")
	}
}

// 双槽未声明放量方式：默认「灰度」(slot_rollout)，不再报错留空。
func TestValidateReleaseProfileMultiSlotDefaultsSlotRollout(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-slot-a"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	spec.SlotRole = deployunit.SLOT_A
	spec.LaneId = "order-api-prod-ab"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.21:8080",
	}
	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatalf("empty multi_slot: %v", err)
	}
	if spec.IntendedSessionType != "slot_rollout" {
		t.Fatalf("empty multi_slot must default slot_rollout, got %q", spec.IntendedSessionType)
	}
}

// 用户显式选金丝雀：multi_slot 必须接受，且槽位角色须语义化为 stable（主版本池）。
func TestValidateReleaseProfileMultiSlotCanaryAccepted(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-stable"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	spec.SlotRole = deployunit.SLOT_STABLE
	spec.LaneId = "order-api-prod-ab"
	spec.IntendedSessionType = "canary"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.21:8080",
	}
	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatalf("canary multi_slot: %v", err)
	}
}

// 金丝雀槽位角色必须是 stable/canary，不能混用对等槽 slot_a。
func TestValidateReleaseProfileMultiSlotCanaryRoleMismatch(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-slot-a"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	spec.SlotRole = deployunit.SLOT_A
	spec.LaneId = "order-api-prod-ab"
	spec.IntendedSessionType = "canary"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.21:8080",
	}
	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("canary multi_slot must reject slot_a (use stable/canary roles)")
	}
}

func TestMultiSlotDynamicRole(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-slot-d"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_MULTI_SLOT
	spec.SlotRole = deployunit.SLOT_ROLE("slot_d")
	spec.LaneId = "order-api-prod-ab"
	spec.IntendedSessionType = "slot_rollout"
	spec.TrafficBinding = &deployunit.TrafficBinding{
		Provider:   deployunit.TRAFFIC_PROVIDER_APISIX,
		BackendRef: "10.0.1.21:8080",
	}

	if err := deployunit.ValidateReleaseProfile(spec); err != nil {
		t.Fatalf("slot_d: %v", err)
	}
}

func TestValidationGrayWrongClass(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api-gray"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.CapacityClass = deployunit.CAPACITY_STANDARD
	spec.ReleaseShape = deployunit.SHAPE_GRAY
	spec.SlotRole = deployunit.SLOT_GRAY
	spec.LaneId = "lane-1"

	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("gray shape not allowed on standard class")
	}
}

func TestValidateReleaseProfileRejectsReservedPrePathOnServing(t *testing.T) {
	spec := deployunit.NewCreateDeployUnitSpec()
	spec.AppId = "app"
	spec.ServiceId = "svc"
	spec.EnvironmentId = "env"
	spec.Name = "order-api"
	spec.Platform = deployunit.PLATFORM_K8S
	spec.Kind = deployunit.KIND_DEPLOYMENT
	spec.Exposure.PathPrefix = "/_pre/order-api*"
	if err := deployunit.ValidateReleaseProfile(spec); err == nil {
		t.Fatal("serving must reject /_pre/")
	}
}

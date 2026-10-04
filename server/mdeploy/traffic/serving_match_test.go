package traffic

import (
	"testing"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func TestServingMatchSkipsPreReleaseExposure(t *testing.T) {
	pre := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	pre.ReleaseShape = deployunit.SHAPE_PRE_RELEASE
	pre.SlotRole = deployunit.SLOT_PRE_RELEASE
	pre.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/_pre/shop-web*"}
	serving := deployunit.NewDeployUnit(*deployunit.NewCreateDeployUnitSpec())
	serving.ReleaseShape = deployunit.SHAPE_SINGLE
	serving.SlotRole = deployunit.SLOT_STABLE
	serving.Exposure = deployunit.ExposureSpec{Enabled: true, PathPrefix: "/*"}
	uri, hosts := servingMatch([]*deployunit.DeployUnit{pre, serving})
	if uri != "/*" {
		t.Fatalf("serving uri %s hosts %v", uri, hosts)
	}
}

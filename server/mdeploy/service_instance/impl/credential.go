package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

func resolveRuntimeCredential(ctx context.Context, unit *deployunit.DeployUnit) (endpoint string, cred []byte, err error) {
	if unit == nil || strings.TrimSpace(unit.EnvironmentId) == "" {
		return "", nil, nil
	}
	unit.Target.Normalize()
	endpoint, cred, _, err = facility.ResolveFacilityAccess(
		ctx,
		unit.EnvironmentId,
		facility.KIND_KUBERNETES,
		unit.Target.EffectiveFacilityRef(),
		unit.Target.EffectiveFacilityPool(),
	)
	return endpoint, cred, err
}

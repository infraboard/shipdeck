package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/discovery"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&DiscoveryServiceImpl{})
}

var _ discovery.Service = (*DiscoveryServiceImpl)(nil)

type DiscoveryServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *DiscoveryServiceImpl) Name() string { return discovery.APP_NAME }

func (i *DiscoveryServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}

func (i *DiscoveryServiceImpl) GetCatalog(context.Context) (*discovery.DiscoveryCatalog, error) {
	return discovery.DefaultDiscoveryCatalog(), nil
}

func (i *DiscoveryServiceImpl) ListRegistries(ctx context.Context, environmentID string) ([]discovery.RegistryFacilityItem, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	q := facility.NewQueryFacilityRequest()
	q.EnvironmentId = environmentID
	q.Kind = facility.KIND_SERVICE_REGISTRY
	q.PageSize = 200
	enabled := true
	q.Enabled = &enabled
	set, err := facility.GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]discovery.RegistryFacilityItem, 0, len(set.Items))
	for _, f := range set.Items {
		if f == nil || f.Status == facility.STATUS_DEPRECATED {
			continue
		}
		out = append(out, discovery.RegistryFacilityItem{
			FacilityId:    f.Id,
			Name:          f.Name,
			Provider:      f.Provider,
			Address:       facility.EffectiveAPIEndpoint(f),
			EnvironmentId: f.EnvironmentId,
			Labels:        f.Labels,
			Enabled:       f.Enabled,
		})
	}
	return out, nil
}

func (i *DiscoveryServiceImpl) PreviewInject(ctx context.Context, in *discovery.InjectPreviewRequest) (*discovery.InjectPreview, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	unitID := strings.TrimSpace(in.DeployUnitId)
	if unitID == "" {
		return nil, exception.NewBadRequest("deploy_unit_id is required")
	}
	req := deployunit.NewDescribeDeployUnitRequest(unitID)
	req.Namespace = strings.TrimSpace(in.Namespace)
	unit, err := deployunit.GetService().DescribeDeployUnit(ctx, req)
	if err != nil {
		return nil, err
	}
	var sess *releasesession.ReleaseSession
	if sid := strings.TrimSpace(in.ReleaseSessionId); sid != "" {
		sess, err = releasesession.GetService().DescribeReleaseSession(ctx, &releasesession.DescribeReleaseSessionRequest{
			ReleaseSessionId: sid,
			Namespace:        strings.TrimSpace(in.Namespace),
		})
		if err != nil {
			return nil, err
		}
	}
	env, err := discovery.BuildInjectEnv(ctx, unit, sess)
	if err != nil {
		return nil, err
	}
	tag := ""
	if sess != nil {
		tag = strings.TrimSpace(sess.Progress.ReleaseTag)
	}
	return &discovery.InjectPreview{ReleaseTag: tag, Env: env}, nil
}

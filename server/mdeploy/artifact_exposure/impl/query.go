package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	serviceinstance "github.com/infraboard/shipdeck/server/mdeploy/service_instance"
)

// Query 按 digest 聚合当前运行态暴露面。所有列表读取都用 IN 批量，不在循环里逐实例查库。
func (s *ArtifactExposureServiceImpl) Query(ctx context.Context, in *artifactexposure.QueryRequest) (*artifactexposure.QueryResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	q := &exposureQuery{
		ctx:              ctx,
		db:               datasource.DBFromCtx(ctx),
		req:              in,
		now:              now,
		staleAfter:       time.Duration(in.StaleAfterSeconds) * time.Second,
		artifacts:        map[string][]*artifact.AppArtifact{},
		units:            map[string]*deployunit.DeployUnit{},
		unitsByPair:      map[string][]*deployunit.DeployUnit{},
		instances:        map[string]*serviceinstance.ServiceInstance{},
		instancesByUnit:  map[string][]*serviceinstance.ServiceInstance{},
		imagesByInst:     map[string][]*serviceinstance.ServiceInstanceImage{},
		digestsByUnit:    map[string]map[string]struct{}{},
		serviceNames:     map[string]string{},
		environmentNames: map[string]string{},
	}
	if err := q.load(); err != nil {
		return nil, err
	}
	resp := &artifactexposure.QueryResponse{GeneratedAt: now}
	for _, digest := range in.Digests {
		resp.Items = append(resp.Items, q.build(digest))
	}
	return resp, nil
}

type exposureQuery struct {
	ctx              context.Context
	db               *gorm.DB
	req              *artifactexposure.QueryRequest
	now              time.Time
	staleAfter       time.Duration
	artifacts        map[string][]*artifact.AppArtifact
	units            map[string]*deployunit.DeployUnit
	unitsByPair      map[string][]*deployunit.DeployUnit
	instances        map[string]*serviceinstance.ServiceInstance
	instancesByUnit  map[string][]*serviceinstance.ServiceInstance
	imagesByInst     map[string][]*serviceinstance.ServiceInstanceImage
	digestsByUnit    map[string]map[string]struct{}
	serviceNames     map[string]string
	environmentNames map[string]string
	envFilter        map[string]struct{}
}

func pairKey(serviceID, environmentID string) string {
	return strings.TrimSpace(serviceID) + "\x00" + strings.TrimSpace(environmentID)
}

func (q *exposureQuery) load() error {
	artQuery := q.db.Model(&artifact.AppArtifact{}).
		Where("namespace = ? AND digest IN ?", q.req.Namespace, q.req.Digests)
	if len(q.req.EnvironmentIds) > 0 {
		artQuery = artQuery.Where("environment_id IN ?", q.req.EnvironmentIds)
	}
	var arts []*artifact.AppArtifact
	if err := artQuery.Find(&arts).Error; err != nil {
		return err
	}
	for _, art := range arts {
		if art == nil {
			continue
		}
		if art.Type != artifact.TYPE_IMAGE {
			return exception.NewBadRequest("artifact %s type %s is unsupported for runtime exposure", art.Id, art.Type)
		}
		q.artifacts[art.Digest] = append(q.artifacts[art.Digest], art)
	}

	svcIDs := map[string]struct{}{}
	envIDs := map[string]struct{}{}
	pairSet := map[string]struct{}{}
	for _, art := range arts {
		svcIDs[art.ServiceId] = struct{}{}
		envIDs[art.EnvironmentId] = struct{}{}
		pairSet[pairKey(art.ServiceId, art.EnvironmentId)] = struct{}{}
	}
	if len(svcIDs) > 0 && len(envIDs) > 0 {
		var candidateUnits []*deployunit.DeployUnit
		if err := q.db.Where("namespace = ? AND service_id IN ? AND environment_id IN ?", q.req.Namespace, setKeys(svcIDs), setKeys(envIDs)).
			Find(&candidateUnits).Error; err != nil {
			return err
		}
		for _, unit := range candidateUnits {
			if unit == nil {
				continue
			}
			if _, ok := pairSet[pairKey(unit.ServiceId, unit.EnvironmentId)]; !ok {
				continue
			}
			q.units[unit.Id] = unit
			q.unitsByPair[pairKey(unit.ServiceId, unit.EnvironmentId)] = append(q.unitsByPair[pairKey(unit.ServiceId, unit.EnvironmentId)], unit)
		}
	}

	// 先找 exact image 行，确保「同 digest 但不在候选 service/env 内」的真实命中也不会漏。
	var exactImages []*serviceinstance.ServiceInstanceImage
	if err := q.db.Where("namespace = ? AND observed_digest IN ?", q.req.Namespace, q.req.Digests).
		Find(&exactImages).Error; err != nil {
		return err
	}
	exactInstIDs := map[string]struct{}{}
	for _, img := range exactImages {
		if img != nil && img.ServiceInstanceId != "" {
			exactInstIDs[img.ServiceInstanceId] = struct{}{}
		}
	}
	if len(exactInstIDs) > 0 {
		var rows []struct {
			Id           string
			DeployUnitId string
		}
		if err := q.db.Model(&serviceinstance.ServiceInstance{}).
			Select("id, deploy_unit_id").
			Where("namespace = ? AND id IN ?", q.req.Namespace, setKeys(exactInstIDs)).
			Scan(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			if _, ok := q.units[row.DeployUnitId]; ok {
				continue
			}
			var unit deployunit.DeployUnit
			if err := q.db.Where("namespace = ? AND id = ?", q.req.Namespace, row.DeployUnitId).First(&unit).Error; err != nil {
				continue
			}
			q.units[unit.Id] = &unit
		}
	}

	unitIDs := make([]string, 0, len(q.units))
	for id := range q.units {
		unitIDs = append(unitIDs, id)
	}
	if len(unitIDs) > 0 {
		var allInstances []*serviceinstance.ServiceInstance
		if err := q.db.Where("namespace = ? AND deploy_unit_id IN ?", q.req.Namespace, unitIDs).Find(&allInstances).Error; err != nil {
			return err
		}
		for _, inst := range allInstances {
			if inst == nil {
				continue
			}
			q.instances[inst.Id] = inst
			q.instancesByUnit[inst.DeployUnitId] = append(q.instancesByUnit[inst.DeployUnitId], inst)
		}
	}
	if len(q.instances) > 0 {
		instIDs := make([]string, 0, len(q.instances))
		for id := range q.instances {
			instIDs = append(instIDs, id)
		}
		var images []*serviceinstance.ServiceInstanceImage
		if err := q.db.Where("service_instance_id IN ?", instIDs).Find(&images).Error; err != nil {
			return err
		}
		for _, img := range images {
			if img == nil {
				continue
			}
			q.imagesByInst[img.ServiceInstanceId] = append(q.imagesByInst[img.ServiceInstanceId], img)
			if img.ObservedDigest == "" {
				continue
			}
			if q.digestsByUnit[instUnit(q, img.ServiceInstanceId)] == nil {
				q.digestsByUnit[instUnit(q, img.ServiceInstanceId)] = map[string]struct{}{}
			}
			q.digestsByUnit[instUnit(q, img.ServiceInstanceId)][img.ObservedDigest] = struct{}{}
		}
	}
	q.envFilter = map[string]struct{}{}
	for _, id := range q.req.EnvironmentIds {
		q.envFilter[id] = struct{}{}
	}
	q.loadNames(unitIDs)
	return nil
}

func instUnit(q *exposureQuery, instanceID string) string {
	if inst := q.instances[instanceID]; inst != nil {
		return inst.DeployUnitId
	}
	return ""
}

func setKeys(in map[string]struct{}) []string {
	out := make([]string, 0, len(in))
	for id := range in {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (q *exposureQuery) loadNames(unitIDs []string) {
	if len(unitIDs) == 0 {
		return
	}
	svcIDs := map[string]struct{}{}
	envIDs := map[string]struct{}{}
	for _, id := range unitIDs {
		if unit := q.units[id]; unit != nil {
			svcIDs[unit.ServiceId] = struct{}{}
			envIDs[unit.EnvironmentId] = struct{}{}
		}
	}
	var rows []struct {
		Id          string
		Name        string
		DisplayName string
	}
	if len(svcIDs) > 0 {
		_ = q.db.Table("mflow_services").Select("id, name, display_name").
			Where("id IN ?", setKeys(svcIDs)).Scan(&rows).Error
		for _, row := range rows {
			name := strings.TrimSpace(row.DisplayName)
			if name == "" {
				name = strings.TrimSpace(row.Name)
			}
			q.serviceNames[row.Id] = name
		}
		rows = nil
	}
	if len(envIDs) > 0 {
		_ = q.db.Table("cmdb_environments").Select("id, name, display_name").
			Where("id IN ?", setKeys(envIDs)).Scan(&rows).Error
		for _, row := range rows {
			name := strings.TrimSpace(row.DisplayName)
			if name == "" {
				name = strings.TrimSpace(row.Name)
			}
			q.environmentNames[row.Id] = name
		}
	}
}

func (q *exposureQuery) allowedUnit(unit *deployunit.DeployUnit) bool {
	if unit == nil {
		return false
	}
	if len(q.envFilter) == 0 {
		return true
	}
	_, ok := q.envFilter[unit.EnvironmentId]
	return ok
}

func (q *exposureQuery) included(inst *serviceinstance.ServiceInstance) bool {
	if inst == nil {
		return false
	}
	if q.req.IncludeInactive {
		return true
	}
	return inst.Status == serviceinstance.INSTANCE_STATUS_RUNNING || inst.Status == serviceinstance.INSTANCE_STATUS_UNHEALTHY
}

func (q *exposureQuery) stale(inst *serviceinstance.ServiceInstance) bool {
	if inst == nil || inst.ObservedAt == nil {
		return true
	}
	return q.now.Sub(*inst.ObservedAt) > q.staleAfter
}

func (q *exposureQuery) build(digest string) *artifactexposure.DigestExposure {
	out := &artifactexposure.DigestExposure{
		Digest:             digest,
		RelatedArtifactIds: []string{},
		Deployments:        []artifactexposure.DeploymentExposure{},
		Unresolved:         []artifactexposure.UnresolvedExposure{},
		PageNumber:         q.req.PageNumber,
		PageSize:           q.req.PageSize,
	}
	arts := q.artifacts[digest]
	relatedIDs := map[string]struct{}{}
	pairSet := map[string]struct{}{}
	for _, art := range arts {
		if art == nil {
			continue
		}
		out.RelatedArtifactIds = append(out.RelatedArtifactIds, art.Id)
		relatedIDs[art.Id] = struct{}{}
		pairSet[pairKey(art.ServiceId, art.EnvironmentId)] = struct{}{}
	}
	sort.Strings(out.RelatedArtifactIds)

	candidateUnitSet := map[string]struct{}{}
	for pair := range pairSet {
		for _, unit := range q.unitsByPair[pair] {
			if unit != nil {
				candidateUnitSet[unit.Id] = struct{}{}
			}
		}
	}
	for unitID, digests := range q.digestsByUnit {
		if _, ok := digests[digest]; ok {
			candidateUnitSet[unitID] = struct{}{}
		}
	}

	candidateUnitIDs := make([]string, 0, len(candidateUnitSet))
	for id := range candidateUnitSet {
		candidateUnitIDs = append(candidateUnitIDs, id)
	}
	sort.Strings(candidateUnitIDs)

	summary := &out.Summary
	var lastObserved *time.Time
	for _, unitID := range candidateUnitIDs {
		unit := q.units[unitID]
		if !q.allowedUnit(unit) {
			continue
		}
		instances := q.includedInstances(unitID)
		for _, inst := range instances {
			summary.Coverage.TotalInstances++
			if len(q.imagesByInst[inst.Id]) > 0 {
				summary.Coverage.ObservedInstances++
			}
			if inst.ObservedAt != nil && (lastObserved == nil || inst.ObservedAt.After(*lastObserved)) {
				t := *inst.ObservedAt
				lastObserved = &t
			}
		}
		exactInstances := q.exactInstances(instances, digest)
		suspected := false
		if len(exactInstances) == 0 {
			suspected = q.suspected(instances, arts, unit)
		}
		if len(exactInstances) > 0 {
			summary.ExactDeployments++
			summary.ExactRunningInstances += len(exactInstances)
			for _, inst := range exactInstances {
				if inst.Ready {
					summary.ReadyInstances++
				}
				if q.stale(inst) {
					summary.StaleInstances++
				}
			}
			dep := q.deployment(unit, digest, exactInstances, "exact", "observed_digest", relatedIDs, pairSet, arts)
			summary.ActiveEntrypoints += len(dep.Entrypoints.Active)
			out.Deployments = append(out.Deployments, dep)
		} else if suspected {
			summary.SuspectedDeployments++
			dep := q.deployment(unit, digest, instances, "suspected", "image_tag", relatedIDs, pairSet, arts)
			out.Deployments = append(out.Deployments, dep)
		} else if q.desiredOnly(unit, relatedIDs) {
			summary.DesiredOnlyDeployments++
			dep := q.deployment(unit, digest, instances, "desired_only", "workload_desired", relatedIDs, pairSet, arts)
			out.Deployments = append(out.Deployments, dep)
		}

		// Unresolved：候选单元里未 exact / 未 suspected 的当前实例；按 unit+reason 聚合。
		reasonCounts := map[string]int{}
		for _, inst := range instances {
			if q.isExactInstance(inst, digest) || q.instanceSuspected(inst, arts, unit) {
				continue
			}
			reasonCounts[q.unresolvedReason(inst)]++
			summary.UnresolvedInstances++
		}
		for _, reason := range sortedKeysInt(reasonCounts) {
			out.Unresolved = append(out.Unresolved, artifactexposure.UnresolvedExposure{
				DeployUnitId: unit.Id, ServiceId: unit.ServiceId, EnvironmentId: unit.EnvironmentId,
				Reason: reason, InstanceCount: reasonCounts[reason],
			})
		}
	}
	out.Summary = *summary
	out.Summary.Coverage.LastObservedAt = lastObserved
	out.Summary.UnresolvedInstances = summary.UnresolvedInstances
	out.TotalDeployments = len(out.Deployments)
	sortDeployments(out.Deployments)

	start := (q.req.PageNumber - 1) * q.req.PageSize
	if start < 0 {
		start = 0
	}
	end := start + q.req.PageSize
	if start >= len(out.Deployments) {
		out.Deployments = []artifactexposure.DeploymentExposure{}
	} else {
		if end > len(out.Deployments) {
			end = len(out.Deployments)
		}
		out.Truncated = end < len(out.Deployments)
		out.Deployments = out.Deployments[start:end]
	}
	if start < len(out.Deployments) {
		out.Truncated = start+len(out.Deployments) < out.TotalDeployments
	}
	return out
}

func (q *exposureQuery) includedInstances(unitID string) []*serviceinstance.ServiceInstance {
	out := make([]*serviceinstance.ServiceInstance, 0)
	for _, inst := range q.instancesByUnit[unitID] {
		if q.included(inst) {
			out = append(out, inst)
		}
	}
	return out
}

func (q *exposureQuery) isExactInstance(inst *serviceinstance.ServiceInstance, digest string) bool {
	for _, img := range q.imagesByInst[inst.Id] {
		if img.ObservedDigest == digest {
			return true
		}
	}
	return false
}

func (q *exposureQuery) exactInstances(instances []*serviceinstance.ServiceInstance, digest string) []*serviceinstance.ServiceInstance {
	out := make([]*serviceinstance.ServiceInstance, 0)
	for _, inst := range instances {
		if q.isExactInstance(inst, digest) {
			out = append(out, inst)
		}
	}
	return out
}

func (q *exposureQuery) instanceSuspected(inst *serviceinstance.ServiceInstance, arts []*artifact.AppArtifact, unit *deployunit.DeployUnit) bool {
	for _, img := range q.imagesByInst[inst.Id] {
		for _, art := range arts {
			if art.ServiceId != unit.ServiceId || art.EnvironmentId != unit.EnvironmentId {
				continue
			}
			if imageMatchesArtifactRef(img.Image, art) {
				return true
			}
		}
	}
	return false
}

func (q *exposureQuery) suspected(instances []*serviceinstance.ServiceInstance, arts []*artifact.AppArtifact, unit *deployunit.DeployUnit) bool {
	for _, inst := range instances {
		if q.instanceSuspected(inst, arts, unit) {
			return true
		}
	}
	return false
}

func (q *exposureQuery) desiredOnly(unit *deployunit.DeployUnit, relatedIDs map[string]struct{}) bool {
	if unit == nil {
		return false
	}
	_, ok := relatedIDs[strings.TrimSpace(unit.WorkloadSpec.ArtifactId)]
	return ok
}

func imageMatchesArtifactRef(image string, art *artifact.AppArtifact) bool {
	image = strings.TrimSpace(image)
	if image == "" || art == nil {
		return false
	}
	// artifact.Repository 可能是短仓库名，URI 可能是完整 registry/repo:tag；两种都做后缀匹配。
	refs := []string{}
	if strings.TrimSpace(art.URI) != "" {
		refs = append(refs, strings.TrimSpace(art.URI))
	}
	if art.Repository != "" && art.Tag != "" {
		refs = append(refs, art.Repository+":"+art.Tag)
	}
	for _, ref := range refs {
		if image == ref || strings.HasSuffix(image, "/"+ref) {
			return true
		}
	}
	return false
}

func (q *exposureQuery) unresolvedReason(inst *serviceinstance.ServiceInstance) string {
	imgs := q.imagesByInst[inst.Id]
	if len(imgs) == 0 {
		return "no_container_status_image"
	}
	hasDigest := false
	for _, img := range imgs {
		if strings.TrimSpace(img.ObservedDigest) != "" {
			hasDigest = true
			break
		}
	}
	if !hasDigest {
		return "image_tag_only"
	}
	return "digest_mismatch"
}

func (q *exposureQuery) deployment(
	unit *deployunit.DeployUnit,
	digest string,
	instances []*serviceinstance.ServiceInstance,
	confidence, basis string,
	relatedIDs map[string]struct{}, pairSet map[string]struct{}, arts []*artifact.AppArtifact,
) artifactexposure.DeploymentExposure {
	dep := artifactexposure.DeploymentExposure{
		DeployUnitId:      unit.Id,
		DeployUnitName:    unit.Name,
		ServiceId:         unit.ServiceId,
		ServiceName:       q.serviceNames[unit.ServiceId],
		EnvironmentId:     unit.EnvironmentId,
		EnvironmentName:   q.environmentNames[unit.EnvironmentId],
		SlotRole:          string(unit.SlotRole),
		Phase:             string(unit.Phase),
		DesiredArtifactId: strings.TrimSpace(unit.WorkloadSpec.ArtifactId),
		Match:             artifactexposure.Match{Confidence: confidence, Basis: basis},
		InstanceCount:     len(instances),
		Instances:         make([]artifactexposure.InstanceExposure, 0),
		Entrypoints:       buildEntrypoints(unit),
	}
	if confidence == "exact" {
		dep.Match.Digest = digest
	}
	for _, inst := range instances {
		if inst.Ready {
			dep.ReadyInstanceCount++
		}
		item := artifactexposure.InstanceExposure{
			Id: inst.Id, Status: string(inst.Status), Ready: inst.Ready,
			NodeName: inst.Location.NodeName, PodName: inst.Location.PodName, Address: inst.Location.Address,
			ObservedAt: inst.ObservedAt, Stale: q.stale(inst), Images: []artifactexposure.ImageObservation{},
		}
		for _, img := range q.imagesByInst[inst.Id] {
			item.Images = append(item.Images, artifactexposure.ImageObservation{
				Container: img.ContainerName, ContainerType: string(img.ContainerType),
				Image: img.Image, ImageId: img.ImageID, ObservedDigest: img.ObservedDigest, ObservedAt: img.ObservedAt,
			})
		}
		dep.Instances = append(dep.Instances, item)
	}
	if !q.req.IncludeInstances {
		dep.Instances = nil
	}
	for _, art := range arts {
		if art == nil || art.ServiceId != unit.ServiceId || art.EnvironmentId != unit.EnvironmentId {
			continue
		}
		if _, ok := relatedIDs[art.Id]; ok {
			dep.MatchedArtifactIds = append(dep.MatchedArtifactIds, art.Id)
		}
	}
	if len(dep.MatchedArtifactIds) == 0 {
		for id := range relatedIDs {
			dep.MatchedArtifactIds = append(dep.MatchedArtifactIds, id)
		}
	}
	sort.Strings(dep.MatchedArtifactIds)
	return dep
}

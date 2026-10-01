package apprelease

import "strings"

// ArtifactLineageView 血缘判定所需的最小制品视图（digest / promoted_from）。
type ArtifactLineageView struct {
	Id             string
	Digest         string
	PromotedFromId string
}

// SameLineage 判定 candidate 是否与 upstream 同源：同一 Id、同 digest，或直接 promoted_from。
func SameLineage(upstream, candidate ArtifactLineageView) bool {
	upID := strings.TrimSpace(upstream.Id)
	candID := strings.TrimSpace(candidate.Id)
	if upID == "" || candID == "" {
		return false
	}
	if upID == candID {
		return true
	}
	upDig := strings.TrimSpace(upstream.Digest)
	candDig := strings.TrimSpace(candidate.Digest)
	if upDig != "" && candDig != "" && upDig == candDig {
		return true
	}
	if strings.TrimSpace(candidate.PromotedFromId) == upID {
		return true
	}
	return false
}

// PrevStage 返回路径上 order 紧邻的上一阶段；没有则 nil。
func PrevStage(rel *ApplicationRelease, stage *ReleaseStage) *ReleaseStage {
	if rel == nil || stage == nil || len(rel.Stages) == 0 {
		return nil
	}
	var best *ReleaseStage
	for i := range rel.Stages {
		s := &rel.Stages[i]
		if !stageBefore(s, stage) {
			continue
		}
		if best == nil || stageBefore(best, s) {
			best = s
		}
	}
	return best
}

// BindingByService 在 bindings 中找 service_id 对应行。
func BindingByService(bindings []ServiceBinding, serviceID string) *ServiceBinding {
	want := strings.TrimSpace(serviceID)
	if want == "" {
		return nil
	}
	for i := range bindings {
		if strings.TrimSpace(bindings[i].ServiceId) == want {
			return &bindings[i]
		}
	}
	return nil
}

// LineageMissingServices 列出下一阶段相对上一阶段缺同源绑定的服务 Id。
// artByID 须覆盖两侧绑定的 artifact_id；缺视图视为非同源。
func LineageMissingServices(
	prevBindings, nextBindings []ServiceBinding,
	artByID map[string]ArtifactLineageView,
) []string {
	if artByID == nil {
		artByID = map[string]ArtifactLineageView{}
	}
	var missing []string
	for _, pb := range prevBindings {
		sid := strings.TrimSpace(pb.ServiceId)
		prevArtID := strings.TrimSpace(pb.ArtifactId)
		if sid == "" || prevArtID == "" {
			continue
		}
		nb := BindingByService(nextBindings, sid)
		if nb == nil || strings.TrimSpace(nb.ArtifactId) == "" {
			missing = append(missing, sid)
			continue
		}
		up, okUp := artByID[prevArtID]
		cand, okCand := artByID[strings.TrimSpace(nb.ArtifactId)]
		if !okUp {
			up = ArtifactLineageView{Id: prevArtID}
		}
		if !okCand {
			cand = ArtifactLineageView{Id: strings.TrimSpace(nb.ArtifactId)}
		}
		if !SameLineage(up, cand) {
			missing = append(missing, sid)
		}
	}
	return missing
}

// LineageOKForBinding 单行是否相对上一阶段同源。路径起点或无上一绑定制品时视为 true。
func LineageOKForBinding(
	prev *ReleaseStage,
	serviceID, artifactID string,
	artByID map[string]ArtifactLineageView,
) bool {
	if prev == nil {
		return true
	}
	pb := BindingByService(prev.Bindings, serviceID)
	if pb == nil || strings.TrimSpace(pb.ArtifactId) == "" {
		return strings.TrimSpace(artifactID) == ""
	}
	if strings.TrimSpace(artifactID) == "" {
		return false
	}
	if artByID == nil {
		artByID = map[string]ArtifactLineageView{}
	}
	upID := strings.TrimSpace(pb.ArtifactId)
	up, ok := artByID[upID]
	if !ok {
		up = ArtifactLineageView{Id: upID}
	}
	cand, ok := artByID[strings.TrimSpace(artifactID)]
	if !ok {
		cand = ArtifactLineageView{Id: strings.TrimSpace(artifactID)}
	}
	return SameLineage(up, cand)
}

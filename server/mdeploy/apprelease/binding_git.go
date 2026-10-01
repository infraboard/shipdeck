package apprelease

import "strings"

// ArtifactGit 制品上的源代码坐标，用来在发版单里核对分支和提交。
type ArtifactGit struct {
	Ref string
	Sha string
}

// MergeAutoLatestBindings 用最新制品替换各服务的 artifact_id，保留原来的会话和部署单元。
// 这样重填之后仍能看到上一轮发布，同时用线上制品判断这一版有没有部署。
func MergeAutoLatestBindings(existing, latest []ServiceBinding) []ServiceBinding {
	prev := map[string]ServiceBinding{}
	for _, b := range existing {
		id := strings.TrimSpace(b.ServiceId)
		if id != "" {
			prev[id] = b
		}
	}
	out := make([]ServiceBinding, 0, len(latest))
	for _, n := range latest {
		old, ok := prev[strings.TrimSpace(n.ServiceId)]
		if !ok {
			out = append(out, n)
			continue
		}
		if strings.TrimSpace(n.DeployUnitId) == "" {
			n.DeployUnitId = old.DeployUnitId
		}
		n.SessionId = old.SessionId
		if n.ConfigReleaseNo == nil {
			n.ConfigReleaseNo = old.ConfigReleaseNo
		}
		out = append(out, n)
	}
	return out
}

// AnnotateBindingGit 按 artifact_id 把分支和提交写到各阶段绑定上。找不到的制品保持空白。
func AnnotateBindingGit(rel *ApplicationRelease, byArtifact map[string]ArtifactGit) {
	if rel == nil || len(byArtifact) == 0 {
		return
	}
	for i := range rel.Stages {
		for j := range rel.Stages[i].Bindings {
			b := &rel.Stages[i].Bindings[j]
			g, ok := byArtifact[strings.TrimSpace(b.ArtifactId)]
			if !ok {
				continue
			}
			b.GitRef = strings.TrimSpace(g.Ref)
			b.GitSha = strings.TrimSpace(g.Sha)
		}
	}
}

package impl

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	"github.com/infraboard/mcube/v2/exception"
)

// promoteLaneCount 与 docs/templates/_shared/artifact-promote.pipeline.json 的泳道数一致。
const promoteLaneCount = 8

func promoteImageRef(repository, tag, uri string) string {
	repository = strings.TrimSpace(repository)
	tag = strings.TrimSpace(tag)
	uri = strings.TrimSpace(uri)
	// 短 repository（无 registry 主机）优先用完整 URI，避免晋升/下发丢 127.0.0.1:5001。
	if uri != "" && (repository == "" || !imageRefHasRegistryHost(repository)) {
		return uri
	}
	if repository != "" && tag != "" {
		return repository + ":" + tag
	}
	if repository != "" {
		return repository
	}
	return uri
}

func imageRefHasRegistryHost(ref string) bool {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return false
	}
	first := ref
	if i := strings.Index(ref, "/"); i >= 0 {
		first = ref[:i]
	}
	return strings.Contains(first, ".") || strings.Contains(first, ":") || first == "localhost"
}

func promoteLaneParams(bindings []apprelease.ServiceBinding, imageByArtifact map[string]string) ([]*pipeline.PipelineRunParam, error) {
	type lane struct {
		artifactID string
		serviceID  string
		image      string
	}
	lanes := make([]lane, 0, len(bindings))
	for _, b := range bindings {
		artifactID := strings.TrimSpace(b.ArtifactId)
		if artifactID == "" {
			continue
		}
		image := strings.TrimSpace(imageByArtifact[artifactID])
		if image == "" {
			return nil, exception.NewBadRequest("制品 %s 没有镜像地址，不能晋升", artifactID)
		}
		lanes = append(lanes, lane{
			artifactID: artifactID,
			serviceID:  strings.TrimSpace(b.ServiceId),
			image:      image,
		})
	}
	if len(lanes) > promoteLaneCount {
		return nil, exception.NewBadRequest("这次有 %d 个制品要晋升，默认模板一次最多 %d 个", len(lanes), promoteLaneCount)
	}
	params := make([]*pipeline.PipelineRunParam, 0, promoteLaneCount*3)
	for i := 0; i < promoteLaneCount; i++ {
		artifactID, serviceID, image := "", "", ""
		if i < len(lanes) {
			artifactID = lanes[i].artifactID
			serviceID = lanes[i].serviceID
			image = lanes[i].image
		}
		params = append(params,
			&pipeline.PipelineRunParam{Name: fmt.Sprintf("source_artifact_id_%d", i), Value: artifactID},
			&pipeline.PipelineRunParam{Name: fmt.Sprintf("source_service_id_%d", i), Value: serviceID},
			&pipeline.PipelineRunParam{Name: fmt.Sprintf("source_image_%d", i), Value: image},
		)
	}
	return params, nil
}

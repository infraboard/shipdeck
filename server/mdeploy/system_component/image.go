package systemcomponent

import (
	"fmt"
	"strings"
)

// SplitImage 把组件镜像拆成「仓库引用 + tag」。
//
// 为什么必须拆：部署平台以 artifact_ref + artifact_tag 建模镜像，
// `CreateServiceDeploy` 校验**要求 artifact_tag 或 artifact_id 至少有一个**。
// 只塞 ArtifactRef（哪怕里面已经带了 tag）会被直接拒掉：
//
//	artifact_tag or artifact_id is required
//
// 注意 ":" 只有在最后一个 "/" 之后才算 tag 分隔符 ——
// 否则 "host:5000/apisix" 会被误拆成 ref="host"、tag="5000/apisix"。
func SplitImage(image string) (ref, tag string, err error) {
	img := strings.TrimSpace(image)
	if img == "" {
		return "", "", fmt.Errorf("镜像不能为空")
	}
	if strings.Contains(img, "@") {
		// digest 形式（repo@sha256:...）不拆：tag 里带 ":" 会让下游的镜像拼接走偏，
		// 这类镜像应改用 artifact_id 走制品流程。
		return "", "", fmt.Errorf("暂不支持 digest 形式的组件镜像 %q，请使用 repo:tag", img)
	}
	lastSlash := strings.LastIndex(img, "/")
	lastColon := strings.LastIndex(img, ":")
	if lastColon > lastSlash {
		ref = strings.TrimSpace(img[:lastColon])
		tag = strings.TrimSpace(img[lastColon+1:])
	} else {
		ref = img
	}
	if ref == "" {
		return "", "", fmt.Errorf("镜像 %q 缺少仓库部分", img)
	}
	if tag == "" {
		return "", "", fmt.Errorf("组件镜像 %q 必须带 tag（平台按 artifact_ref + artifact_tag 建模，缺 tag 会被部署校验拒绝）", img)
	}
	return ref, tag, nil
}

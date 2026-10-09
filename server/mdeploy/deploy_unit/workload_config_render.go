package deployunit

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	awsmanifest "github.com/infraboard/shipdeck/server/pkg/aws"
	"github.com/infraboard/shipdeck/server/pkg/kube"
	vmmanifest "github.com/infraboard/shipdeck/server/pkg/vm"
)

// BuildWorkloadConfigResponse 从 DeployUnit 组装 GET 响应。
func BuildWorkloadConfigResponse(unit *DeployUnit) *WorkloadConfigResponse {
	if unit == nil {
		return nil
	}
	unit.Target.Normalize()
	unit.WorkloadSpec.KindSpec = ensureKindSpec(unit.WorkloadSpec.KindSpec)
	mode := manifestMode(unit.WorkloadSpec.KindSpec)
	manifests := extractManifests(unit)
	if len(manifests) == 0 {
		if unit.Platform == PLATFORM_K8S && isK8sWorkloadKind(unit.Kind) {
			manifests = defaultK8sManifests(unit)
		} else if unit.Platform == PLATFORM_VM && unit.Kind == KIND_INSTANCE_GROUP {
			manifests = defaultVmInstanceGroupManifests(unit)
		} else if isAwsLambda(unit) {
			manifests = defaultAwsLambdaManifests(unit)
		} else if isAwsCfnStack(unit) {
			manifests = defaultAwsCfnStackManifests(unit)
		}
	}
	return &WorkloadConfigResponse{
		DeployUnitId: unit.Id,
		Platform:     unit.Platform,
		Kind:         unit.Kind,
		ManifestMode: mode,
		WorkloadSpec: unit.WorkloadSpec,
		Exposure:     unit.Exposure,
		Manifests:    manifests,
		TargetSummary: TargetSummary{
			K8sNamespace: K8sNamespaceForUnit(unit),
			FacilityRef:  unit.Target.EffectiveFacilityRef(),
			FacilityPool: unit.Target.EffectiveFacilityPool(),
			HostGroupId:  unit.Target.HostGroupId,
			Region:       unit.Target.Region,
			AccountRef:   unit.Target.AccountRef,
			StackName:    unit.Target.StackName,
		},
		UpdatedAt: unit.UpdateAt,
	}
}

func ensureKindSpec(ks map[string]any) map[string]any {
	if ks == nil {
		return map[string]any{}
	}
	return ks
}

func manifestMode(ks map[string]any) string {
	if ks == nil {
		return WORKLOAD_CONFIG_MODE_VISUAL
	}
	if v, ok := ks["manifest_mode"].(string); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return WORKLOAD_CONFIG_MODE_VISUAL
}

func extractManifests(unit *DeployUnit) map[string]string {
	out := map[string]string{}
	ks := unit.WorkloadSpec.KindSpec
	if ks == nil {
		return out
	}
	if raw, ok := ks["manifests"].(map[string]any); ok {
		for k, v := range raw {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				out[k] = s
			}
		}
	}
	if dep, ok := ks["manifests"].(map[string]interface{}); ok {
		for k, v := range dep {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				out[k] = s
			}
		}
	}
	if yaml := strings.TrimSpace(stringFromAny(ks["manifest_yaml"])); yaml != "" {
		key := workloadManifestKey(unit)
		out[key] = yaml
	}
	return out
}

// DeclaredManifests 单元自己声明的清单（map[kind]yaml）。为空表示还没落过清单，交给模板生成。
func DeclaredManifests(unit *DeployUnit) map[string]string {
	return extractManifests(unit)
}

// DesiredKubeDocs 单元最终要下发的 K8s 文档：**单元自己声明的清单为准**，没有才用默认模板生成。
// 与配置预览（RenderWorkloadConfig）保持同一优先级，避免「页面/配置里看到一套、部署又是另一套」。
// 返回 kube 包可直接 apply 的类型，省掉中间一次转换。
func DesiredKubeDocs(unit *DeployUnit) []kube.WorkloadManifestDoc {
	if unit == nil || unit.Platform != PLATFORM_K8S {
		return nil
	}
	manifests := extractManifests(unit)
	if len(manifests) == 0 {
		if !isK8sWorkloadKind(unit.Kind) {
			return nil
		}
		manifests = defaultK8sManifests(unit)
	}
	keys := make([]string, 0, len(manifests))
	for k := range manifests {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	docs := make([]kube.WorkloadManifestDoc, 0, len(keys))
	for _, k := range keys {
		if strings.TrimSpace(manifests[k]) == "" {
			continue
		}
		docs = append(docs, kube.WorkloadManifestDoc{Kind: k, YAML: manifests[k]})
	}
	return docs
}

func workloadManifestKey(unit *DeployUnit) string {
	if unit == nil {
		return "deployment"
	}
	if unit.Platform == PLATFORM_VM && unit.Kind == KIND_INSTANCE_GROUP {
		return "instance_group"
	}
	if unit.Platform == PLATFORM_AWS && unit.Kind == KIND_LAMBDA {
		return "lambda"
	}
	if unit.Platform == PLATFORM_AWS && unit.Kind == KIND_CFN_STACK {
		return "cfn_stack"
	}
	if unit.Kind == KIND_STATEFULSET {
		return "statefulset"
	}
	return "deployment"
}

func k8sWorkloadDocKind(unit *DeployUnit) string {
	if unit != nil && unit.Kind == KIND_STATEFULSET {
		return "StatefulSet"
	}
	return "Deployment"
}

func isK8sWorkloadKind(kind UNIT_KIND) bool {
	switch kind {
	case KIND_DEPLOYMENT, KIND_STATEFULSET:
		return true
	default:
		return false
	}
}

func isVmInstanceGroup(unit *DeployUnit) bool {
	return unit != nil && unit.Platform == PLATFORM_VM && unit.Kind == KIND_INSTANCE_GROUP
}

func isAwsLambda(unit *DeployUnit) bool {
	return unit != nil && unit.Platform == PLATFORM_AWS && unit.Kind == KIND_LAMBDA
}

func isAwsCfnStack(unit *DeployUnit) bool {
	return unit != nil && unit.Platform == PLATFORM_AWS && unit.Kind == KIND_CFN_STACK
}

func stringFromAny(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func K8sNamespaceForUnit(unit *DeployUnit) string {
	if unit == nil {
		return "default"
	}
	ns := strings.TrimSpace(unit.Target.K8sNamespace)
	if ns == "" {
		return "default"
	}
	return ns
}

func defaultK8sManifests(unit *DeployUnit) map[string]string {
	out := map[string]string{}
	key := workloadManifestKey(unit)
	if unit.Kind == KIND_STATEFULSET {
		out[key] = renderStatefulSetYAML(unit)
	} else {
		out[key] = renderDeploymentYAML(unit)
	}
	if unit.Exposure.Enabled {
		out["service"] = renderServiceYAML(unit)
		if unit.Exposure.Type == EXPOSURE_INGRESS {
			out["ingress"] = renderIngressYAML(unit)
		}
	}
	return out
}

func renderDeploymentYAML(unit *DeployUnit) string {
	ws := unit.WorkloadSpec
	ks := ensureKindSpec(ws.KindSpec)
	ns := K8sNamespaceForUnit(unit)
	name := workloadNameForUnit(unit)
	image := composeImageRef(ws)
	replicas := 1
	if ws.Replicas != nil {
		replicas = *ws.Replicas
	}
	res := resourceMap(ks)
	cpuReq := strOr(res, "cpu_request", "100m")
	memReq := strOr(res, "memory_request", "128Mi")
	cpuLim := strOr(res, "cpu_limit", "1")
	memLim := strOr(res, "memory_limit", "512Mi")
	targetPort := containerPortForUnit(unit)
	probeBlock := renderProbeBlock(ks, targetPort)
	return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  replicas: %d
  selector:
    matchLabels:
      app.kubernetes.io/name: %s
  template:
    metadata:
      labels:
        app.kubernetes.io/name: %s
    spec:
      containers:
        - name: %s
          image: %s
          ports:
            - name: http
              containerPort: %d
%s          resources:
            requests:
              cpu: %s
              memory: %s
            limits:
              cpu: %s
              memory: %s
`, name, ns, name, replicas, name, name, name, image, targetPort, probeBlock, cpuReq, memReq, cpuLim, memLim)
}

func renderStatefulSetYAML(unit *DeployUnit) string {
	ws := unit.WorkloadSpec
	ks := ensureKindSpec(ws.KindSpec)
	ns := K8sNamespaceForUnit(unit)
	name := workloadNameForUnit(unit)
	image := composeImageRef(ws)
	replicas := 1
	if ws.Replicas != nil {
		replicas = *ws.Replicas
	}
	res := resourceMap(ks)
	cpuReq := strOr(res, "cpu_request", "100m")
	memReq := strOr(res, "memory_request", "128Mi")
	cpuLim := strOr(res, "cpu_limit", "1")
	memLim := strOr(res, "memory_limit", "512Mi")
	targetPort := containerPortForUnit(unit)
	probeBlock := renderProbeBlock(ks, targetPort)
	return fmt.Sprintf(`apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  serviceName: %s
  replicas: %d
  selector:
    matchLabels:
      app.kubernetes.io/name: %s
  template:
    metadata:
      labels:
        app.kubernetes.io/name: %s
    spec:
      containers:
        - name: %s
          image: %s
          ports:
            - name: http
              containerPort: %d
%s          resources:
            requests:
              cpu: %s
              memory: %s
            limits:
              cpu: %s
              memory: %s
`, name, ns, name, name, replicas, name, name, name, image, targetPort, probeBlock, cpuReq, memReq, cpuLim, memLim)
}

// K8sServiceTypeForExposure 暴露方式 → k8s Service `spec.type`（**唯一定义** ✓）。
//
// 两处共用它：① 渲染清单（`renderServiceYAML` ✓）；② 对账**从现实读**回来比对
// （`reconcile` 的 `exposure_drift` ✓）。**不要**在各处再写一遍 switch ✗ ——
// 一致 `cluster_ip` / `ingress` 都是 ClusterIP（ingress 另由 Ingress 对象承接 ✓）。
func K8sServiceTypeForExposure(t EXPOSURE_TYPE) string {
	switch t {
	case EXPOSURE_NODE_PORT:
		return "NodePort"
	case EXPOSURE_LOAD_BALANCER:
		return "LoadBalancer"
	default:
		return "ClusterIP"
	}
}

func renderServiceYAML(unit *DeployUnit) string {
	name := workloadNameForUnit(unit)
	ns := K8sNamespaceForUnit(unit)
	svcType := K8sServiceTypeForExposure(unit.Exposure.Type)
	port := 80
	targetPort := 8080
	if len(unit.Exposure.Ports) > 0 {
		if unit.Exposure.Ports[0].Port > 0 {
			port = unit.Exposure.Ports[0].Port
		}
		tp := unit.Exposure.Ports[0].TargetPort
		if tp > 0 {
			targetPort = tp
		}
	}
	return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  type: %s
  selector:
    app.kubernetes.io/name: %s
  ports:
    - name: http
      port: %d
      targetPort: %d
      protocol: TCP
`, name, ns, name, svcType, name, port, targetPort)
}

func renderIngressYAML(unit *DeployUnit) string {
	name := workloadNameForUnit(unit)
	ns := K8sNamespaceForUnit(unit)
	pathPrefix := strings.TrimSpace(unit.Exposure.PathPrefix)
	if pathPrefix == "" {
		pathPrefix = "/"
	}
	if !strings.HasPrefix(pathPrefix, "/") {
		pathPrefix = "/" + pathPrefix
	}
	port := 80
	if len(unit.Exposure.Ports) > 0 && unit.Exposure.Ports[0].Port > 0 {
		port = unit.Exposure.Ports[0].Port
	}
	hosts := unit.Exposure.Hosts
	if len(hosts) == 0 {
		hosts = []string{"example.com"}
	}
	var rules strings.Builder
	for i, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		if i > 0 {
			rules.WriteString("\n")
		}
		rules.WriteString(fmt.Sprintf(`    - host: %s
      http:
        paths:
          - path: %s
            pathType: Prefix
            backend:
              service:
                name: %s
                port:
                  number: %d`, host, pathPrefix, name, port))
	}
	return fmt.Sprintf(`apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  rules:
%s
`, name, ns, name, rules.String())
}

func containerPortForUnit(unit *DeployUnit) int {
	targetPort := 8080
	if len(unit.Exposure.Ports) > 0 {
		tp := unit.Exposure.Ports[0].TargetPort
		if tp > 0 {
			targetPort = tp
		} else if unit.Exposure.Ports[0].Port > 0 {
			targetPort = unit.Exposure.Ports[0].Port
		}
	}
	return targetPort
}

func renderProbeBlock(ks map[string]any, targetPort int) string {
	if ks == nil {
		return ""
	}
	raw, ok := ks["probes"].(map[string]any)
	if !ok {
		return ""
	}
	var lines []string
	if probeEnabled(raw, "readiness") {
		path := probePath(raw, "readiness", DefaultProbePath)
		port := probePort(raw, "readiness", targetPort)
		lines = append(lines, fmt.Sprintf(`          readinessProbe:
            httpGet:
              path: %s
              port: %d
            initialDelaySeconds: 5
            periodSeconds: 10
`, path, port))
	}
	if probeEnabled(raw, "liveness") {
		path := probePath(raw, "liveness", DefaultProbePath)
		port := probePort(raw, "liveness", targetPort)
		lines = append(lines, fmt.Sprintf(`          livenessProbe:
            httpGet:
              path: %s
              port: %d
            initialDelaySeconds: 15
            periodSeconds: 20
`, path, port))
	}
	return strings.Join(lines, "")
}

func probeEnabled(raw map[string]any, key string) bool {
	sub, ok := raw[key].(map[string]any)
	if !ok {
		return false
	}
	if v, ok := sub["enabled"].(bool); ok {
		return v
	}
	return false
}

func probePath(raw map[string]any, key, def string) string {
	sub, ok := raw[key].(map[string]any)
	if !ok {
		return def
	}
	if v := strings.TrimSpace(stringFromAny(sub["path"])); v != "" {
		return v
	}
	return def
}

func probePort(raw map[string]any, key string, def int) int {
	sub, ok := raw[key].(map[string]any)
	if !ok {
		return def
	}
	switch v := sub["port"].(type) {
	case int:
		if v > 0 {
			return v
		}
	case int64:
		if v > 0 {
			return int(v)
		}
	case float64:
		if v > 0 {
			return int(v)
		}
	}
	return def
}

func workloadNameForUnit(unit *DeployUnit) string { return WorkloadName(unit) }

func deploymentNameForUnit(unit *DeployUnit) string {
	return workloadNameForUnit(unit)
}

func composeImageRef(ws WorkloadSpec) string {
	ref := strings.TrimSpace(ws.ArtifactRef)
	tag := strings.TrimSpace(ws.ArtifactTag)
	if ref == "" && tag == "" {
		return "app:placeholder"
	}
	if tag == "" || strings.Contains(ref, ":") {
		if ref == "" {
			return "app:placeholder"
		}
		return ref
	}
	return ref + ":" + tag
}

func resourceMap(ks map[string]any) map[string]string {
	out := map[string]string{}
	if ks == nil {
		return out
	}
	raw, ok := ks["resources"].(map[string]any)
	if !ok {
		return out
	}
	for k, v := range raw {
		out[k] = stringFromAny(v)
	}
	return out
}

func strOr(m map[string]string, key, def string) string {
	if v := strings.TrimSpace(m[key]); v != "" {
		return v
	}
	return def
}

// DocumentsFromRequest 合并请求文档；visual 模式由结构化字段渲染。
func DocumentsFromRequest(unit *DeployUnit, mode string, docs []WorkloadManifestDoc, ws *WorkloadSpec, exp *ExposureSpec) []WorkloadManifestDoc {
	if strings.ToLower(strings.TrimSpace(mode)) == WORKLOAD_CONFIG_MODE_YAML && len(docs) > 0 {
		return docs
	}
	tmp := *unit
	if ws != nil {
		tmp.WorkloadSpec = *ws
	}
	if exp != nil {
		tmp.Exposure = *exp
		tmp.Exposure.Normalize()
	}
	if isVmInstanceGroup(&tmp) {
		manifests := defaultVmInstanceGroupManifests(&tmp)
		return []WorkloadManifestDoc{{Kind: "VmInstanceGroup", YAML: manifests["instance_group"]}}
	}
	if isAwsLambda(&tmp) {
		manifests := defaultAwsLambdaManifests(&tmp)
		return []WorkloadManifestDoc{{Kind: "AwsLambda", YAML: manifests["lambda"]}}
	}
	if isAwsCfnStack(&tmp) {
		manifests := defaultAwsCfnStackManifests(&tmp)
		return []WorkloadManifestDoc{{Kind: "AwsCfnStack", YAML: manifests["cfn_stack"]}}
	}
	manifests := defaultK8sManifests(&tmp)
	wk := k8sWorkloadDocKind(&tmp)
	mKey := workloadManifestKey(&tmp)
	out := []WorkloadManifestDoc{
		{Kind: wk, YAML: manifests[mKey]},
	}
	if svc := manifests["service"]; strings.TrimSpace(svc) != "" {
		out = append(out, WorkloadManifestDoc{Kind: "Service", YAML: svc})
	}
	if ing := manifests["ingress"]; strings.TrimSpace(ing) != "" {
		out = append(out, WorkloadManifestDoc{Kind: "Ingress", YAML: ing})
	}
	return out
}

// ApplyWorkloadConfigToUnit 将校验通过的配置写回单元。
func ApplyWorkloadConfigToUnit(unit *DeployUnit, mode string, docs []WorkloadManifestDoc, ws *WorkloadSpec, exp *ExposureSpec) {
	if ws != nil {
		unit.WorkloadSpec = *ws
	}
	if exp != nil {
		unit.Exposure = *exp
		unit.Exposure.Normalize()
	}
	if unit.WorkloadSpec.KindSpec == nil {
		unit.WorkloadSpec.KindSpec = map[string]any{}
	}
	unit.WorkloadSpec.KindSpec["manifest_mode"] = mode
	manifests := map[string]string{}
	for _, d := range docs {
		key := strings.ToLower(strings.TrimSpace(d.Kind))
		switch key {
		case "deployment", "":
			manifests["deployment"] = d.YAML
		case "statefulset":
			manifests["statefulset"] = d.YAML
		case "service":
			manifests["service"] = d.YAML
		case "ingress":
			manifests["ingress"] = d.YAML
		case "vminstancegroup", "vm_instance_group", "instance_group":
			manifests["instance_group"] = d.YAML
		case "awslambda", "aws_lambda", "lambda":
			manifests["lambda"] = d.YAML
		case "awscfnstack", "aws_cfn_stack", "cfnstack", "cfn_stack", "cloudformation":
			manifests["cfn_stack"] = d.YAML
		}
	}
	if len(manifests) == 0 {
		if unit.Platform == PLATFORM_K8S {
			for k, v := range defaultK8sManifests(unit) {
				manifests[k] = v
			}
		} else if isVmInstanceGroup(unit) {
			for k, v := range defaultVmInstanceGroupManifests(unit) {
				manifests[k] = v
			}
		} else if isAwsLambda(unit) {
			for k, v := range defaultAwsLambdaManifests(unit) {
				manifests[k] = v
			}
		} else if isAwsCfnStack(unit) {
			for k, v := range defaultAwsCfnStackManifests(unit) {
				manifests[k] = v
			}
		}
	}
	unit.WorkloadSpec.KindSpec["manifests"] = manifests
	// 部署名/容器名一律以清单为准（清单即真相）：执行器打补丁会改写 Pod 标签，
	// 而清单内 Service 的 selector 用的正是该标签 —— 名字不一致就会出现
	// 「部署成功、Pod Running、但 Service 选不到 Pod」的静默故障。
	syncWorkloadNamesFromManifests(unit, manifests)
	wKey := workloadManifestKey(unit)
	if wl := manifests[wKey]; wl != "" {
		unit.WorkloadSpec.KindSpec["manifest_yaml"] = wl
		switch {
		case isVmInstanceGroup(unit):
			syncFromVmInstanceGroupYAML(unit, wl)
		case isAwsLambda(unit):
			syncFromAwsLambdaJSON(unit, wl)
		case isAwsCfnStack(unit):
			syncFromAwsCfnStackJSON(unit, wl)
		default:
			syncFromWorkloadYAML(unit, wl)
		}
	}
}

func syncFromWorkloadYAML(unit *DeployUnit, yamlContent string) {
	if unit.Kind == KIND_STATEFULSET {
		syncFromStatefulSetYAML(unit, yamlContent)
		return
	}
	syncFromDeploymentYAML(unit, yamlContent)
}

func syncFromStatefulSetYAML(unit *DeployUnit, yamlContent string) {
	sts, err := kube.EnsureStatefulSet(yamlContent)
	if err != nil || sts == nil {
		return
	}
	if sts.Spec.Replicas != nil {
		r := int(*sts.Spec.Replicas)
		unit.WorkloadSpec.Replicas = &r
	}
	if len(sts.Spec.Template.Spec.Containers) > 0 {
		img := strings.TrimSpace(sts.Spec.Template.Spec.Containers[0].Image)
		if img != "" {
			parts := strings.SplitN(img, ":", 2)
			unit.WorkloadSpec.ArtifactRef = parts[0]
			if len(parts) > 1 {
				unit.WorkloadSpec.ArtifactTag = parts[1]
			}
		}
	}
}

// syncWorkloadNamesFromManifests 从单元声明的清单里对齐 deployment_name / container_name。
//
// 只在能从清单里解析出工作负载时才覆盖；解析不出来就保持原值（不改变既有行为）。
// 这样「平台认定的部署名」与「清单里的部署名」天然一致，实例观测也不会找错对象。
func syncWorkloadNamesFromManifests(unit *DeployUnit, manifests map[string]string) {
	if unit == nil || len(manifests) == 0 {
		return
	}
	keys := make([]string, 0, len(manifests))
	for k := range manifests {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	docs := make([]kube.WorkloadManifestDoc, 0, len(keys))
	for _, k := range keys {
		if strings.TrimSpace(manifests[k]) == "" {
			continue
		}
		docs = append(docs, kube.WorkloadManifestDoc{Kind: k, YAML: manifests[k]})
	}
	name, container, err := kube.WorkloadName(docs)
	if err != nil || strings.TrimSpace(name) == "" {
		return
	}
	SetWorkloadName(unit, name)
	SetWorkloadContainerName(unit, container)
}

func syncFromDeploymentYAML(unit *DeployUnit, yamlContent string) {
	dep, err := kube.EnsureDeployment(yamlContent)
	if err != nil || dep == nil {
		return
	}
	if dep.Spec.Replicas != nil {
		r := int(*dep.Spec.Replicas)
		unit.WorkloadSpec.Replicas = &r
	}
	if len(dep.Spec.Template.Spec.Containers) > 0 {
		img := strings.TrimSpace(dep.Spec.Template.Spec.Containers[0].Image)
		if img != "" {
			parts := strings.SplitN(img, ":", 2)
			unit.WorkloadSpec.ArtifactRef = parts[0]
			if len(parts) > 1 {
				unit.WorkloadSpec.ArtifactTag = parts[1]
			}
		}
	}
}

func defaultVmInstanceGroupManifests(unit *DeployUnit) map[string]string {
	return map[string]string{"instance_group": renderVmInstanceGroupYAML(unit)}
}

func renderVmInstanceGroupYAML(unit *DeployUnit) string {
	ws := unit.WorkloadSpec
	ks := ensureKindSpec(ws.KindSpec)
	name := workloadNameForUnit(unit)
	hostGroup := strings.TrimSpace(unit.Target.HostGroupId)
	replicas := 1
	if ws.Replicas != nil {
		replicas = *ws.Replicas
	}
	image := composeImageRef(ws)
	hcType, hcPort := healthcheckForUnit(unit, ks)
	resBlock := renderVmResourcesBlock(ks)
	return fmt.Sprintf(`# 虚拟机 · 对等实例组
apiVersion: mdeploy.devops/v1
kind: VmInstanceGroup
metadata:
  name: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  desired_count: %d
  host_group_id: "%s"
  artifact:
    ref: %s
    tag: %s
  member:
    role: member
    equal: true
%s  healthcheck:
    type: %s
    port: %d
`, name, name, replicas, hostGroup, splitArtifactRef(image), splitArtifactTag(image), resBlock, hcType, hcPort)
}

func splitArtifactRef(image string) string {
	parts := strings.SplitN(strings.TrimSpace(image), ":", 2)
	if parts[0] == "" {
		return "app"
	}
	return parts[0]
}

func splitArtifactTag(image string) string {
	parts := strings.SplitN(strings.TrimSpace(image), ":", 2)
	if len(parts) < 2 {
		return "latest"
	}
	return parts[1]
}

func healthcheckForUnit(unit *DeployUnit, ks map[string]any) (string, int) {
	hcType := "tcp"
	hcPort := 8080
	if ks != nil {
		if raw, ok := ks["healthcheck"].(map[string]any); ok {
			if v := strings.TrimSpace(stringFromAny(raw["type"])); v != "" {
				hcType = v
			}
			if p := intFromAny(raw["port"]); p > 0 {
				hcPort = p
			}
		}
	}
	if unit.Exposure.Enabled && len(unit.Exposure.Ports) > 0 {
		tp := unit.Exposure.Ports[0].TargetPort
		if tp == 0 {
			tp = unit.Exposure.Ports[0].Port
		}
		if tp > 0 {
			hcPort = tp
		}
	}
	return hcType, hcPort
}

func renderVmResourcesBlock(ks map[string]any) string {
	res := resourceMap(ks)
	cpuReq := strOr(res, "cpu_request", "")
	memReq := strOr(res, "memory_request", "")
	if cpuReq == "" && memReq == "" {
		return ""
	}
	return fmt.Sprintf(`  resources:
    cpu_request: %s
    memory_request: %s
`, cpuReq, memReq)
}

func intFromAny(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	default:
		return 0
	}
}

func syncFromVmInstanceGroupYAML(unit *DeployUnit, yamlContent string) {
	doc, err := vmmanifest.EnsureVmInstanceGroup(yamlContent)
	if err != nil || doc == nil {
		return
	}
	r := doc.Spec.DesiredCount
	unit.WorkloadSpec.Replicas = &r
	ref := strings.TrimSpace(doc.Spec.Artifact.Ref)
	tag := strings.TrimSpace(doc.Spec.Artifact.Tag)
	if ref != "" {
		unit.WorkloadSpec.ArtifactRef = ref
		unit.WorkloadSpec.ArtifactTag = tag
	}
	if unit.WorkloadSpec.KindSpec == nil {
		unit.WorkloadSpec.KindSpec = map[string]any{}
	}
	unit.WorkloadSpec.KindSpec["healthcheck"] = map[string]any{
		"type": doc.Spec.Healthcheck.Type,
		"port": doc.Spec.Healthcheck.Port,
	}
}

func defaultAwsLambdaManifests(unit *DeployUnit) map[string]string {
	return map[string]string{"lambda": renderAwsLambdaJSON(unit)}
}

func defaultAwsCfnStackManifests(unit *DeployUnit) map[string]string {
	return map[string]string{"cfn_stack": renderAwsCfnStackJSON(unit)}
}

func lambdaSpecMap(ks map[string]any) map[string]string {
	out := map[string]string{}
	if ks == nil {
		return out
	}
	raw, ok := ks["lambda"].(map[string]any)
	if !ok {
		for _, k := range []string{"function_name", "runtime", "handler", "memory_size", "timeout"} {
			if v, ok := ks[k]; ok {
				out[k] = stringFromAny(v)
			}
		}
		return out
	}
	for k, v := range raw {
		out[k] = stringFromAny(v)
	}
	return out
}

func cfnSpecMap(ks map[string]any) map[string]string {
	out := map[string]string{}
	if ks == nil {
		return out
	}
	raw, ok := ks["cfn_stack"].(map[string]any)
	if !ok {
		for _, k := range []string{"stack_name", "template_url"} {
			if v, ok := ks[k]; ok {
				out[k] = stringFromAny(v)
			}
		}
		return out
	}
	for k, v := range raw {
		out[k] = stringFromAny(v)
	}
	return out
}

func renderAwsLambdaJSON(unit *DeployUnit) string {
	ws := unit.WorkloadSpec
	ks := ensureKindSpec(ws.KindSpec)
	ls := lambdaSpecMap(ks)
	name := workloadNameForUnit(unit)
	image := composeImageRef(ws)
	memory := intFromKindSpec(ls, "memory_size", 128)
	timeout := intFromKindSpec(ls, "timeout", 30)
	doc := map[string]any{
		"apiVersion": "mdeploy.devops/v1",
		"kind":       "AwsLambda",
		"metadata": map[string]any{
			"name": name,
			"labels": map[string]string{
				"app.kubernetes.io/name": name,
			},
		},
		"spec": map[string]any{
			"function_name": strOr(ls, "function_name", name),
			"runtime":       strOr(ls, "runtime", "provided.al2023"),
			"handler":       strOr(ls, "handler", "bootstrap"),
			"memory_size":   memory,
			"timeout":       timeout,
			"region":        strings.TrimSpace(unit.Target.Region),
			"account_ref":   strings.TrimSpace(unit.Target.AccountRef),
			"artifact": map[string]string{
				"ref": splitArtifactRef(image),
				"tag": splitArtifactTag(image),
			},
		},
	}
	return mustJSON(doc)
}

func renderAwsCfnStackJSON(unit *DeployUnit) string {
	ws := unit.WorkloadSpec
	ks := ensureKindSpec(ws.KindSpec)
	cs := cfnSpecMap(ks)
	name := workloadNameForUnit(unit)
	stackName := strOr(cs, "stack_name", name)
	if sn := strings.TrimSpace(unit.Target.StackName); sn != "" {
		stackName = sn
	}
	params := map[string]string{}
	if raw, ok := ks["parameters"].(map[string]any); ok {
		for k, v := range raw {
			params[k] = stringFromAny(v)
		}
	}
	doc := map[string]any{
		"apiVersion": "mdeploy.devops/v1",
		"kind":       "AwsCfnStack",
		"metadata": map[string]any{
			"name": name,
			"labels": map[string]string{
				"app.kubernetes.io/name": name,
			},
		},
		"spec": map[string]any{
			"stack_name":   stackName,
			"region":       strings.TrimSpace(unit.Target.Region),
			"account_ref":  strings.TrimSpace(unit.Target.AccountRef),
			"template_url": strOr(cs, "template_url", ""),
			"parameters":   params,
		},
	}
	return mustJSON(doc)
}

func intFromKindSpec(m map[string]string, key string, def int) int {
	if v := strings.TrimSpace(m[key]); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func mustJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

func syncFromAwsLambdaJSON(unit *DeployUnit, content string) {
	doc, err := awsmanifest.EnsureAwsLambda(content)
	if err != nil || doc == nil {
		return
	}
	ref := strings.TrimSpace(doc.Spec.Artifact.Ref)
	tag := strings.TrimSpace(doc.Spec.Artifact.Tag)
	if ref != "" {
		unit.WorkloadSpec.ArtifactRef = ref
		unit.WorkloadSpec.ArtifactTag = tag
	}
	if unit.WorkloadSpec.KindSpec == nil {
		unit.WorkloadSpec.KindSpec = map[string]any{}
	}
	unit.WorkloadSpec.KindSpec["lambda"] = map[string]any{
		"function_name": doc.Spec.FunctionName,
		"runtime":       doc.Spec.Runtime,
		"handler":       doc.Spec.Handler,
		"memory_size":   doc.Spec.MemorySize,
		"timeout":       doc.Spec.Timeout,
	}
}

func syncFromAwsCfnStackJSON(unit *DeployUnit, content string) {
	doc, err := awsmanifest.EnsureAwsCfnStack(content)
	if err != nil || doc == nil {
		return
	}
	if unit.WorkloadSpec.KindSpec == nil {
		unit.WorkloadSpec.KindSpec = map[string]any{}
	}
	unit.WorkloadSpec.KindSpec["cfn_stack"] = map[string]any{
		"stack_name":   doc.Spec.StackName,
		"template_url": doc.Spec.TemplateURL,
	}
	if len(doc.Spec.Parameters) > 0 {
		params := map[string]any{}
		for k, v := range doc.Spec.Parameters {
			params[k] = v
		}
		unit.WorkloadSpec.KindSpec["parameters"] = params
	}
	unit.Target.StackName = doc.Spec.StackName
}

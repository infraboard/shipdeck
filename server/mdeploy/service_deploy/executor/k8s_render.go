package executor

import (
	"context"
	"fmt"

	"github.com/infraboard/shipdeck/server/flow/application"
	deploytemplate "github.com/infraboard/shipdeck/server/mdeploy/deploy_template"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

// renderK8sDeploymentManifest resolves the deploy template and renders a Deployment YAML.
func renderK8sDeploymentManifest(ctx context.Context, ec *ExecContext, image string) (string, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return "", fmt.Errorf("context required")
	}
	unit := ec.Unit
	deploy := ec.Deploy

	language, techStack := "", ""
	if svc, err := application.GetService().DescribeService(ctx, application.NewDescribeServiceRequest(unit.AppId, unit.ServiceId)); err == nil && svc != nil {
		language = svc.Language
		techStack = svc.TechStack
	}

	resolved, err := deploytemplate.GetService().Resolve(ctx, &deploytemplate.ResolveRequest{
		EnvironmentId: unit.EnvironmentId,
		Platform:      deploytemplate.PLATFORM(unit.Platform),
		Kind:          deploytemplate.UNIT_KIND(unit.Kind),
		Language:      language,
		TechStack:     techStack,
	})
	if err != nil {
		return "", fmt.Errorf("resolve deploy template: %w", err)
	}
	if resolved == nil || resolved.Template == nil {
		return "", fmt.Errorf("no deploy template available for %s/%s", unit.Platform, unit.Kind)
	}

	replicas := 1
	if unit.WorkloadSpec.Replicas != nil {
		replicas = *unit.WorkloadSpec.Replicas
	}
	workload := map[string]any{
		"ArtifactRef":    deploy.ArtifactRef,
		"ArtifactTag":    deploy.ArtifactTag,
		"ArtifactDigest": deploy.SnapshotDigest(),
		"Replicas":       replicas,
	}
	if image != "" {
		workload["Image"] = image
	}

	target := map[string]any{
		"K8sNamespace": k8sNamespace(unit),
	}
	exposure := exposureRenderMap(unit)

	falseVal := false
	renderReq := &deploytemplate.RenderRequest{
		TemplateId:    resolved.Template.Id,
		EnvironmentId: unit.EnvironmentId,
		Content:       resolved.Template.Content,
		ContentFormat: resolved.Template.ContentFormat,
		AppId:         unit.AppId,
		ServiceId:     unit.ServiceId,
		UnitName:      k8sDeploymentName(unit),
		Platform:      deploytemplate.PLATFORM(unit.Platform),
		Kind:          deploytemplate.UNIT_KIND(unit.Kind),
		Target:        target,
		Workload:      workload,
		Exposure:      exposure,
		Redact:        &falseVal,
	}

	result, err := deploytemplate.GetService().Render(ctx, renderReq)
	if err != nil {
		return "", fmt.Errorf("render deploy template: %w", err)
	}
	if result == nil || result.Content == "" {
		return "", fmt.Errorf("rendered deployment manifest is empty")
	}
	return result.Content, nil
}

func exposureRenderMap(unit *deployunit.DeployUnit) map[string]any {
	out := map[string]any{}
	if unit == nil || !unit.Exposure.Enabled || len(unit.Exposure.Ports) == 0 {
		return out
	}
	port := unit.Exposure.Ports[0]
	targetPort := port.TargetPort
	if targetPort == 0 {
		targetPort = port.Port
	}
	out["TargetPort"] = targetPort
	if port.Port > 0 {
		out["Port"] = port.Port
	}
	if unit.Exposure.Type != "" {
		out["Type"] = string(unit.Exposure.Type)
	}
	return out
}

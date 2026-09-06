package kube

import (
	"context"
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/yaml"
)

// CreateDeploymentFromManifestOptions patches a rendered Deployment manifest before create.
type CreateDeploymentFromManifestOptions struct {
	Namespace      string
	Name           string
	Image          string
	ContainerName  string
	Replicas       *int32
	StrategyType   appsv1.DeploymentStrategyType
	MaxUnavailable *string
	MaxSurge       *string
	ExtraEnv       map[string]string
}

// CreateDeploymentFromManifest parses YAML and creates the Deployment in the cluster.
func (c *Client) CreateDeploymentFromManifest(ctx context.Context, manifestYAML string, opts CreateDeploymentFromManifestOptions) error {
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	dep, err := parseDeploymentManifest(manifestYAML)
	if err != nil {
		return err
	}
	applyCreateDeploymentPatches(dep, opts)

	ns := strings.TrimSpace(opts.Namespace)
	if ns == "" {
		ns = strings.TrimSpace(dep.Namespace)
	}
	if ns == "" {
		ns = "default"
	}
	dep.Namespace = ns

	_, err = c.client.AppsV1().Deployments(ns).Create(ctx, dep, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("create deployment %s/%s: %w", ns, dep.Name, err)
	}
	return nil
}

func parseDeploymentManifest(content string) (*appsv1.Deployment, error) {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return nil, fmt.Errorf("deployment manifest is empty")
	}
	dep := &appsv1.Deployment{}
	if err := yaml.Unmarshal([]byte(raw), dep); err != nil {
		return nil, fmt.Errorf("parse deployment manifest: %w", err)
	}
	if dep.APIVersion == "" {
		dep.APIVersion = "apps/v1"
	}
	if dep.Kind == "" {
		dep.Kind = "Deployment"
	}
	if strings.TrimSpace(dep.Name) == "" {
		return nil, fmt.Errorf("deployment metadata.name is required in manifest")
	}
	return dep, nil
}

func applyCreateDeploymentPatches(dep *appsv1.Deployment, opts CreateDeploymentFromManifestOptions) {
	if dep == nil {
		return
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = strings.TrimSpace(dep.Name)
	}
	if name != "" {
		dep.Name = name
		if dep.Labels == nil {
			dep.Labels = map[string]string{}
		}
		dep.Labels["app.kubernetes.io/name"] = name
		if dep.Spec.Selector == nil {
			dep.Spec.Selector = &metav1.LabelSelector{}
		}
		if dep.Spec.Selector.MatchLabels == nil {
			dep.Spec.Selector.MatchLabels = map[string]string{}
		}
		dep.Spec.Selector.MatchLabels["app.kubernetes.io/name"] = name
		if dep.Spec.Template.Labels == nil {
			dep.Spec.Template.Labels = map[string]string{}
		}
		dep.Spec.Template.Labels["app.kubernetes.io/name"] = name
	}

	image := strings.TrimSpace(opts.Image)
	containerIdx := 0
	if len(dep.Spec.Template.Spec.Containers) > 0 {
		if cn := strings.TrimSpace(opts.ContainerName); cn != "" {
			for i := range dep.Spec.Template.Spec.Containers {
				if dep.Spec.Template.Spec.Containers[i].Name == cn {
					containerIdx = i
					break
				}
			}
		}
		if image != "" {
			dep.Spec.Template.Spec.Containers[containerIdx].Image = image
		}
		mergeContainerEnv(&dep.Spec.Template.Spec.Containers[containerIdx], opts.ExtraEnv)
	}

	if opts.Replicas != nil {
		dep.Spec.Replicas = opts.Replicas
	}

	strategyType := opts.StrategyType
	if strategyType == "" {
		strategyType = appsv1.RollingUpdateDeploymentStrategyType
	}
	dep.Spec.Strategy.Type = strategyType
	if strategyType == appsv1.RollingUpdateDeploymentStrategyType {
		if dep.Spec.Strategy.RollingUpdate == nil {
			dep.Spec.Strategy.RollingUpdate = &appsv1.RollingUpdateDeployment{}
		}
		if opts.MaxUnavailable != nil && strings.TrimSpace(*opts.MaxUnavailable) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxUnavailable))
			dep.Spec.Strategy.RollingUpdate.MaxUnavailable = &v
		}
		if opts.MaxSurge != nil && strings.TrimSpace(*opts.MaxSurge) != "" {
			v := intstr.Parse(strings.TrimSpace(*opts.MaxSurge))
			dep.Spec.Strategy.RollingUpdate.MaxSurge = &v
		}
	}
}

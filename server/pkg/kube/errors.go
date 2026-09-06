package kube

import (
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// IsDeploymentNotFound reports whether err is a Kubernetes "deployment not found" error.
func IsDeploymentNotFound(err error) bool {
	return apierrors.IsNotFound(err)
}

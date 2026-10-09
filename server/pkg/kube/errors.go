package kube

import (
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// IsNotFound reports whether err is a Kubernetes "not found" error.
//
// 泛化自原 `IsDeploymentNotFound`：Service / Pod / Deployment 的判断是同一件事，
// 收口在这里**一处** ✓（不要每读一种资源就再写一个 `IsXxxNotFound` ✗）。
func IsNotFound(err error) bool {
	return apierrors.IsNotFound(err)
}

// IsDeploymentNotFound reports whether err is a Kubernetes "deployment not found" error.
func IsDeploymentNotFound(err error) bool {
	return IsNotFound(err)
}

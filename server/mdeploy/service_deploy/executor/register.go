package executor

func init() {
	Register(K8sDeploymentExecutor{})
}

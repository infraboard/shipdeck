package servicedeploy

const (
	// AnnotationExecutionMode 部署执行面：native（平台 SDK 直驱）| pipeline（流水线编排）
	AnnotationExecutionMode = "mdeploy.io/execution_mode"

	ExecutionModeNative   = "native"
	ExecutionModePipeline = "pipeline"

	SpecKeyExecutionMode     = "execution_mode"
	SpecKeyExecutionExecutor = "execution_executor"
	SpecKeyScaleOnly         = "scale_only"
)

// IsNativeExecution 是否由平台原生执行器驱动（非 Pipeline）。
func (s *ServiceDeploy) IsNativeExecution() bool {
	if s == nil || s.SpecSnapshot == nil {
		return false
	}
	v, _ := s.SpecSnapshot[SpecKeyExecutionMode].(string)
	return v == ExecutionModeNative
}

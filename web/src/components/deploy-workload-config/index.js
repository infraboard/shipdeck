import { defineAsyncComponent } from 'vue'
import { workloadConfigRegistryKey } from '@/utils/deployWorkloadConfig'

const K8sDeploymentConfigView = defineAsyncComponent(
  () => import('./k8s/K8sDeploymentConfigView.vue'),
)
const VmInstanceGroupConfigView = defineAsyncComponent(
  () => import('./vm/VmInstanceGroupConfigView.vue'),
)
const LambdaConfigView = defineAsyncComponent(
  () => import('./aws/LambdaConfigView.vue'),
)
const CfnStackConfigView = defineAsyncComponent(
  () => import('./aws/CfnStackConfigView.vue'),
)
const K8sDeploymentConfigEdit = defineAsyncComponent(
  () => import('./k8s/K8sDeploymentConfigEdit.vue'),
)
const VmInstanceGroupConfigEdit = defineAsyncComponent(
  () => import('./vm/VmInstanceGroupConfigEdit.vue'),
)
const LambdaConfigEdit = defineAsyncComponent(
  () => import('./aws/LambdaConfigEdit.vue'),
)
const CfnStackConfigEdit = defineAsyncComponent(
  () => import('./aws/CfnStackConfigEdit.vue'),
)

const REGISTRY = {
  'k8s:deployment': {
    View: K8sDeploymentConfigView,
    Edit: K8sDeploymentConfigEdit,
    label: 'Kubernetes 无状态服务',
  },
  'k8s:statefulset': {
    View: K8sDeploymentConfigView,
    Edit: K8sDeploymentConfigEdit,
    label: 'Kubernetes 有状态服务',
  },
  'vm:instance_group': {
    View: VmInstanceGroupConfigView,
    Edit: VmInstanceGroupConfigEdit,
    label: '虚拟机实例组',
  },
  'aws:lambda': {
    View: LambdaConfigView,
    Edit: LambdaConfigEdit,
    label: 'AWS Lambda',
  },
  'aws:cfn_stack': {
    View: CfnStackConfigView,
    Edit: CfnStackConfigEdit,
    label: 'AWS CloudFormation',
  },
}

export function resolveWorkloadConfigPanel(platform, kind) {
  const key = workloadConfigRegistryKey(platform, kind)
  return REGISTRY[key] || null
}

export function resolveWorkloadConfigEdit(platform, kind) {
  const panel = resolveWorkloadConfigPanel(platform, kind)
  return panel?.Edit || null
}

export function isWorkloadConfigSupported(platform, kind) {
  return Boolean(resolveWorkloadConfigPanel(platform, kind))
}

export { REGISTRY }

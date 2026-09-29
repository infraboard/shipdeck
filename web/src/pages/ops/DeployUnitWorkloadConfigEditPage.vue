<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">编辑部署配置</h1>
            <a-tag v-if="unit" size="medium">{{ unit.name }}</a-tag>
            <a-tag v-if="unit" size="small" color="arcoblue">{{ unit.platform }}/{{ unit.kind }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            修改期望运行规格；保存后不会自动进容器。换版本请走发版；测试环境允许直发时也可用快速部署。
          </p>
        </div>
      </section>

      <div class="detail-body">
        <div class="detail-tabs-card page-panel dwc-edit-page">
          <WorkloadTargetSummaryCard v-if="unit" :unit="unit" />

          <K8sDeploymentConfigEdit
            v-if="unit && isK8sPlatform"
            :mode="mode"
            v-model:visual-model="visualModel"
            v-model:yaml-workload="yamlWorkload"
            v-model:yaml-service="yamlService"
            v-model:yaml-ingress="yamlIngress"
            :workload-kind="workloadKind"
            :show-ingress="showIngressTab"
            :target-hint="targetHint"
            :validating="validating"
            :saving="saving"
            :validation-token="validationToken"
            :validated-at="validatedAt"
            :dirty="dirty"
            :validate-result="validateResult"
            :show-spec-fill="!!unit.environment_id"
            :spec-filling="specFilling"
            @mode-change="handleModeChange"
            @fill-from-spec="handleFillFromSpec"
            @validate="handleValidate"
            @save="handleSave"
          />

          <VmInstanceGroupConfigEdit
            v-else-if="unit && isVmInstanceGroup"
            :mode="mode"
            v-model:visual-model="visualModel"
            v-model:yaml-instance-group="yamlInstanceGroup"
            :target-hint="targetHint"
            :validating="validating"
            :saving="saving"
            :validation-token="validationToken"
            :validated-at="validatedAt"
            :dirty="dirty"
            :validate-result="validateResult"
            :show-spec-fill="!!unit.environment_id"
            :spec-filling="specFilling"
            @mode-change="handleModeChange"
            @fill-from-spec="handleFillFromSpec"
            @validate="handleValidate"
            @save="handleSave"
          />

          <LambdaConfigEdit
            v-else-if="unit && isAwsLambda"
            :mode="mode"
            v-model:visual-model="visualModel"
            v-model:manifest-json="manifestJson"
            :target-hint="targetHint"
            :validating="validating"
            :saving="saving"
            :validation-token="validationToken"
            :validated-at="validatedAt"
            :dirty="dirty"
            :validate-result="validateResult"
            :show-spec-fill="!!unit.environment_id"
            :spec-filling="specFilling"
            @mode-change="handleModeChange"
            @fill-from-spec="handleFillFromSpec"
            @validate="handleValidate"
            @save="handleSave"
          />

          <CfnStackConfigEdit
            v-else-if="unit && isAwsCfnStack"
            :mode="mode"
            v-model:visual-model="visualModel"
            v-model:manifest-json="manifestJson"
            :target-hint="targetHint"
            :validating="validating"
            :saving="saving"
            :validation-token="validationToken"
            :validated-at="validatedAt"
            :dirty="dirty"
            :validate-result="validateResult"
            @mode-change="handleModeChange"
            @validate="handleValidate"
            @save="handleSave"
          />

          <a-empty v-else-if="unit" description="当前平台暂不支持可视化编辑" />
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import K8sDeploymentConfigEdit from '@/components/deploy-workload-config/k8s/K8sDeploymentConfigEdit.vue'
import VmInstanceGroupConfigEdit from '@/components/deploy-workload-config/vm/VmInstanceGroupConfigEdit.vue'
import LambdaConfigEdit from '@/components/deploy-workload-config/aws/LambdaConfigEdit.vue'
import CfnStackConfigEdit from '@/components/deploy-workload-config/aws/CfnStackConfigEdit.vue'
import WorkloadTargetSummaryCard from '@/components/deploy-workload-config/shared/WorkloadTargetSummaryCard.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  applyDeploySpecResources as applyK8sDeploySpecResources,
  applyYamlToVisual as applyK8sYamlToVisual,
  buildExposurePayload as buildK8sExposurePayload,
  buildWorkloadSpecPayload as buildK8sWorkloadSpecPayload,
  buildYamlDocumentsPayload as buildK8sYamlDocumentsPayload,
  lintK8sManifestDocuments,
  resolveWorkloadYamlFromManifests,
  syncVisualToYamlRefs as syncK8sVisualToYamlRefs,
} from '@/utils/k8sWorkloadConfigSync'
import {
  applyDeploySpecResources as applyVmDeploySpecResources,
  applyYamlToVisual as applyVmYamlToVisual,
  buildExposurePayload as buildVmExposurePayload,
  buildWorkloadSpecPayload as buildVmWorkloadSpecPayload,
  buildYamlDocumentsPayload as buildVmYamlDocumentsPayload,
  lintVmInstanceGroupDocument,
  syncVisualToYamlRef as syncVmVisualToYamlRef,
} from '@/utils/vmInstanceGroupConfigSync'
import {
  applyDeploySpecResources as applyLambdaDeploySpecResources,
  applyJsonToVisual as applyLambdaJsonToVisual,
  buildWorkloadSpecPayload as buildLambdaWorkloadSpecPayload,
  buildYamlDocumentsPayload as buildLambdaYamlDocumentsPayload,
  lintLambdaDocument,
  syncVisualToJsonRef as syncLambdaVisualToJsonRef,
} from '@/utils/awsLambdaConfigSync'
import {
  applyJsonToVisual as applyCfnJsonToVisual,
  buildWorkloadSpecPayload as buildCfnWorkloadSpecPayload,
  buildYamlDocumentsPayload as buildCfnYamlDocumentsPayload,
  lintCfnStackDocument,
  syncVisualToJsonRef as syncCfnVisualToJsonRef,
} from '@/utils/awsCfnStackConfigSync'

const route = useRoute()
const router = useRouter()
const unitId = computed(() => route.params.id)

const { goBack } = useFootprintBack({
  name: 'DeployUnitDetail',
  params: { id: route.params.id },
  query: { tab: 'workload' },
})

const loading = ref(true)
const specFilling = ref(false)
const unit = ref(null)
const mode = ref('visual')
const yamlWorkload = ref('')
const yamlService = ref('')
const yamlIngress = ref('')
const yamlInstanceGroup = ref('')
const manifestJson = ref('')
const validating = ref(false)
const saving = ref(false)
const validationToken = ref('')
const validatedAt = ref('')
const dirty = ref(false)
const validateResult = reactive({
  errors: [],
  warnings: [],
  dry_run_level: '',
  cluster_reachable: false,
})

const visualModel = reactive({
  replicas: 1,
  artifact_ref: '',
  artifact_tag: '',
  resources: {
    cpu_request: '',
    cpu_limit: '',
    memory_request: '',
    memory_limit: '',
  },
  probes: {
    readiness: { enabled: false, path: '', port: 8080 },
    liveness: { enabled: false, path: '', port: 8080 },
  },
  healthcheck: {
    type: 'tcp',
    port: 8080,
    path: '',
  },
  exposure: {
    enabled: false,
    type: 'cluster_ip',
    port: 80,
    target_port: 8080,
    hosts: '',
    path_prefix: '',
    external_url: '',
  },
  function_name: '',
  runtime: 'provided.al2023',
  handler: 'bootstrap',
  memory_size: 128,
  timeout: 30,
  stack_name: '',
  template_url: '',
  parameters_json: '{}',
})

const workloadKind = computed(() => unit.value?.kind || 'deployment')
const isK8sPlatform = computed(() => {
  const u = unit.value
  return u?.platform === 'k8s' && ['deployment', 'statefulset'].includes(u?.kind)
})
const isVmInstanceGroup = computed(
  () => unit.value?.platform === 'vm' && unit.value?.kind === 'instance_group',
)
const isAwsLambda = computed(
  () => unit.value?.platform === 'aws' && unit.value?.kind === 'lambda',
)
const isAwsCfnStack = computed(
  () => unit.value?.platform === 'aws' && unit.value?.kind === 'cfn_stack',
)
const showIngressTab = computed(
  () => isK8sPlatform.value && (mode.value === 'yaml' || visualModel.exposure.type === 'ingress'),
)

const targetHint = computed(() => {
  if (!unit.value) return ''
  const t = unit.value.target || {}
  const parts = []
  if (t.k8s_namespace) parts.push(`Namespace: ${t.k8s_namespace}`)
  if (t.host_group_id) parts.push(`主机组: ${t.host_group_id}`)
  if (t.facility_ref || t.cluster_ref) parts.push(`集群: ${t.facility_ref || t.cluster_ref}`)
  if (t.cpu_arch) parts.push(`架构: ${t.cpu_arch}`)
  if (t.region) parts.push(`Region: ${t.region}`)
  if (t.account_ref) parts.push(`账号: ${t.account_ref}`)
  return parts.join(' · ')
})

let suppressDirty = false

const markDirty = () => {
  if (suppressDirty) return
  dirty.value = true
  validationToken.value = ''
  validatedAt.value = ''
  validateResult.errors = []
  validateResult.warnings = []
}

watch([yamlWorkload, yamlService, yamlIngress, yamlInstanceGroup, manifestJson], () => {
  if (mode.value === 'yaml') markDirty()
})
watch(visualModel, () => {
  if (mode.value === 'visual') markDirty()
}, { deep: true })

const initK8sFromConfig = (cfg, u) => {
  const ws = cfg?.workload_spec || u?.workload_spec || {}
  const exp = cfg?.exposure || u?.exposure || {}
  const ks = ws.kind_spec || {}
  const res = ks.resources || {}
  const probes = ks.probes || {}

  visualModel.replicas = ws.replicas ?? 1
  visualModel.artifact_ref = ws.artifact_ref || ''
  visualModel.artifact_tag = ws.artifact_tag || ''
  visualModel.resources.cpu_request = res.cpu_request || '100m'
  visualModel.resources.cpu_limit = res.cpu_limit || '1'
  visualModel.resources.memory_request = res.memory_request || '128Mi'
  visualModel.resources.memory_limit = res.memory_limit || '512Mi'
  visualModel.probes.readiness = {
    enabled: !!probes.readiness?.enabled,
    path: probes.readiness?.path || '',
    port: probes.readiness?.port || 8080,
  }
  visualModel.probes.liveness = {
    enabled: !!probes.liveness?.enabled,
    path: probes.liveness?.path || '',
    port: probes.liveness?.port || 8080,
  }
  visualModel.exposure.enabled = !!exp.enabled
  visualModel.exposure.type = exp.type || 'cluster_ip'
  visualModel.exposure.port = exp.ports?.[0]?.port || 80
  visualModel.exposure.target_port = exp.ports?.[0]?.target_port || 8080
  visualModel.exposure.hosts = (exp.hosts || []).join(', ')
  visualModel.exposure.path_prefix = exp.path_prefix || ''
  visualModel.exposure.external_url = exp.external_url || ''

  const manifests = cfg?.manifests || ks.manifests || {}
  yamlWorkload.value = resolveWorkloadYamlFromManifests(manifests, u?.kind) || ws.manifest_yaml || ''
  yamlService.value = manifests.service || ''
  yamlIngress.value = manifests.ingress || ''

  if (!yamlWorkload.value.trim()) {
    syncK8sVisualToYamlRefs(u, visualModel, yamlWorkload, yamlService, yamlIngress, workloadKind.value)
  }
}

const initVmFromConfig = (cfg, u) => {
  const ws = cfg?.workload_spec || u?.workload_spec || {}
  const exp = cfg?.exposure || u?.exposure || {}
  const ks = ws.kind_spec || {}
  const res = ks.resources || {}
  const hc = ks.healthcheck || {}

  visualModel.replicas = ws.replicas ?? 1
  visualModel.artifact_ref = ws.artifact_ref || ''
  visualModel.artifact_tag = ws.artifact_tag || ''
  visualModel.resources.cpu_request = res.cpu_request || ''
  visualModel.resources.cpu_limit = ''
  visualModel.resources.memory_request = res.memory_request || ''
  visualModel.resources.memory_limit = ''
  visualModel.healthcheck.type = hc.type || 'tcp'
  visualModel.healthcheck.port = hc.port || exp.ports?.[0]?.target_port || 8080
  visualModel.healthcheck.path = hc.path || ''
  visualModel.exposure.enabled = !!exp.enabled
  visualModel.exposure.type = exp.type || 'host_port'
  visualModel.exposure.port = exp.ports?.[0]?.port || 80
  visualModel.exposure.target_port = exp.ports?.[0]?.target_port || 8080
  visualModel.exposure.external_url = exp.external_url || ''

  const manifests = cfg?.manifests || ks.manifests || {}
  yamlInstanceGroup.value = manifests.instance_group || ws.manifest_yaml || ''

  if (!yamlInstanceGroup.value.trim()) {
    syncVmVisualToYamlRef(u, visualModel, yamlInstanceGroup)
  }
}

const initLambdaFromConfig = (cfg, u) => {
  const ws = cfg?.workload_spec || u?.workload_spec || {}
  const ks = ws.kind_spec || {}
  const ls = ks.lambda || {}

  visualModel.artifact_ref = ws.artifact_ref || ''
  visualModel.artifact_tag = ws.artifact_tag || ''
  visualModel.function_name = ls.function_name || u?.name || ''
  visualModel.runtime = ls.runtime || 'provided.al2023'
  visualModel.handler = ls.handler || 'bootstrap'
  visualModel.memory_size = ls.memory_size ?? 128
  visualModel.timeout = ls.timeout ?? 30

  const manifests = cfg?.manifests || ks.manifests || {}
  manifestJson.value = manifests.lambda || ws.manifest_yaml || ''

  if (!manifestJson.value.trim()) {
    syncLambdaVisualToJsonRef(u, visualModel, manifestJson)
  }
}

const initCfnFromConfig = (cfg, u) => {
  const ks = cfg?.workload_spec?.kind_spec || u?.workload_spec?.kind_spec || {}
  const cs = ks.cfn_stack || {}

  visualModel.stack_name = cs.stack_name || u?.target?.stack_name || u?.name || ''
  visualModel.template_url = cs.template_url || ''
  visualModel.parameters_json = JSON.stringify(ks.parameters || {}, null, 2)

  const manifests = cfg?.manifests || ks.manifests || {}
  manifestJson.value = manifests.cfn_stack || cfg?.workload_spec?.manifest_yaml || ''

  if (!manifestJson.value.trim()) {
    syncCfnVisualToJsonRef(u, visualModel, manifestJson)
  }
}

const initFromConfig = (cfg, u) => {
  suppressDirty = true
  mode.value = cfg?.manifest_mode || cfg?.workload_spec?.kind_spec?.manifest_mode || 'visual'
  if (u?.platform === 'vm' && u?.kind === 'instance_group') {
    initVmFromConfig(cfg, u)
  } else if (u?.platform === 'aws' && u?.kind === 'lambda') {
    initLambdaFromConfig(cfg, u)
  } else if (u?.platform === 'aws' && u?.kind === 'cfn_stack') {
    initCfnFromConfig(cfg, u)
  } else {
    initK8sFromConfig(cfg, u)
  }
  dirty.value = false
  validationToken.value = ''
  validatedAt.value = ''
  suppressDirty = false
}

const buildPayload = () => {
  if (isAwsLambda.value) {
    if (mode.value === 'yaml') {
      return { mode: 'yaml', documents: buildLambdaYamlDocumentsPayload(manifestJson.value) }
    }
    return { mode: 'visual', workload_spec: buildLambdaWorkloadSpecPayload(visualModel) }
  }
  if (isAwsCfnStack.value) {
    if (mode.value === 'yaml') {
      return { mode: 'yaml', documents: buildCfnYamlDocumentsPayload(manifestJson.value) }
    }
    return { mode: 'visual', workload_spec: buildCfnWorkloadSpecPayload(visualModel) }
  }
  if (isVmInstanceGroup.value) {
    if (mode.value === 'yaml') {
      return {
        mode: 'yaml',
        documents: buildVmYamlDocumentsPayload(yamlInstanceGroup.value),
      }
    }
    return {
      mode: 'visual',
      workload_spec: buildVmWorkloadSpecPayload(visualModel),
      exposure: buildVmExposurePayload(visualModel),
    }
  }

  if (mode.value === 'yaml') {
    return {
      mode: 'yaml',
      documents: buildK8sYamlDocumentsPayload({
        workloadKind: workloadKind.value,
        yamlWorkload: yamlWorkload.value,
        yamlService: yamlService.value,
        yamlIngress: yamlIngress.value,
        exposureType: visualModel.exposure.type,
      }),
    }
  }
  return {
    mode: 'visual',
    workload_spec: buildK8sWorkloadSpecPayload(visualModel),
    exposure: buildK8sExposurePayload(visualModel),
  }
}

const handleModeChange = async (nextMode) => {
  if (nextMode === mode.value) return

  const proceed = async () => {
    suppressDirty = true
    try {
      if (nextMode === 'yaml') {
        if (isAwsLambda.value) {
          syncLambdaVisualToJsonRef(unit.value, visualModel, manifestJson)
        } else if (isAwsCfnStack.value) {
          syncCfnVisualToJsonRef(unit.value, visualModel, manifestJson)
        } else if (isVmInstanceGroup.value) {
          syncVmVisualToYamlRef(unit.value, visualModel, yamlInstanceGroup)
        } else {
          syncK8sVisualToYamlRefs(
            unit.value,
            visualModel,
            yamlWorkload,
            yamlService,
            yamlIngress,
            workloadKind.value,
          )
        }
        mode.value = 'yaml'
      } else {
        try {
          if (isAwsLambda.value) {
            applyLambdaJsonToVisual(visualModel, unit.value, manifestJson.value)
          } else if (isAwsCfnStack.value) {
            applyCfnJsonToVisual(visualModel, unit.value, manifestJson.value)
          } else if (isVmInstanceGroup.value) {
            applyVmYamlToVisual(visualModel, unit.value, yamlInstanceGroup.value)
          } else {
            applyK8sYamlToVisual(
              visualModel,
              unit.value,
              yamlWorkload.value,
              yamlService.value,
              yamlIngress.value,
              workloadKind.value,
            )
          }
          mode.value = 'visual'
        } catch (e) {
          Message.error(e?.message || '声明解析失败，请先修正后再切换可视化')
          return
        }
      }
      markDirty()
    } finally {
      suppressDirty = false
    }
  }

  if (dirty.value) {
    Modal.confirm({
      title: '切换编辑模式',
      content: '当前修改尚未保存，切换模式将按目标模式重新生成内容，是否继续？',
      okText: '继续切换',
      cancelText: '取消',
      onOk: proceed,
    })
    return
  }
  await proceed()
}

const handleFillFromSpec = async () => {
  const u = unit.value
  if (!u?.environment_id) {
    Message.warning('缺少环境信息，无法解析规格')
    return
  }
  specFilling.value = true
  try {
    const deployMode =
      u.platform === 'vm' ? 'vm' : u.platform === 'aws' && u.kind === 'lambda' ? 'lambda' : 'k8s'
    const resolved = await API.mdeploy.ResolveDeploySpec({
      environment_id: u.environment_id,
      deploy_mode: deployMode,
      deploy_spec_id: u.deploy_spec_id || undefined,
      profile: u.spec_profile || undefined,
    })
    const row = resolved?.spec
    if (!row?.spec && !resolved?.spec) {
      Message.warning(resolved?.message || '未找到可用规格')
      return
    }
    if (isAwsLambda.value) {
      applyLambdaDeploySpecResources(visualModel, row || resolved?.spec)
      if (mode.value === 'yaml') syncLambdaVisualToJsonRef(u, visualModel, manifestJson)
    } else if (isVmInstanceGroup.value) {
      applyVmDeploySpecResources(visualModel, row || resolved?.spec)
      if (mode.value === 'yaml') {
        syncVmVisualToYamlRef(u, visualModel, yamlInstanceGroup)
      }
    } else {
      applyK8sDeploySpecResources(visualModel, row || resolved?.spec)
      if (mode.value === 'yaml') {
        syncK8sVisualToYamlRefs(u, visualModel, yamlWorkload, yamlService, yamlIngress, workloadKind.value)
      }
    }
    markDirty()
    Message.success('已从环境规格填充机器配置')
  } catch (e) {
    Message.error(e?.message || '规格解析失败')
  } finally {
    specFilling.value = false
  }
}

const load = async () => {
  loading.value = true
  try {
    const [u, cfg] = await Promise.all([
      API.mdeploy.DeployUnitDetail(unitId.value),
      API.mdeploy.DeployUnitWorkloadConfig(unitId.value),
    ])
    unit.value = u
    initFromConfig(cfg, u)
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleValidate = async () => {
  validating.value = true
  try {
    const payload = buildPayload()
    let lintWarnings = []
    if (payload.mode === 'yaml') {
      const lint = isAwsLambda.value
        ? lintLambdaDocument(manifestJson.value)
        : isAwsCfnStack.value
          ? lintCfnStackDocument(manifestJson.value)
          : isVmInstanceGroup.value
            ? lintVmInstanceGroupDocument(yamlInstanceGroup.value)
            : lintK8sManifestDocuments(payload.documents || [])
      lintWarnings = lint.warnings || []
      if (lint.errors.length) {
        validateResult.errors = lint.errors.map((e) => ({
          doc_kind: e.doc_kind,
          message: e.message,
        }))
        validateResult.warnings = lintWarnings
        validationToken.value = ''
        Message.error('结构校验未通过，请根据提示修改')
        return
      }
    }

    const resp = await API.mdeploy.ValidateDeployUnitWorkloadConfig(unitId.value, payload)
    validateResult.errors = resp?.errors || []
    validateResult.warnings = [...lintWarnings, ...(resp?.warnings || [])]
    validateResult.dry_run_level = resp?.dry_run_level || ''
    validateResult.cluster_reachable = !!resp?.cluster_reachable
    if (resp?.ok) {
      validationToken.value = resp.validation_token || ''
      validatedAt.value = new Date().toLocaleString()
      dirty.value = false
      Message.success('校验通过，可以保存')
    } else {
      validationToken.value = ''
      Message.error('校验未通过，请根据提示修改')
    }
  } catch (e) {
    Message.error(e?.message || '校验失败')
  } finally {
    validating.value = false
  }
}

const handleSave = async () => {
  if (!validationToken.value) {
    Message.warning('请先校验配置')
    return
  }
  saving.value = true
  try {
    await API.mdeploy.SaveDeployUnitWorkloadConfig(unitId.value, {
      ...buildPayload(),
      validation_token: validationToken.value,
    })
    Message.success('部署配置已保存')
    router.push({ name: 'DeployUnitDetail', params: { id: unitId.value }, query: { tab: 'workload' } })
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.dwc-edit-page {
  padding: 16px 20px 24px;
}

.form-spin {
  width: 100%;
}
</style>

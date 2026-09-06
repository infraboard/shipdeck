import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { buildDefaultDeploymentYaml, ensureDeployUnitCatalog } from '@/utils/deployUnit'
import {
  dsBuiltinProfiles,
  dsProfileLabel,
  dsSizeLabel,
  ensureDeploySpecCatalog,
  formatSpecSummary,
} from '@/utils/deploySpec'
import { resolveDeployMode } from '@/composables/useDeployUnitFormCore'

const SOURCE_LABEL = {
  tech_stack: '技术栈模版',
  language: '语言级模版',
  environment_default: '环境默认模版',
  builtin_starter: '内置起步模版',
  explicit: '指定模版',
  none: '无模版',
}

const PROFILE_DESC_FALLBACK = {
  general: '均衡配比，适合大多数业务服务',
  cpu: '计算密集：编解码、批处理、高并发计算',
  memory: '内存密集：JVM、缓存、大数据内存计算',
  io: '存储/吞吐密集：日志、文件、本地缓存盘',
}

const SIZE_ORDER = ['tiny', 'small', 'medium', 'large', 'xlarge']

/**
 * @param {import('vue').Ref|import('vue').Reactive} unitForm
 * @param {import('vue').ComputedRef|import('vue').Ref} context
 */
export function useDeployUnitFormFields(unitForm, context) {
  const placementMode = ref('pool')
  const facilityLoading = ref(false)
  const facilityOptions = ref([])
  const yamlAutoSync = ref(true)
  const yamlPreviewVisible = ref(false)
  const resolvingYaml = ref(false)
  const templateSourceHint = ref('')
  const specLoading = ref(false)
  const specOptions = ref([])
  const specHint = ref('')
  const appliedSpecResources = ref(null)

  const showManifestEditor = computed(() => unitForm.platform === 'k8s')
  const currentDeployMode = computed(() =>
    resolveDeployMode(unitForm.platform, context.value?.createTypeId),
  )

  const poolOptions = computed(() => {
    const set = new Set()
    for (const item of facilityOptions.value) {
      const p = String(item?.pool || '').trim()
      if (p) set.add(p)
    }
    if (!set.has('default')) set.add('default')
    return [...set].sort()
  })

  const mapProfileOption = (p) => ({
    value: p.value,
    label: p.label || dsProfileLabel(p.value),
    description: p.description || PROFILE_DESC_FALLBACK[p.value] || '',
  })

  const specProfileOptions = computed(() => {
    const builtins = dsBuiltinProfiles().map(mapProfileOption)
    const items = specOptions.value || []
    const available = new Set(items.map((s) => String(s.profile || '')))
    const list = builtins.filter((p) => available.has(p.value))
    for (const profile of available) {
      if (!list.some((p) => p.value === profile) && profile) {
        list.push(mapProfileOption({ value: profile, label: dsProfileLabel(profile) }))
      }
    }
    return list.length ? list : builtins
  })

  const filteredSpecOptions = computed(() => {
    const profile = unitForm.spec_profile
    if (!profile) return []
    return [...(specOptions.value || [])]
      .filter((s) => String(s.profile || '') === profile)
      .sort((a, b) => {
        if (!!b.is_default !== !!a.is_default) return a.is_default ? -1 : 1
        const ia = SIZE_ORDER.indexOf(a.size)
        const ib = SIZE_ORDER.indexOf(b.size)
        return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib)
      })
  })

  const specSelectPlaceholder = computed(() => {
    if (!context.value?.environmentId) return '请先选择环境'
    if (!specLoading.value && !specOptions.value.length) return '该环境暂无规格，请先导入'
    if (!unitForm.spec_profile) return '请先选择规格类型'
    if (!filteredSpecOptions.value.length) return '该类型下暂无规格'
    return '已按类型预填默认规格，可改选'
  })

  const specSelectExtra = computed(() => {
    if (!context.value?.environmentId) return '选定环境后加载该部署方式下的规格'
    if (!specLoading.value && !specOptions.value.length) {
      return '请到环境详情 →「部署规格」导入推荐规格后再选'
    }
    if (!unitForm.spec_profile) return '先选类型，再选尺码规格'
    return '切换规格类型会自动填入该类型默认规格'
  })

  const exposureTypeHint = computed(() => {
    const map = {
      none: '不创建 Service，仅适合集群内直连或后续再配暴露。',
      cluster_ip: '集群内 ClusterIP，微服务互调的默认选择。',
      node_port: '通过节点端口从集群外访问，注意安全组与端口冲突。',
      load_balancer: '申请云 LB，适合直接对外；可能产生云费用。',
      ingress: '按域名/路径接入，请同时填写 Hosts。',
      host_port: '占用宿主机端口，多副本时需注意端口冲突。',
    }
    return map[unitForm.exposure?.type] || '选择服务如何被访问。'
  })

  const specOptionLabel = (s) => {
    const size = s?.size ? dsSizeLabel(s.size) : ''
    const summary = formatSpecSummary(s?.spec, s?.deploy_mode || currentDeployMode.value)
    const name = size || s?.display_name || s?.name || s?.id || '-'
    const res = summary.primary ? ` · ${summary.primary}` : ''
    return `${name}${s?.is_default ? '（默认）' : ''}${res}`
  }

  const specSummaryOf = (s) => formatSpecSummary(s?.spec, s?.deploy_mode || currentDeployMode.value)

  const syncProfileFromSpecId = (specId) => {
    if (!specId) return
    const hit = (specOptions.value || []).find((s) => s.id === specId)
    if (hit?.profile) unitForm.spec_profile = hit.profile
  }

  const pickDefaultSpecInProfile = (profile) => {
    const list = (specOptions.value || []).filter((s) => String(s.profile || '') === profile)
    if (!list.length) return undefined
    return list.find((s) => s.is_default)?.id || list.find((s) => s.size === 'medium')?.id || list[0]?.id
  }

  const applySpecPayload = (specRow, source) => {
    const s = specRow?.spec || {}
    appliedSpecResources.value = { ...s }
    const profileLabel = specRow?.profile ? dsProfileLabel(specRow.profile) : ''
    const sizeLabel = specRow?.size ? dsSizeLabel(specRow.size) : ''
    const title =
      [profileLabel, sizeLabel].filter(Boolean).join(' · ') ||
      specRow.display_name ||
      specRow.name
    const label =
      source === 'explicit'
        ? `规格 · ${title}`
        : source === 'environment_default'
          ? `该类型默认 · ${title}`
          : ''
    specHint.value = label || (source === 'none' ? '该规格类型尚未设默认，可手填' : '')
  }

  const composeImage = () => {
    const ref = String(unitForm.workload_spec.artifact_ref || '').trim()
    const tag = String(unitForm.workload_spec.artifact_tag || '').trim()
    if (!ref) return 'app:placeholder'
    if (!tag || ref.includes(':')) return ref
    return `${ref}:${tag}`
  }

  const buildManifestTemplate = () => {
    const res = appliedSpecResources.value || {}
    return buildDefaultDeploymentYaml({
      name: unitForm.name || 'app',
      namespace: unitForm.target.k8s_namespace || 'default',
      image: composeImage(),
      replicas: unitForm.workload_spec.replicas ?? 1,
      containerPort: unitForm.exposure.target_port || 8080,
      cpuRequest: res.cpu_request,
      cpuLimit: res.cpu_limit,
      memoryRequest: res.memory_request,
      memoryLimit: res.memory_limit,
    })
  }

  const buildRenderPayload = (content, contentFormat, templateId) => ({
    environment_id: context.value?.environmentId,
    template_id: templateId || undefined,
    content: content || undefined,
    content_format: contentFormat || 'yaml_gotmpl',
    app_id: context.value?.appId,
    service_id: context.value?.serviceId,
    unit_name: unitForm.name || 'app',
    platform: unitForm.platform,
    kind: unitForm.kind,
    target: {
      k8s_namespace: unitForm.target.k8s_namespace || 'default',
      facility_pool: unitForm.target.facility_pool,
      facility_ref: unitForm.target.facility_ref,
    },
    workload: {
      artifact_ref: unitForm.workload_spec.artifact_ref,
      artifact_tag: unitForm.workload_spec.artifact_tag,
      replicas: unitForm.workload_spec.replicas ?? 1,
    },
    exposure: {
      type: unitForm.exposure.type,
      port: unitForm.exposure.port,
      target_port: unitForm.exposure.target_port || 8080,
    },
    params: {},
    redact: true,
  })

  const applyLocalYamlFallback = (hint) => {
    unitForm.workload_spec.manifest_yaml = buildManifestTemplate()
    templateSourceHint.value = hint
  }

  const resolveAndApplySpec = async () => {
    const envId = context.value?.environmentId
    if (!envId) {
      appliedSpecResources.value = null
      specHint.value = ''
      return
    }
    try {
      const resolved = await API.mdeploy.ResolveDeploySpec({
        environment_id: envId,
        deploy_mode: currentDeployMode.value,
        profile: unitForm.spec_profile || undefined,
        deploy_spec_id: unitForm.deploy_spec_id || undefined,
      })
      if (resolved?.spec) {
        if (!unitForm.deploy_spec_id && resolved.spec.id) {
          unitForm.deploy_spec_id = resolved.spec.id
          if (resolved.spec.profile && !unitForm.spec_profile) {
            unitForm.spec_profile = resolved.spec.profile
          }
        } else if (resolved.spec.profile) {
          unitForm.spec_profile = resolved.spec.profile
        }
        applySpecPayload(resolved.spec, resolved.source)
      } else {
        appliedSpecResources.value = null
        specHint.value = resolved?.message || '尚未设置默认规格'
      }
    } catch {
      appliedSpecResources.value = null
      specHint.value = '规格解析失败'
    }
  }

  const loadSpecOptions = async () => {
    const envId = String(context.value?.environmentId || '').trim()
    if (!envId) {
      specOptions.value = []
      unitForm.deploy_spec_id = undefined
      return
    }
    specLoading.value = true
    try {
      const resp = await API.mdeploy.DeploySpecList({
        environment_id: envId,
        deploy_mode: currentDeployMode.value,
        page_size: 200,
        page_number: 1,
      })
      const items = resp?.items || []
      specOptions.value = items
      if (unitForm.deploy_spec_id && !items.some((s) => s.id === unitForm.deploy_spec_id)) {
        unitForm.deploy_spec_id = undefined
      }
      syncProfileFromSpecId(unitForm.deploy_spec_id)
      if (!unitForm.spec_profile) {
        const def = items.find((s) => s.is_default) || items.find((s) => s.profile === 'general')
        unitForm.spec_profile = def?.profile || items[0]?.profile || 'general'
      }
      if (unitForm.spec_profile && !unitForm.deploy_spec_id) {
        unitForm.deploy_spec_id = pickDefaultSpecInProfile(unitForm.spec_profile)
      }
    } catch {
      specOptions.value = []
    } finally {
      specLoading.value = false
    }
    await resolveAndApplySpec()
  }

  const resolveAndFillYaml = async (force = false) => {
    if (!showManifestEditor.value) return
    if (!force && unitForm.workload_spec.manifest_yaml?.trim() && !yamlAutoSync.value) return
    const envId = context.value?.environmentId
    if (!envId) {
      applyLocalYamlFallback('本地默认骨架（选择环境后将解析部署模版）')
      if (force) yamlAutoSync.value = true
      return
    }
    resolvingYaml.value = true
    try {
      await resolveAndApplySpec()
      const meta = context.value?.serviceMeta || {}
      const resolved = await API.mdeploy.ResolveDeployTemplate({
        environment_id: envId,
        platform: unitForm.platform,
        kind: unitForm.kind,
        language: meta.language || '',
        tech_stack: meta.tech_stack || '',
      })
      const content = resolved?.template?.content || ''
      const format = resolved?.template?.content_format || 'yaml_gotmpl'
      const source = resolved?.source || 'none'
      const tplId = source === 'builtin_starter' || source === 'none' ? undefined : resolved?.template?.id
      if (!content) {
        applyLocalYamlFallback(resolved?.message || '无可用模版，请手写 YAML')
        if (force) yamlAutoSync.value = true
        return
      }
      const rendered = await API.mdeploy.RenderDeployTemplate(buildRenderPayload(content, format, tplId))
      unitForm.workload_spec.manifest_yaml = rendered?.content || content
      const label = SOURCE_LABEL[source] || source
      templateSourceHint.value = resolved?.message ? `${label} · ${resolved.message}` : label
      if (force) yamlAutoSync.value = true
    } catch {
      applyLocalYamlFallback('模版解析失败，已回退本地骨架（可手写）')
      if (force) yamlAutoSync.value = true
    } finally {
      resolvingYaml.value = false
    }
  }

  const loadFacilities = async () => {
    const envId = String(context.value?.environmentId || '').trim()
    if (!envId) {
      facilityOptions.value = []
      return
    }
    facilityLoading.value = true
    try {
      const resp = await API.cmdb.FacilityList({
        environment_id: envId,
        kind: 'kubernetes',
        page_size: 200,
        page_number: 1,
      })
      facilityOptions.value = (resp?.items || []).filter((i) => i.enabled !== false)
    } catch {
      facilityOptions.value = []
    } finally {
      facilityLoading.value = false
    }
  }

  const onPlacementModeChange = () => {
    if (placementMode.value === 'facility') {
      unitForm.target.facility_pool = ''
    } else {
      unitForm.target.facility_ref = ''
      if (!unitForm.target.facility_pool) unitForm.target.facility_pool = 'default'
    }
  }

  const onFacilityPick = () => {
    if (unitForm.target.facility_ref) {
      placementMode.value = 'facility'
      unitForm.target.facility_pool = ''
    }
  }

  const onPoolPick = () => {
    if (unitForm.target.facility_pool) {
      placementMode.value = 'pool'
      unitForm.target.facility_ref = ''
    }
  }

  const onSpecProfileChange = async (profile) => {
    const next = String(profile || '').trim()
    unitForm.spec_profile = next
    if (!next) {
      unitForm.deploy_spec_id = undefined
      await resolveAndApplySpec()
      return
    }
    const current = (specOptions.value || []).find((s) => s.id === unitForm.deploy_spec_id)
    if (!current || String(current.profile || '') !== next) {
      unitForm.deploy_spec_id = pickDefaultSpecInProfile(next)
    }
    await onDeploySpecPick()
  }

  const onDeploySpecPick = async () => {
    await resolveAndApplySpec()
    if (showManifestEditor.value && yamlAutoSync.value) {
      await resolveAndFillYaml(true)
    }
  }

  const syncYamlFromBasics = () => {
    if (!yamlAutoSync.value || !showManifestEditor.value) return
    resolveAndFillYaml(false)
  }

  const resetManifestYaml = async (silent = false) => {
    yamlAutoSync.value = true
    await resolveAndFillYaml(true)
    if (!silent) Message.success('已按当前环境/服务重新解析模版')
  }

  const ensureReady = async () => {
    await bootstrap()
    if (showManifestEditor.value && !unitForm.workload_spec.manifest_yaml?.trim()) {
      yamlAutoSync.value = true
      await resolveAndFillYaml(true)
    }
  }

  const bootstrap = async () => {
    await Promise.all([ensureDeployUnitCatalog(), ensureDeploySpecCatalog()])
    if (unitForm.platform === 'k8s') {
      placementMode.value = 'pool'
      unitForm.target.facility_pool = unitForm.target.facility_pool || 'default'
    }
    await loadFacilities()
    await loadSpecOptions()
    if (showManifestEditor.value) {
      await resolveAndFillYaml(true)
    }
  }

  watch(
    () => [context.value?.environmentId, unitForm.platform, unitForm.kind],
    async ([envId], prev) => {
      if (!envId) return
      if (prev && prev[0] !== envId) {
        unitForm.deploy_spec_id = undefined
      }
      await loadFacilities()
      await loadSpecOptions()
      if (showManifestEditor.value) await resolveAndFillYaml(true)
    },
  )

  watch(
    () => unitForm.name,
    () => syncYamlFromBasics(),
  )

  return {
    placementMode,
    facilityLoading,
    facilityOptions,
    poolOptions,
    yamlPreviewVisible,
    resolvingYaml,
    templateSourceHint,
    specLoading,
    specOptions,
    specHint,
    appliedSpecResources,
    showManifestEditor,
    specProfileOptions,
    filteredSpecOptions,
    specSelectPlaceholder,
    specSelectExtra,
    exposureTypeHint,
    specOptionLabel,
    specSummaryOf,
    onPlacementModeChange,
    onFacilityPick,
    onPoolPick,
    onSpecProfileChange,
    onDeploySpecPick,
    syncYamlFromBasics,
    resetManifestYaml,
    ensureReady,
    bootstrap,
  }
}

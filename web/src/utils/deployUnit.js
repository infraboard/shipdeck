/**
 * 部署单元「新建」入口类型：先选型，再进独立创建页。
 * platform / kind 与后端 deploy_unit 枚举对齐。
 * 管理态 / 运行态字典从 GET /deploy_unit/catalog 加载，禁止前后端各维护一份。
 */
import { reactive } from 'vue'
import API from '@/api'
import { createCatalogLoader, labelOf, colorOf, replaceArray } from '@/utils/catalogLoader'

/** @typedef {{
 *   id: string,
 *   title: string,
 *   description: string,
 *   points: string[],
 *   highlights?: string[],
 *   platform: string,
 *   defaultKind: string,
 *   lockKind?: boolean,
 *   kindFilter?: string[],
 *   routeName: string,
 *   badge?: string,
 *   badgeColor?: string,
 *   color?: string,
 *   disabled?: boolean,
 * }} DeployUnitCreateType */

/** @type {DeployUnitCreateType[]} */
export const DEPLOY_UNIT_CREATE_TYPES = [
  {
    id: 'k8s',
    title: 'K8s 部署',
    description: '容器工作负载；进入后选择发布会话类型（直发 / 蓝绿分批 / 金丝雀 / 灰度）。',
    points: ['平台：k8s', '可选多种工作负载形态', '支持 Namespace / 设施池'],
    highlights: ['直发、蓝绿分批、金丝雀、灰度', '按会话类型一次创建多槽', '挂载环境内 Kubernetes 设施'],
    platform: 'k8s',
    defaultKind: 'deployment',
    lockKind: false,
    routeName: 'DeployUnitCreateK8s',
    badge: '常用',
    badgeColor: 'arcoblue',
    color: 'rgb(var(--primary-6))',
  },
  {
    id: 'vm',
    title: '虚拟机部署',
    description: '主机或实例组投放；进入后选择发布会话类型（直发 / 逐台）。',
    points: ['平台：vm', '实例组 / 蓝绿 / 主从 / Compose', '关联主机组目标'],
    highlights: ['直发单槽或逐台发布', '传统主机/实例组', '可与发布会话配合'],
    platform: 'vm',
    defaultKind: 'instance_group',
    lockKind: false,
    routeName: 'DeployUnitCreateVm',
    color: 'rgb(var(--success-6))',
  },
  {
    id: 'lambda',
    title: 'Lambda 部署',
    description: '云函数工作负载，表单与 K8s/主机差异大，独立创建以免字段混杂。',
    points: ['平台：aws', '形态锁定为 lambda', '配置区域与云账号'],
    highlights: ['事件驱动 / 按需计费', '独立入口避免字段混杂', '配置 Region 与云账号'],
    platform: 'aws',
    defaultKind: 'lambda',
    lockKind: true,
    kindFilter: ['lambda'],
    routeName: 'DeployUnitCreateLambda',
    color: 'rgb(var(--warning-6))',
  },
  {
    id: 'aws-stack',
    title: 'AWS Stack',
    description: 'CloudFormation / 栈式基础设施与服务编排，适合声明式整栈发布。',
    points: ['平台：aws', '形态锁定为 cfn_stack', '配置区域与云账号'],
    highlights: ['整栈基础设施编排', '声明式发布与回滚', '适合 IaC 场景'],
    platform: 'aws',
    defaultKind: 'cfn_stack',
    lockKind: true,
    kindFilter: ['cfn_stack'],
    routeName: 'DeployUnitCreateAwsStack',
    color: 'rgb(var(--orangered-6))',
  },
]

export function getDeployUnitCreateType(idOrRouteName) {
  const key = String(idOrRouteName || '').trim()
  return (
    DEPLOY_UNIT_CREATE_TYPES.find((t) => t.id === key || t.routeName === key) || null
  )
}

/** 各创建入口的产品化引导文案（选型卡 / 表单侧栏 / 顶部说明） */
export const DEPLOY_UNIT_CREATE_GUIDES = {
  blue_green: {
    id: 'blue_green',
    previewTitle: '将创建的集群',
    previewDesc: '发布会话内：对侧先 +N 验活，通过后主版本 -N；人控每批新旧实例个数。',
    alert:
      '本页只创建配置与槽位，不会立刻部署制品。典型：主版本 20 实例 → 对侧 +2 观察 → 正常则主版本 -2 → 循环直至迁移完成；异常则仅对侧 -2 回滚本批。',
    steps: [
      '创建蓝绿分批双集群（本页）',
      '两集群注册同一 LB',
      '发布会话：对侧 +N → 观察',
      '正常：主版本 -N；异常：对侧 -N',
    ],
    highlights: ['人控每批实例个数', '先验新再缩旧', '异常仅撤回本批新增'],
    scenarios: ['Nginx/OpenResty 网关', '四层 LB 后端池', '网络前置代理'],
  },
  k8s: {
    id: 'k8s',
    previewTitle: '创建后将得到',
    previewDesc: '单槽部署单元；复杂发布可后续改为蓝绿或多槽，或走发布会话。',
    alert:
      '本页只写入部署单元（环境、K8s 目标、规格、暴露方式），不会立刻拉镜像上线。完成创建后请在「应用配置」关联配置块，再通过「快速部署」（直发发布会话）选择制品与策略。',
    steps: [
      '创建单元并选定环境与集群设施',
      '关联配置块 / 部署模版',
      '快速部署（直发发布会话，单单元）',
      '多单元或切流走发布会话菜单',
    ],
    highlights: ['测试/生产单槽直发', '滚动升级，适合无状态服务', '可扩展蓝绿或多槽'],
    scenarios: ['微服务常规发布', '测试环境快速迭代'],
  },
  vm: {
    id: 'vm',
    previewTitle: '创建后将得到',
    previewDesc: '主机或实例组上的部署单元；逐台、分批可在发布会话内推进。',
    alert:
      '本页定义 VM 投放目标与规格，不会立刻安装软件包。创建后在「应用配置」维护配置块，通过快速部署（直发会话）或泳道发布会话完成实际上线。',
    steps: [
      '创建单元并绑定主机组 / 架构',
      '配置启动脚本与配置文件',
      '快速部署（直发会话）或泳道发布会话',
      '验证后切流或全量切换',
    ],
    highlights: ['传统主机/实例组', '逐台或分批发布', '可与发布会话配合'],
    scenarios: ['包部署 / Compose', '物理机或虚机集群'],
  },
  lambda: {
    id: 'lambda',
    previewTitle: '创建后将得到',
    previewDesc: 'AWS Lambda 函数部署单元；发布时更新函数代码与配置。',
    alert:
      '独立入口仅包含 Lambda 所需字段。请填写 Region 与云账号引用，创建后在详情页补充配置，再通过快速部署发布函数版本。',
    steps: [
      '创建 Lambda 单元并指定 Region',
      '关联密钥、环境变量等配置',
      '快速部署上传/选择函数包',
      '别名或流量分配在 AWS 侧或后续扩展',
    ],
    highlights: ['事件驱动 / 按需计费', '字段精简不混杂 K8s 配置', '需配置云账号'],
    scenarios: ['API 网关后端', '定时任务 / 事件处理'],
  },
  'aws-stack': {
    id: 'aws-stack',
    previewTitle: '创建后将得到',
    previewDesc: 'CloudFormation 栈式部署单元，适合声明式整栈变更。',
    alert:
      '本页登记栈部署载体与目标账号/区域。实际变更通过 Pipeline 执行栈模板，请关注栈事件与回滚策略。',
    steps: [
      '创建 Stack 单元并指定 Region / 账号',
      '绑定栈模板与参数配置',
      'Pipeline 触发栈 create/update',
      '监控栈事件，失败按栈策略回滚',
    ],
    highlights: ['整栈 IaC 编排', '声明式发布与回滚', '适合基础设施层'],
    scenarios: ['CloudFormation 整栈', '环境级基础设施发布'],
  },
}

export function getDeployUnitCreateGuide(idOrRouteName) {
  const meta = getDeployUnitCreateType(idOrRouteName)
  if (meta?.id) return DEPLOY_UNIT_CREATE_GUIDES[meta.id] || null
  return DEPLOY_UNIT_CREATE_GUIDES[idOrRouteName] || null
}

/** @type {Array<{ value: string, label: string, hint?: string, detail?: string, color?: string }>} */
export const DEPLOY_UNIT_STATUS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, detail?: string, color?: string }>} */
export const DEPLOY_UNIT_PHASE_OPTIONS = reactive([])

/** @type {Array<{ value: string, label: string, hint?: string, detail?: string }>} */
export const DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, detail?: string }>} */
export const DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, detail?: string }>} */
export const DEPLOY_UNIT_SLOT_ROLE_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, color?: string }>} */
export const DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, color?: string }>} */
export const DEPLOY_UNIT_LAST_RELEASE_OUTCOME_OPTIONS = reactive([])
/** @type {Array<{ value: string, label: string, hint?: string, color?: string }>} */
export const DEPLOY_UNIT_HEALTH_OPTIONS = reactive([])

export let DEPLOY_UNIT_RELEASE_TOOLTIP =
  '发布档案：槽位角色与流量记账；宏观流程由 Pipeline 编排，复杂发布在发布会话内人工操作。'

export let DEPLOY_UNIT_LIFECYCLE_TOOLTIP =
  '管理态：启用 ⇄ 停用；删除进入「删除中」。与运行态正交。'
export let DEPLOY_UNIT_PHASE_TOOLTIP =
  '运行态（K8s Deployment 统一抽象）：待部署 → 部署中 → 正常运行；可暂停/回滚；降级或失败需介入。'

const statusLoader = createCatalogLoader(
  () => API.mdeploy.DeployUnitCatalog(),
  (data) => {
    replaceArray(DEPLOY_UNIT_STATUS_OPTIONS, data.statuses)
    replaceArray(DEPLOY_UNIT_PHASE_OPTIONS, data.phases)
    replaceArray(DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS, data.capacity_classes)
    replaceArray(DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS, data.release_shapes)
    replaceArray(DEPLOY_UNIT_SLOT_ROLE_OPTIONS, data.slot_roles)
    replaceArray(DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS, data.traffic_providers)
    replaceArray(DEPLOY_UNIT_LAST_RELEASE_OUTCOME_OPTIONS, data.last_release_outcomes)
    replaceArray(DEPLOY_UNIT_HEALTH_OPTIONS, data.workload_healths)
    if (data.lifecycle_tooltip) {
      DEPLOY_UNIT_LIFECYCLE_TOOLTIP = data.lifecycle_tooltip
    }
    if (data.phase_tooltip) {
      DEPLOY_UNIT_PHASE_TOOLTIP = data.phase_tooltip
    }
    if (data.release_tooltip) {
      DEPLOY_UNIT_RELEASE_TOOLTIP = data.release_tooltip
    }
  },
)

export async function ensureDeployUnitCatalog(force = false) {
  return statusLoader.ensure(force)
}

export function deployUnitStatusLabel(status) {
  return labelOf(DEPLOY_UNIT_STATUS_OPTIONS, status, status || '-')
}

export function deployUnitStatusColor(status) {
  const hit = (DEPLOY_UNIT_STATUS_OPTIONS || []).find((o) => o.value === status)
  if (hit?.color) return hit.color
  if (status === 'active') return 'green'
  if (status === 'deleting') return 'orangered'
  return 'gray'
}

export function deployUnitPhaseLabel(phase) {
  return labelOf(DEPLOY_UNIT_PHASE_OPTIONS, phase || 'pending', phase || '待部署')
}

export function deployUnitCapacityClassLabel(value) {
  return labelOf(DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS, value, value || '-')
}

export function deployUnitReleaseShapeLabel(value) {
  return labelOf(DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS, value, value || '-')
}

const SLOT_ROLE_LABEL_FALLBACK = {
  stable: '稳定主槽',
  blue: '蓝集群',
  green: '绿集群',
  slot_a: '对等槽 A',
  slot_b: '对等槽 B',
  slot_c: '对等槽 C',
  canary: '金丝雀验证槽',
  pre_release: '预发槽',
  gray: '灰度白名单验证槽',
}

export function deployUnitSlotRoleLabel(value) {
  const key = String(value || '').trim()
  if (!key) return '-'
  const fromCatalog = labelOf(DEPLOY_UNIT_SLOT_ROLE_OPTIONS, key, '')
  if (fromCatalog && fromCatalog !== key) return fromCatalog
  return SLOT_ROLE_LABEL_FALLBACK[key] || key
}

/**
 * 会话上下文下的槽位文案。
 *   - canary（金丝雀）：stable=主版本池、canary=金丝雀验证槽（两槽不对等）；
 *   - slot_rollout（灰度滚动）：slot_a/slot_b 是对等可交替槽，不带主次。
 */
export function deployUnitSlotRoleLabelForSession(value, sessionType) {
  const key = String(value || '').trim()
  const st = String(sessionType || '').trim().toLowerCase()
  if (st === 'canary') {
    if (key === 'stable') return 'stable（主版本池）'
    if (key === 'canary') return 'canary（金丝雀验证槽）'
  }
  if (st === 'slot_rollout') {
    if (key === 'slot_a') return 'slot_a（对等槽）'
    if (key === 'slot_b') return 'slot_b（对等槽）'
  }
  return deployUnitSlotRoleLabel(value)
}

export function deployUnitTrafficProviderLabel(value) {
  return labelOf(DEPLOY_UNIT_TRAFFIC_PROVIDER_OPTIONS, value, value || '默认')
}

export function deployUnitLastReleaseLabel(outcome) {
  if (!outcome) return '尚未发布'
  return labelOf(DEPLOY_UNIT_LAST_RELEASE_OUTCOME_OPTIONS, outcome, outcome)
}

export function deployUnitLastReleaseColor(outcome) {
  if (!outcome) return 'gray'
  return colorOf(DEPLOY_UNIT_LAST_RELEASE_OUTCOME_OPTIONS, outcome, 'gray')
}

export function deployUnitHealthLabel(health) {
  return labelOf(DEPLOY_UNIT_HEALTH_OPTIONS, health || 'unknown', health || '未知')
}

export function deployUnitHealthColor(health) {
  return colorOf(DEPLOY_UNIT_HEALTH_OPTIONS, health || 'unknown', 'gray')
}

/** 服务详情「部署」Tab：按环境分组，承接槽排前 */
export function groupDeployUnitsByEnvironment(items) {
  const map = new Map()
  for (const u of items || []) {
    const key = String(u.environment_id || u.env_name || '').trim()
    if (!key) continue
    if (!map.has(key)) {
      map.set(key, {
        environment_id: u.environment_id || '',
        env_name: u.env_name || '',
        units: [],
      })
    }
    const g = map.get(key)
    if (!g.env_name && u.env_name) g.env_name = u.env_name
    g.units.push(u)
  }
  for (const g of map.values()) {
    g.units.sort((a, b) => {
      const aa = a.traffic_binding?.is_active ? 0 : 1
      const bb = b.traffic_binding?.is_active ? 0 : 1
      if (aa !== bb) return aa - bb
      return String(a.name || '').localeCompare(String(b.name || ''))
    })
  }
  return [...map.values()].sort((a, b) =>
    String(a.env_name || a.environment_id).localeCompare(String(b.env_name || b.environment_id)),
  )
}

export function lastReleaseListRoute(record) {
  const lr = record?.last_release
  if (!lr) return null
  if (lr.application_release_id) {
    return { name: 'ApplicationReleaseDetail', params: { id: lr.application_release_id } }
  }
  if (lr.release_session_id) {
    return { name: 'ReleaseSessionDetail', params: { id: lr.release_session_id } }
  }
  if (lr.service_deploy_id) {
    return { name: 'ServiceDeployDetail', params: { id: lr.service_deploy_id } }
  }
  return null
}

export function formatDeployUnitRelativeTime(iso) {
  if (!iso) return ''
  const t = new Date(iso)
  if (Number.isNaN(t.getTime())) return ''
  const diff = Date.now() - t.getTime()
  if (diff < 0) return t.toLocaleString()
  const min = Math.floor(diff / 60000)
  if (min < 1) return '刚刚'
  if (min < 60) return `${min} 分钟前`
  const hour = Math.floor(min / 60)
  if (hour < 24) return `${hour} 小时前`
  const day = Math.floor(hour / 24)
  if (day < 7) return `${day} 天前`
  return t.toLocaleDateString()
}

export function deployUnitOptionHint(options, value) {
  const hit = (options || []).find((o) => o.value === value)
  return hit?.hint || hit?.detail || ''
}

export function deployUnitPhaseColor(phase) {
  const hit = (DEPLOY_UNIT_PHASE_OPTIONS || []).find((o) => o.value === phase)
  if (hit?.color) return hit.color
  const map = {
    pending: 'gray',
    deploying: 'arcoblue',
    running: 'green',
    rolling_back: 'orangered',
    paused: 'gold',
    degraded: 'orangered',
    failed: 'red',
    scaled_down: 'gray', // 历史别名，等同 stopped
    stopped: 'gray',
    released: 'magenta',
    suspended: 'gray',
    unknown: 'gray',
  }
  return map[phase] || 'gray'
}

/** K8s 资源名：小写字母数字与连字符 */
export function sanitizeK8sName(raw) {
  return String(raw || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 63) || 'app'
}

/**
 * 生成可编辑的 Deployment 初始 YAML（创建页默认模板）。
 */
export function buildDefaultDeploymentYaml({
  name = 'app',
  namespace = 'default',
  image = 'nginx:latest',
  replicas = 1,
  containerPort = 8080,
  cpuRequest = '100m',
  cpuLimit = '1',
  memoryRequest = '128Mi',
  memoryLimit = '512Mi',
  probes = null,
} = {}) {
  const app = sanitizeK8sName(name)
  const ns = String(namespace || 'default').trim() || 'default'
  const imageRef = String(image || '').trim() || 'nginx:latest'
  const reps = Number.isFinite(Number(replicas)) ? Math.max(0, Number(replicas)) : 1
  const port = Number(containerPort) || 8080
  const cpuReq = String(cpuRequest || '100m')
  const cpuLim = String(cpuLimit || '1')
  const memReq = String(memoryRequest || '128Mi')
  const memLim = String(memoryLimit || '512Mi')
  const probeYaml = buildProbeYamlBlock(probes, port)
  return `apiVersion: apps/v1
kind: Deployment
metadata:
  name: ${app}
  namespace: ${ns}
  labels:
    app: ${app}
spec:
  replicas: ${reps}
  selector:
    matchLabels:
      app: ${app}
  template:
    metadata:
      labels:
        app: ${app}
    spec:
      containers:
        - name: ${app}
          image: ${imageRef}
          ports:
            - name: http
              containerPort: ${port}
${probeYaml}          resources:
            requests:
              cpu: ${cpuReq}
              memory: ${memReq}
            limits:
              cpu: "${cpuLim}"
              memory: ${memLim}
`
}

/**
 * 生成可编辑的 StatefulSet 初始 YAML。
 */
export function buildDefaultStatefulSetYaml({
  name = 'app',
  namespace = 'default',
  image = 'nginx:latest',
  replicas = 1,
  containerPort = 8080,
  cpuRequest = '100m',
  cpuLimit = '1',
  memoryRequest = '128Mi',
  memoryLimit = '512Mi',
  probes = null,
} = {}) {
  const app = sanitizeK8sName(name)
  const ns = String(namespace || 'default').trim() || 'default'
  const imageRef = String(image || '').trim() || 'nginx:latest'
  const reps = Number.isFinite(Number(replicas)) ? Math.max(0, Number(replicas)) : 1
  const port = Number(containerPort) || 8080
  const cpuReq = String(cpuRequest || '100m')
  const cpuLim = String(cpuLimit || '1')
  const memReq = String(memoryRequest || '128Mi')
  const memLim = String(memoryLimit || '512Mi')
  const probeYaml = buildProbeYamlBlock(probes, port)
  return `apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: ${app}
  namespace: ${ns}
  labels:
    app: ${app}
spec:
  serviceName: ${app}
  replicas: ${reps}
  selector:
    matchLabels:
      app: ${app}
  template:
    metadata:
      labels:
        app: ${app}
    spec:
      containers:
        - name: ${app}
          image: ${imageRef}
          ports:
            - name: http
              containerPort: ${port}
${probeYaml}          resources:
            requests:
              cpu: ${cpuReq}
              memory: ${memReq}
            limits:
              cpu: "${cpuLim}"
              memory: ${memLim}
`
}

function buildProbeYamlBlock(probes, defaultPort) {
  if (!probes) return ''
  const lines = []
  if (probes.readiness?.enabled) {
    const path = probes.readiness.path || '/healthz'
    const p = probes.readiness.port || defaultPort
    lines.push(`          readinessProbe:
            httpGet:
              path: ${path}
              port: ${p}
            initialDelaySeconds: 5
            periodSeconds: 10`)
  }
  if (probes.liveness?.enabled) {
    const path = probes.liveness.path || '/healthz'
    const p = probes.liveness.port || defaultPort
    lines.push(`          livenessProbe:
            httpGet:
              path: ${path}
              port: ${p}
            initialDelaySeconds: 15
            periodSeconds: 20`)
  }
  if (!lines.length) return ''
  return `${lines.join('\n')}\n`
}

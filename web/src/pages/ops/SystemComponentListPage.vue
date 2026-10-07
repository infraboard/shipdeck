<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">系统组件</h1>
          <a-tag color="arcoblue" size="medium">{{ catalog.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          平台内置组件（网关等）以「部署单元 + 应用配置」的方式一键装进环境：安装即升级，可回滚到任意历史版本；
          平台会持续巡检已安装版本是否落后于平台。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="reloadAll">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>
    </section>

    <a-alert
      v-if="driftFindings.length"
      type="warning"
      class="drift-alert"
      :show-icon="true"
    >
      <template #title>
        检测到 {{ driftFindings.length }} 个组件版本落后于平台（网关可能仍在跑旧插件）
      </template>
      <div v-for="f in driftFindings" :key="f.install_id" class="drift-item">
        {{ f.component_id }} @ {{ f.namespace }} · 已装 {{ shortDigest(f.installed_digest) }} → 平台
        {{ shortDigest(f.current_digest) }}
        <a-link @click="goRollbackByTarget(f)">去处理</a-link>
      </div>
    </a-alert>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="panel-title">可安装组件</div>
        <a-spin :loading="loading">
          <a-table
            :data="catalog"
            :columns="catalogColumns"
            :pagination="false"
            row-key="id"
            :bordered="false"
          >
            <template #name="{ record }">
              <div class="cell-name">{{ record.name || record.id }}</div>
              <div class="cell-sub">{{ record.id }}</div>
            </template>
            <template #description="{ record }">
              <span class="cell-desc">{{ record.description }}</span>
            </template>
            <template #steps="{ record }">
              <a-space :size="6" wrap>
                <a-tag v-for="s in record.steps || []" :key="s.name" size="small">
                  {{ s.name }}
                </a-tag>
              </a-space>
            </template>
            <template #actions="{ record }">
              <PermAction code="mdeploy.deploy:write">
                <template #default="{ disabled }">
                  <a-button type="primary" size="small" :disabled="disabled" @click="openInstall(record)">
                    <template #icon><icon-plus /></template>
                    安装
                  </a-button>
                </template>
              </PermAction>
            </template>
            <template #empty>
              <a-empty description="没有可安装的系统组件" />
            </template>
          </a-table>
        </a-spin>
      </div>

      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <div class="panel-title">已安装组件</div>
          <a-space :size="12" wrap>
            <EnvSelectField v-model="environmentId" placeholder="全部环境" class="env-filter" />
          </a-space>
        </div>
        <a-spin :loading="loading">
          <a-table
            :data="latestInstalls"
            :columns="installColumns"
            :pagination="false"
            row-key="id"
            :bordered="false"
          >
            <template #component="{ record }">
              <div class="cell-name">{{ record.component_id }}</div>
              <div class="cell-sub">安装记录 {{ shortId(record.id) }}</div>
            </template>
            <template #facility="{ record }">
              <a-tag v-if="facilityKindOf(record.component_id)" size="small" color="cyan">
                {{ facilityKindOf(record.component_id) }}
              </a-tag>
              <span v-else class="cell-sub">—</span>
            </template>
            <template #environment="{ record }">
              {{ envLabel(record.environment_id) }}
            </template>
            <template #status="{ record }">
              <a-tag :color="statusColor(record.status)" size="small">{{ statusLabel(record.status) }}</a-tag>
            </template>
            <template #version="{ record }">
              <span class="cell-mono">{{ shortDigest(record.content_digest) }}</span>
              <a-tag v-if="record.rollback_from_install_id" size="small" color="purple" class="ml-4">回滚</a-tag>
            </template>
            <template #duration="{ record }">
              <a-popover v-if="record.total_ms" position="top">
                <span class="cell-mono">{{ formatDuration(record.total_ms) }}</span>
                <template #content>
                  <div class="phase-list">
                    <div v-for="p in phaseRows(record.phase_ms)" :key="p.key" class="phase-row">
                      <span>{{ p.label }}</span>
                      <span class="cell-mono">{{ formatDuration(p.ms) }}</span>
                    </div>
                    <div v-if="!phaseRows(record.phase_ms).length" class="cell-sub">无分解数据</div>
                  </div>
                </template>
              </a-popover>
              <span v-else class="cell-sub">-</span>
            </template>
            <template #drift="{ record }">
              <a-tag v-if="record.drift?.drifted" color="orange" size="small">落后于平台</a-tag>
              <a-tag v-else-if="record.content_digest" color="green" size="small">与平台一致</a-tag>
              <a-tag v-else size="small" color="gray">无摘要</a-tag>
            </template>
            <template #actions="{ record }">
              <div class="actions-cell">
                <PermAction code="mdeploy.deploy:write">
                  <template #default="{ disabled }">
                    <a-button type="text" size="small" :disabled="disabled" @click="reinstall(record)">
                      <template #icon><icon-refresh /></template>
                      重新安装
                    </a-button>
                  </template>
                </PermAction>
                <a-button type="text" size="small" @click="openHistory(record)">
                  <template #icon><icon-history /></template>
                  版本历史
                </a-button>
              </div>
            </template>
            <template #empty>
              <a-empty description="还没有安装任何系统组件" />
            </template>
          </a-table>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            :total="pagination.total"
            :current="pagination.page"
            :page-size="pagination.pageSize"
            show-total
            @change="onPageChange"
          />
        </div>
      </div>
    </div>

    <!-- 安装 / 升级 -->
    <a-modal
      v-model:visible="installVisible"
      :title="`安装 ${installComponent?.name || installComponent?.id || ''}`"
      :width="760"
      :ok-loading="submitting"
      :mask-closable="false"
      :ok-text="submitting ? `安装中… 已用 ${elapsedText}` : '开始安装'"
      @ok="submitInstall"
    >
      <a-alert type="normal" class="mb-12">
        安装会创建部署单元与应用配置并等待就绪（可能需要几分钟）；重复安装即升级，内容变化会被平台识别。
      </a-alert>
      <a-form :model="installForm" layout="vertical">
        <a-form-item label="部署环境" required>
          <EnvSelectField v-model="installForm.environment_id" placeholder="选择部署环境" />
        </a-form-item>
        <a-form-item
          label="平台空间"
          required
          help="安装记录归属的平台空间 code（通常 system）。注意与下面「命名空间」参数不同——那个是组件实际装进哪个 k8s 命名空间"
        >
          <a-input v-model="installForm.namespace" placeholder="system" />
        </a-form-item>
        <a-alert v-if="lastInitSteps.length" type="normal" class="mb-12">
        <template #title>上次安装的初始化步骤</template>
        <div v-for="it in lastInitSteps" :key="it.name" class="phase-row">
          <span>
            {{ it.name }}
            <a-tag size="small" :color="it.skipped ? 'gray' : 'green'">
              {{ it.skipped ? '已跳过' : '已执行' }}
            </a-tag>
            <span v-if="it.persisted && it.persisted.length" class="cell-sub">
              产物已落密钥：{{ it.persisted.join('、') }}
            </span>
          </span>
          <span class="cell-sub">{{ it.reason }}</span>
        </div>
      </a-alert>

      <a-alert v-if="hasExposureParam" type="warning" class="mb-12">
          <template #title>关于「平台怎么到达组件」</template>
          <div class="hint-line">· cluster_ip：平台也跑在同一集群内才可用</div>
          <div class="hint-line">· node_port：需要平台能访问节点 IP（本机 Docker Desktop 可用）</div>
          <div class="hint-line">· load_balancer：需要集群有 LB（生产形态）</div>
          <div class="hint-line">
            · port_forward：<b>平台托管端口转发（本机首选，推荐）</b> —— 平台自动建立并维护隧道，
            重装/重启后自动重建；注意 local_*_port 不能与其它设施已登记的本机地址冲突
          </div>
        </a-alert>
        <a-divider>组件参数（由平台目录声明，界面按声明渲染）</a-divider>
        <a-form-item
          v-for="p in installParams"
          :key="p.name"
          :label="p.display_name || p.name"
          :help="p.description"
          :required="p.required"
        >
          <a-select
            v-if="p.options && p.options.length"
            v-model="installForm.params[p.name]"
            :placeholder="p.default || '请选择'"
            allow-clear
          >
            <a-option v-for="opt in p.options" :key="opt" :value="opt">{{ opt }}</a-option>
          </a-select>
          <a-input
            v-else
            v-model="installForm.params[p.name]"
            :placeholder="p.default || (p.required ? '必填' : '')"
          />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 版本历史 / 回滚 -->
    <a-drawer
      v-model:visible="historyVisible"
      :title="`${historyTarget?.component_id || ''} 版本历史`"
      :width="640"
      unmount-on-close
    >
      <a-alert type="normal" class="mb-12">
        回滚会用**当时的安装快照**重新物化，因此即使平台目录已经变化，也能装回当时的内容。
      </a-alert>
      <a-table :data="historyRecords" :columns="historyColumns" :pagination="false" row-key="id">
        <template #version="{ record }">
          <span class="cell-mono">{{ shortDigest(record.content_digest) }}</span>
        </template>
        <template #status="{ record }">
          <a-tag :color="statusColor(record.status)" size="small">{{ statusLabel(record.status) }}</a-tag>
        </template>
        <template #actions="{ record }">
          <PermAction code="mdeploy.deploy:write">
            <template #default="{ disabled }">
              <a-button
                type="text"
                size="small"
                :disabled="disabled || record.status !== 'success' || !record.content_digest"
                @click="confirmRollback(record)"
              >
                回滚到此版本
              </a-button>
            </template>
          </PermAction>
        </template>
      </a-table>
    </a-drawer>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconHistory, IconPlus, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EnvSelectField from '@/components/EnvSelectField.vue'
import PermAction from '@/components/PermAction.vue'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const submitting = ref(false)
const catalog = ref([])
const installs = ref([])
const driftFindings = ref([])
const envNameMap = ref(new Map())

const installVisible = ref(false)
const installComponent = ref(null)
const installForm = reactive({ environment_id: '', namespace: 'system', params: {} })

const historyVisible = ref(false)
const historyTarget = ref(null)

const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const environmentId = computed({
  get: () => String(route.query.environment_id || ''),
  set: (value) => {
    const query = { ...route.query }
    if (value) query.environment_id = value
    else delete query.environment_id
    router.replace({ query })
  },
})

const catalogColumns = [
  { title: '组件', slotName: 'name', width: 240 },
  { title: '说明', slotName: 'description' },
  { title: '部署步骤', slotName: 'steps', width: 220 },
  { title: '操作', slotName: 'actions', width: 120, align: 'center' },
]

const installColumns = [
  { title: '组件', slotName: 'component', width: 220 },
  { title: '设施类型', slotName: 'facility', width: 130 },
  { title: '空间', dataIndex: 'namespace', width: 110 },
  { title: '环境', slotName: 'environment', width: 160 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '版本', slotName: 'version', width: 160 },
  { title: '与平台', slotName: 'drift', width: 120 },
  { title: '耗时', slotName: 'duration', width: 110 },
  { title: '操作', slotName: 'actions', width: 220, align: 'center' },
]

const historyColumns = [
  { title: '时间', dataIndex: 'create_at', width: 180 },
  { title: '版本', slotName: 'version', width: 140 },
  { title: '状态', slotName: 'status', width: 90 },
  { title: '操作', slotName: 'actions', width: 130, align: 'center' },
]

const installParams = computed(() => installComponent.value?.params || [])

// 设施类型来自组件目录（按 component_id join），不需要后端在安装记录里再存一份
const facilityKindOf = (componentId) =>
  catalog.value.find((c) => c.id === componentId)?.facility_kind || ''

// 上次安装的初始化步骤结果（Vault 的 init/unseal 这类）
const lastInitSteps = ref([])

// ---- 安装耗时 ----
// 安装是分钟级操作，界面不能只转圈：给出已用时长，装完给出阶段分解。
const installElapsedMs = ref(0)
let installTimer = null

const elapsedText = computed(() => formatDuration(installElapsedMs.value))

const formatDuration = (ms) => {
  const v = Number(ms || 0)
  if (!v) return '-'
  if (v < 1000) return `${v} ms`
  if (v < 60_000) return `${(v / 1000).toFixed(1)} s`
  const m = Math.floor(v / 60_000)
  const s = Math.round((v % 60_000) / 1000)
  return `${m}m${s}s`
}

// 阶段键 → 中文名（后端给的是 prepare / deploy:<unit> / ready:<unit> / ... 这类稳定键）
const PHASE_LABELS = {
  prepare: '物化与落记录',
  ensure_namespace: '确保命名空间',
  port_forward: '受管端口转发',
  register: '设施登记',
}
const phaseLabel = (key) => {
  if (PHASE_LABELS[key]) return PHASE_LABELS[key]
  if (key.startsWith('deploy:')) return `下发 ${key.slice(7)}`
  if (key.startsWith('ready:')) return `就绪门禁 ${key.slice(6)}`
  return key
}
const phaseRows = (phaseMs) =>
  Object.entries(phaseMs || {})
    .map(([key, ms]) => ({ key, label: phaseLabel(key), ms }))
    .sort((a, b) => b.ms - a.ms)

const startInstallTimer = () => {
  stopInstallTimer()
  const startedAt = Date.now()
  installElapsedMs.value = 0
  installTimer = setInterval(() => {
    installElapsedMs.value = Date.now() - startedAt
  }, 200)
}
const stopInstallTimer = () => {
  if (installTimer) {
    clearInterval(installTimer)
    installTimer = null
  }
}
const hasExposureParam = computed(() =>
  installParams.value.some((p) => p.name === 'exposure_mode'),
)

const targetKey = (r) => `${r.component_id}|${r.namespace}|${r.environment_id}`

// 列表接口返回的是**全部历史记录**；主列表只展示每个目标的最新一次，
// 历史版本在抽屉里看（否则同一组件会重复出现很多行）。
const latestInstalls = computed(() => {
  const best = new Map()
  for (const r of installs.value) {
    const key = targetKey(r)
    const cur = best.get(key)
    if (!cur) {
      best.set(key, r)
      continue
    }
    const a = new Date(r.create_at || 0).getTime()
    const b = new Date(cur.create_at || 0).getTime()
    if (a > b || (a === b && String(r.id) > String(cur.id))) best.set(key, r)
  }
  return Array.from(best.values())
})

const historyRecords = computed(() => {
  const t = historyTarget.value
  if (!t) return []
  return installs.value
    .filter((r) => targetKey(r) === targetKey(t))
    .slice()
    .sort((a, b) => new Date(b.create_at || 0) - new Date(a.create_at || 0))
})

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')
const shortDigest = (d) => (d ? String(d).slice(0, 12) : '-')
const envLabel = (id) => envNameMap.value.get(id) || shortId(id)

const STATUS_LABELS = { success: '成功', failed: '失败', running: '进行中' }
const statusLabel = (s) => STATUS_LABELS[s] || s || '-'
const statusColor = (s) => ({ success: 'green', failed: 'red', running: 'arcoblue' }[s] || 'gray')

const loadEnvNames = async () => {
  try {
    const resp = await API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 })
    const map = new Map()
    for (const item of resp?.items || []) {
      map.set(item.id, item.display_name || item.name || item.id)
    }
    envNameMap.value = map
  } catch {
    /* ignore */
  }
}

const loadCatalog = async () => {
  try {
    const resp = await API.mdeploy.SystemComponentCatalog()
    catalog.value = resp?.items || []
  } catch {
    catalog.value = []
  }
}

const loadInstalls = async () => {
  try {
    const params = { page_size: pagination.pageSize, page_number: pagination.page }
    if (environmentId.value) params.environment_id = environmentId.value
    const resp = await API.mdeploy.SystemComponentInstalls(params)
    installs.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch {
    installs.value = []
    pagination.total = 0
  }
}

const loadDrift = async () => {
  try {
    const resp = await API.mdeploy.SystemComponentDrift()
    driftFindings.value = resp?.items || []
  } catch {
    driftFindings.value = []
  }
}

const reloadAll = async () => {
  loading.value = true
  try {
    await Promise.all([loadCatalog(), loadInstalls(), loadDrift(), loadEnvNames()])
  } finally {
    loading.value = false
  }
}

const onPageChange = (page) => {
  pagination.page = page
  loadInstalls()
}

const openInstall = (component) => {
  installComponent.value = component
  installForm.environment_id = environmentId.value || ''
  installForm.namespace = 'system'
  const params = {}
  for (const p of component?.params || []) {
    params[p.name] = p.default || ''
  }
  installForm.params = params
  installVisible.value = true
}

// 重新安装 = 用同一组件再装一次（平台按内容差异刷新，等价于升级）
const reinstall = (record) => {
  const component = catalog.value.find((c) => c.id === record.component_id)
  if (!component) {
    Message.warning('组件目录里没有找到该组件')
    return
  }
  openInstall(component)
  installForm.environment_id = record.environment_id
  installForm.namespace = record.namespace
  // 用上次的参数快照预填，避免重新填一遍（也避免装出不一样的内容）
  installForm.params = { ...record.params }
}

const submitInstall = async () => {
  if (!installForm.environment_id) {
    Message.warning('请选择部署环境')
    return
  }
  if (!installForm.namespace) {
    Message.warning('请填写平台空间')
    return
  }
  for (const p of installParams.value) {
    if (p.required && !String(installForm.params[p.name] || '').trim()) {
      Message.warning(`参数 ${p.display_name || p.name} 必填`)
      return
    }
  }
  submitting.value = true
  startInstallTimer()
  try {
    const res = await API.mdeploy.InstallSystemComponent(installComponent.value.id, {
      namespace: installForm.namespace,
      environment_id: installForm.environment_id,
      params: installForm.params,
    })
    const unready = (res?.steps || []).filter((s) => !s.ready)
    if (unready.length) {
      Message.warning(`安装完成但有 ${unready.length} 个步骤未就绪：${unready[0].message || ''}`)
    } else if (res?.registered === false && res?.register_message) {
      Message.warning(`已安装，但设施登记未完成：${res.register_message}`)
    } else {
      Message.success(`安装完成（${formatDuration(res?.total_ms)}）`)
    }
    installVisible.value = false
    await reloadAll()
  } catch (err) {
    // 长耗时接口：后端仍在执行，这里只如实提示
    Message.error(err?.message || '安装失败')
    lastInitSteps.value = res?.init_steps || []
  } finally {
    submitting.value = false
    stopInstallTimer()
  }
}

const openHistory = (record) => {
  historyTarget.value = record
  historyVisible.value = true
}

const goRollbackByTarget = (finding) => {
  const target = installs.value.find(
    (r) => r.component_id === finding.component_id && r.namespace === finding.namespace,
  )
  if (target) openHistory(target)
}

const confirmRollback = (record) => {
  Modal.confirm({
    title: '确认回滚',
    content: `将把 ${record.component_id} 回滚到版本 ${shortDigest(record.content_digest)}（${record.create_at}）。回滚会产生新的安装记录。`,
    okText: '回滚',
    onOk: async () => {
      submitting.value = true
      startInstallTimer()
      try {
        const res = await API.mdeploy.RollbackSystemComponent(record.id)
        const unready = (res?.steps || []).filter((s) => !s.ready)
        if (unready.length) {
          Message.warning('回滚完成但有步骤未就绪，请查看安装记录')
        } else {
          Message.success('回滚完成')
        }
        historyVisible.value = false
        await reloadAll()
      } catch (err) {
        Message.error(err?.message || '回滚失败')
      } finally {
        submitting.value = false
        stopInstallTimer()
      }
    },
  })
}

watch(environmentId, () => {
  pagination.page = 1
  loadInstalls()
})

onMounted(reloadAll)
</script>

<style scoped>
.drift-alert {
  margin-bottom: 12px;
}
.drift-item {
  font-size: 12px;
  line-height: 20px;
}
.panel-title {
  font-weight: 600;
  margin-bottom: 8px;
}
.list-panel + .list-panel {
  margin-top: 16px;
}
.cell-name {
  font-weight: 500;
}
.cell-sub {
  color: var(--color-text-3);
  font-size: 12px;
}
.cell-desc {
  color: var(--color-text-2);
  font-size: 12px;
}
.cell-mono {
  font-family: var(--font-mono, monospace);
}
.ml-4 {
  margin-left: 4px;
}
.phase-list {
  min-width: 200px;
}
.phase-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  font-size: 12px;
  line-height: 20px;
}
.hint-line {
  font-size: 12px;
  line-height: 18px;
}
.mb-12 {
  margin-bottom: 12px;
}
.env-filter {
  min-width: 220px;
}
.actions-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
}
</style>

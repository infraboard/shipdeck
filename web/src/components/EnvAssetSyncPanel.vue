<template>
  <div class="sync-panel">
    <!-- 概念与流程 -->
    <section class="sync-concept">
      <div class="sync-concept-main">
        <div class="sync-concept-head">
          <h3 class="sync-concept-title">资产同步</h3>
          <span class="sync-concept-badge">通道 + 同步 Job</span>
        </div>
        <p class="sync-concept-desc">
          选择本环境同步通道（云账号密钥 / Kubernetes 设施），对接
          <strong>系统空间</strong>
          中带
          <code>purpose=resource_sync</code>
          标签的 Job，由 Agent 拉云并 Upsert 到本环境资源清单。
        </p>
        <ol class="sync-flow" aria-label="同步流程">
          <li class="sync-flow-step">
            <span class="sync-flow-index">1</span>
            <div class="sync-flow-body">
              <strong>登记同步通道</strong>
              <span>云账号密钥 / Kubernetes 设施</span>
            </div>
          </li>
          <li class="sync-flow-arrow" aria-hidden="true" />
          <li class="sync-flow-step">
            <span class="sync-flow-index">2</span>
            <div class="sync-flow-body">
              <strong>对接同步 Job</strong>
              <span>按厂商 / 产品匹配已发布 Job</span>
            </div>
          </li>
          <li class="sync-flow-arrow" aria-hidden="true" />
          <li class="sync-flow-step">
            <span class="sync-flow-index">3</span>
            <div class="sync-flow-body">
              <strong>落入资源清单</strong>
              <span>主机 / 库 / Workload…</span>
            </div>
          </li>
        </ol>
      </div>
      <div class="sync-concept-actions">
        <a-button v-if="!cloudAccountLinked" @click="goCloudAccountSecrets">
          关联云账号密钥
        </a-button>
        <a-button @click="goFacilities">
          <template #icon><icon-apps /></template>
          管理 K8s 设施
        </a-button>
        <a-button @click="goJobList">
          管理同步 Job
        </a-button>
      </div>
    </section>

    <!-- 同步源 = 云账号 + Kubernetes 设施 -->
    <section class="sync-section">
      <div class="sync-section-head">
        <div>
          <h4 class="sync-section-title">同步源（通道）</h4>
          <p class="sync-section-sub">
            云资源经「云账号密钥」+ 资源同步 Job；集群内对象经 Kubernetes 设施（Job 就绪后可用）
          </p>
        </div>
        <a-button type="text" :loading="loading" @click="reloadAll">
          <template #icon><icon-refresh /></template>
          刷新通道
        </a-button>
      </div>

      <a-spin :loading="loading" class="sync-spin">
        <div v-if="!loading && !channels.length" class="sync-channel-empty">
          <p>当前环境还没有可用于同步的通道。</p>
          <div class="sync-channel-empty-actions">
            <a-button
              v-if="!cloudAccountLinked"
              type="primary"
              @click="goCloudAccountSecrets"
            >
              去运行平台关联云账号密钥
            </a-button>
            <a-button @click="goFacilities">去登记 K8s 设施</a-button>
          </div>
        </div>

        <div v-else class="sync-channel-grid">
          <article
            v-for="ch in channels"
            :key="ch.key"
            class="sync-channel-card"
            :class="{ 'is-disabled': ch.enabled === false }"
          >
            <header class="sync-channel-head">
              <div class="sync-channel-identity">
                <span class="sync-channel-kind">{{ ch.kindLabel }}</span>
                <h5 class="sync-channel-name">{{ ch.name }}</h5>
              </div>
              <div class="sync-channel-tags">
                <a-tag v-if="ch.pool" size="small" color="arcoblue">池 {{ ch.pool }}</a-tag>
                <a-tag
                  size="small"
                  :color="ch.enabled === false ? 'gray' : 'green'"
                >
                  {{ ch.enabled === false ? '已禁用' : '可用' }}
                </a-tag>
              </div>
            </header>

            <p class="sync-channel-endpoint">
              {{ ch.endpoint }}
            </p>
            <p class="sync-channel-secret">
              <template v-if="ch.source === 'secret'">
                安全等级 {{ ch.securityLevelLabel }}
                <template v-if="ch.provider"> · {{ ch.provider }}</template>
              </template>
              <template v-else>
                凭证
                {{ ch.credential_secret_id ? '已关联密钥' : '未配置（无法同步）' }}
              </template>
            </p>

            <div class="sync-channel-yield">
              <span class="sync-channel-yield-label">
                {{ ch.jobs?.length ? '对接同步 Job' : '将同步为资源' }}
              </span>
              <div class="sync-channel-yield-tags">
                <template v-if="ch.jobs?.length">
                  <span
                    v-for="j in ch.jobs"
                    :key="j.id"
                    class="sync-yield-tag"
                    :title="j.name"
                  >
                    {{ j.display_name || j.name }}
                    <span v-if="j.status !== 'published'" class="yield-draft">草案</span>
                  </span>
                </template>
                <template v-else>
                  <span
                    v-for="y in ch.yields"
                    :key="y"
                    class="sync-yield-tag"
                  >
                    {{ y }}
                  </span>
                </template>
              </div>
              <p v-if="ch.source === 'secret' && !ch.jobs?.length" class="sync-job-hint">
                系统空间未匹配到
                <code>purpose=resource_sync</code>
                Job；请在系统空间导入插件 Job 并打上对应 vendor / category 标签。
              </p>
              <p v-else-if="ch.source === 'facility' && !ch.jobs?.length" class="sync-job-hint">
                暂无 Kubernetes 资源同步 Job。
              </p>
            </div>

            <footer class="sync-channel-foot">
              <a-button
                type="primary"
                size="small"
                :disabled="!canOpenSync(ch)"
                @click="openSyncModal(ch)"
              >
                同步资源
              </a-button>
            </footer>
          </article>
        </div>
      </a-spin>
    </section>

    <!-- 同步任务执行列表（按标签查询） -->
    <section class="sync-section">
      <div class="sync-section-head">
        <div>
          <h4 class="sync-section-title">同步任务</h4>
          <p class="sync-section-sub">
            CMDB 对接系统空间 Job 后的执行记录（标签 source=asset_sync）
          </p>
        </div>
        <div class="sync-section-tools">
          <a-button type="text" @click="goResourceList">
            资源检索
          </a-button>
          <a-button type="text" :loading="taskLoading" @click="loadSyncTasks">
            <template #icon><icon-refresh /></template>
            刷新进度
          </a-button>
        </div>
      </div>
      <a-spin :loading="taskLoading" class="sync-spin">
        <div v-if="!taskLoading && !syncTasks.length" class="sync-channel-empty">
          <p>暂无同步任务。选择通道并「同步资源」后，进度会出现在这里。</p>
        </div>
        <div v-else-if="syncTasks.length" class="sync-resource-table">
          <a-table
            :columns="taskColumns"
            :data="syncTasks"
            :pagination="false"
            row-key="id"
            :bordered="false"
          >
            <template #job="{ record }">
              <code>{{ record.ref_job_name || record.label?.job || '-' }}</code>
            </template>
            <template #status="{ record }">
              <a-badge
                :status="syncTaskBadge(record.status)"
                :text="record.status || '-'"
              />
            </template>
            <template #channel="{ record }">
              <span class="muted-inline">{{ record.label?.channel || '-' }}</span>
            </template>
            <template #time="{ record }">
              {{ formatSyncTime(record.create_at) }}
            </template>
            <template #actions="{ record }">
              <a-button type="text" size="small" @click="goTaskDetail(record)">
                查看
              </a-button>
            </template>
          </a-table>
        </div>
      </a-spin>
    </section>

    <a-modal
      v-model:visible="syncModalVisible"
      title="同步资源"
      :ok-loading="syncSubmitting"
      ok-text="开始同步"
      unmount-on-close
      width="560px"
      @ok="submitSync"
      @cancel="closeSyncModal"
    >
      <p v-if="syncChannel" class="sync-modal-lead">
        通道
        <strong>{{ syncChannel.name }}</strong>
        → 环境
        <code>{{ envDetail?.name || '-' }}</code>
        ，将提交资源同步 Job 到 Agent 执行。
      </p>
      <a-form :model="syncForm" layout="vertical">
        <a-form-item label="同步 Job" required>
          <a-checkbox-group v-model="syncForm.jobIds" direction="vertical" class="sync-job-checks">
            <a-checkbox
              v-for="j in syncChannelJobs"
              :key="j.id || j.name"
              :value="j.name"
            >
              {{ j.display_name || j.name }}
              <span class="sync-job-meta">
                {{ j.vendor || j.labels?.vendor || '-' }}/{{ j.category || j.labels?.category || '-' }}
                · {{ j.status === 'published' ? '已发布' : '草案' }}
              </span>
            </a-checkbox>
          </a-checkbox-group>
          <template #extra>
            仅展示系统空间中与当前通道匹配、且带
            <code>purpose=resource_sync</code>
            的 Job
          </template>
        </a-form-item>

        <a-form-item label="同步 Region" required>
          <a-select
            v-model="syncForm.region"
            placeholder="从环境资源地域列表中选择"
            allow-search
            :options="syncRegionOptions"
          />
          <template #extra>
            <template v-if="syncRegionOptions.length">
              来自环境「资源地域列表」；腾讯云轻量请用
              <code>ap-shanghai</code>
              等形式
            </template>
            <template v-else>
              环境尚未配置资源地域，请先
              <a class="primary-link" href="javascript:;" @click.prevent="goEditEnvRegions">
                编辑环境
              </a>
              录入
            </template>
          </template>
        </a-form-item>

        <a-form-item label="Agent 环境 (env_name)" required>
          <div class="agent-env-row">
            <a-select
              v-model="syncForm.envName"
              placeholder="选择 Agent 标签环境"
              allow-search
              :loading="agentLoading"
              :options="agentOptions"
            />
            <a-button :loading="agentLoading" @click="loadAgents({ preserveSelection: true })">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
          </div>
          <template #extra>
            调度时按 agent_lable.env_name 匹配在线 Agent
          </template>
        </a-form-item>

        <a-form-item label="仅演练 (dry_run)">
          <a-switch v-model="syncForm.dryRun" />
          <template #extra>
            开启后 Job 只拉云映射，不调用 Upsert
          </template>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconApps, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { facilityKindLabel } from '@/utils/facility'
import { SYSTEM_NS_CODE } from '@/utils/namespace'
import {
  jobMatchesSyncChannel,
  preferPublishedJobs,
  syncJobYieldLabel,
} from '@/utils/resourceSync'
import { secretKindLabel, secretSecurityLevelLabel } from '@/utils/secret'

const props = defineProps({
  environmentId: { type: String, required: true },
})

const emit = defineEmits(['goto-facilities'])
const router = useRouter()

const CLOUD_YIELDS_FALLBACK = ['EC2 / 主机', 'RDS / 数据库', '负载均衡', '云 SaaS']
const K8S_YIELDS_FALLBACK = ['Namespace', 'Node', 'Workload', 'Service']

const loading = ref(false)
const taskLoading = ref(false)
const agentLoading = ref(false)
const syncSubmitting = ref(false)
const channels = ref([])
const syncJobs = ref([])
const syncTasks = ref([])
const envDetail = ref(null)
const cloudAccountLinked = ref(false)
const agentOptions = ref([])
const syncModalVisible = ref(false)
const syncChannel = ref(null)
const syncForm = reactive({
  jobIds: [],
  region: '',
  envName: '',
  dryRun: false,
})

const syncRegionOptions = computed(() => {
  const d = envDetail.value
  if (!d) return []
  const out = []
  const seen = new Set()
  const push = (v) => {
    const s = String(v || '').trim()
    if (!s || seen.has(s)) return
    seen.add(s)
    out.push({ value: s, label: s })
  }
  ;(Array.isArray(d.resource_regions) ? d.resource_regions : []).forEach(push)
  push(d.region)
  return out
})

const taskColumns = [
  { title: 'Job', slotName: 'job', width: 180 },
  { title: '状态', slotName: 'status', width: 120 },
  { title: '通道', slotName: 'channel', width: 200 },
  { title: '创建时间', slotName: 'time', width: 170 },
  { title: '操作', slotName: 'actions', width: 80 },
]

const syncChannelJobs = computed(() => syncChannel.value?.jobs || [])

const facilityEndpoint = (ch) => {
  if (!ch) return '—'
  if (ch.address) return ch.address
  if (ch.host) return ch.port ? `${ch.host}:${ch.port}` : ch.host
  return '未配置接入地址'
}

const canOpenSync = (ch) => {
  if (!ch || ch.enabled === false) return false
  if (!ch.jobs?.length) return false
  if (ch.source === 'secret') return true
  return !!ch.credential_secret_id
}

const loadSyncJobs = async () => {
  if (!props.environmentId) {
    syncJobs.value = []
    return
  }
  try {
    const resp = await API.cmdb.ListAssetSyncJobs(props.environmentId)
    syncJobs.value = (resp?.items || []).map((j) => ({
      ...j,
      labels: {
        purpose: 'resource_sync',
        vendor: j.vendor,
        category: j.category,
        plugin: j.plugin,
        ...(j.labels || {}),
      },
    }))
  } catch {
    syncJobs.value = []
  }
}

const attachJobsToChannel = (channel, env) => {
  const matched = preferPublishedJobs(
    syncJobs.value.filter((j) => jobMatchesSyncChannel(j, channel, env)),
  )
  const yields = matched.length
    ? matched.map((j) => j.yield_label || syncJobYieldLabel(j))
    : channel.source === 'facility'
      ? K8S_YIELDS_FALLBACK
      : CLOUD_YIELDS_FALLBACK
  return { ...channel, jobs: matched, yields }
}

const loadChannels = async () => {
  if (!props.environmentId) return
  loading.value = true
  try {
    const [env, facResp, secretResp] = await Promise.all([
      API.cmdb.EnvironmentDetail(props.environmentId),
      API.cmdb.FacilityList({
        environment_id: props.environmentId,
        page_size: 200,
        page_number: 1,
      }),
      API.flow.SecretList({
        page_size: 200,
        page_number: 1,
        namespace: SYSTEM_NS_CODE,
        label_kind: 'cloud_account',
        domain: 'ops',
      }),
    ])
    envDetail.value = env || null
    const linkedId = env?.cloud_account_secret_id || ''
    cloudAccountLinked.value = !!linkedId
    const secrets = secretResp?.items || []
    const accounts = secrets.map((s) => {
      const provider = String(
        s.metadata?.provider || s.secret_label?.provider || s.secret_label?.vendor || '',
      ).trim()
          return attachJobsToChannel(
        {
          key: `secret:${s.id}`,
          source: 'secret',
          name: s.secret_name,
          kindLabel: secretKindLabel('cloud_account'),
          pool: '',
          enabled: s.secret_status?.status !== 'inactive',
          credential_secret_id: s.id,
          provider,
          metadata: s.metadata || {},
          endpoint:
            (linkedId === s.id ? `本环境已关联 · ${env?.account_id || ''}` : s.secret_desc) ||
            s.metadata?.account_id ||
            '云账号密钥',
          securityLevelLabel: secretSecurityLevelLabel(s.security_level),
          preferred: linkedId === s.id,
        },
        env,
      )
    })
    accounts.sort((a, b) => Number(b.preferred) - Number(a.preferred))
    const k8s = (facResp?.items || [])
      .filter((i) => i.kind === 'kubernetes')
      .map((i) =>
        attachJobsToChannel(
          {
            key: `facility:${i.id}`,
            source: 'facility',
            name: i.name,
            kindLabel: facilityKindLabel(i.kind),
            pool: i.pool,
            enabled: i.enabled,
            credential_secret_id: i.credential_secret_id,
            provider: '',
            endpoint: facilityEndpoint(i),
            securityLevelLabel: '',
            preferred: false,
          },
          env,
        ),
      )
    channels.value = [...accounts, ...k8s]
  } catch {
    channels.value = []
    cloudAccountLinked.value = false
    envDetail.value = null
  } finally {
    loading.value = false
  }
}

const loadAgents = async ({ preserveSelection = false } = {}) => {
  try {
    agentLoading.value = true
    const prev = String(syncForm.envName || '').trim()
    const resp = await API.flow.AgentList({ page_size: 100, page_number: 1 })
    const items = resp?.items || []
    const options = []
    const seen = new Set()
    const missingEnv = []
    items.forEach((agent) => {
      const env = String(agent?.label?.env || agent?.label?.env_name || '').trim()
      if (!env) {
        if (agent?.name) missingEnv.push(agent.name)
        return
      }
      if (seen.has(env)) return
      seen.add(env)
      const online = String(agent.status || '').toUpperCase() === 'ONLINE'
      options.push({
        value: env,
        label: `${env}${agent.name ? ` · ${agent.name}` : ''}${online ? '' : '（离线）'}`,
        disabled: !online,
      })
    })
    agentOptions.value = options
    const preferEnv = String(envDetail.value?.name || '').trim()
    const keep = preserveSelection
      ? options.find((item) => item.value === prev && !item.disabled)
      : null
    const matchEnv = options.find((item) => item.value === preferEnv && !item.disabled)
    const firstOnline = options.find((item) => !item.disabled)
    syncForm.envName = keep?.value || matchEnv?.value || firstOnline?.value || ''
    if (!options.length && missingEnv.length) {
      Message.warning(
        `以下 Agent 未配置环境标签(label.env)：${missingEnv.join('、')}`,
      )
    }
  } catch {
    agentOptions.value = []
  } finally {
    agentLoading.value = false
  }
}

const reloadAll = async () => {
  await loadSyncJobs()
  await Promise.all([loadChannels(), loadSyncTasks()])
}

const loadSyncTasks = async () => {
  if (!props.environmentId) return
  taskLoading.value = true
  try {
    const resp = await API.cmdb.AssetSyncTaskList(props.environmentId, {
      page_number: 1,
      page_size: 30,
    })
    syncTasks.value = resp?.items || []
  } catch {
    syncTasks.value = []
  } finally {
    taskLoading.value = false
  }
}

const syncTaskBadge = (status) => {
  const s = String(status || '')
  if (s.includes('成功') || s === 'SUCCESS') return 'success'
  if (s.includes('失败') || s === 'FAILED') return 'danger'
  if (s.includes('运行') || s === 'RUNNING') return 'processing'
  if (s.includes('取消') || s.includes('忽略')) return 'warning'
  return 'default'
}

const formatSyncTime = (t) => {
  if (!t) return '-'
  try {
    return new Date(t).toLocaleString('zh-CN')
  } catch {
    return String(t)
  }
}

const openSyncModal = async (ch) => {
  if (!canOpenSync(ch)) {
    Message.warning('当前通道没有可执行的资源同步 Job')
    return
  }
  syncChannel.value = ch
  const preferred = preferPublishedJobs(ch.jobs)
  syncForm.jobIds = preferred.map((j) => j.name)
  syncForm.dryRun = false
  const regions = syncRegionOptions.value
  const prefer =
    regions.find((o) => o.value === 'ap-shanghai') ||
    regions.find((o) => o.value === String(envDetail.value?.region || '').trim()) ||
    regions[0]
  syncForm.region = prefer?.value || 'ap-shanghai'
  syncModalVisible.value = true
  await loadAgents()
}

const closeSyncModal = () => {
  syncModalVisible.value = false
  syncChannel.value = null
}

const goEditEnvRegions = () => {
  syncModalVisible.value = false
  router.push({ name: 'EnvEdit', params: { id: props.environmentId } })
}

const submitSync = async () => {
  const ch = syncChannel.value
  if (!ch) {
    Message.error('缺少通道信息')
    return false
  }
  if (!syncForm.jobIds.length) {
    Message.error('请至少选择一个同步 Job')
    return false
  }
  if (!syncForm.envName) {
    Message.error('请选择 Agent 环境')
    return false
  }
  if (!syncForm.region) {
    Message.error('请选择同步 Region（需先在环境中配置资源地域列表）')
    return false
  }

  const jobs = syncChannelJobs.value.filter((j) => syncForm.jobIds.includes(j.name))
  if (!jobs.length) {
    Message.error('所选 Job 无效')
    return false
  }

  const draftJobs = jobs.filter((j) => String(j.status || '').toLowerCase() !== 'published')
  if (draftJobs.length) {
    Message.warning(
      `含草案 Job（${draftJobs.map((j) => j.name).join('、')}），仍将尝试调度`,
    )
  }

  try {
    syncSubmitting.value = true
    const result = await API.cmdb.RunAssetSync(props.environmentId, {
      channel_kind: ch.source === 'facility' ? 'facility' : 'secret',
      channel_id:
        ch.source === 'facility'
          ? String(ch.key || '').replace(/^facility:/, '')
          : ch.credential_secret_id,
      job_names: syncForm.jobIds,
      region: syncForm.region,
      agent_env_name: syncForm.envName,
      dry_run: syncForm.dryRun,
    })
    Message.success(result?.message || '同步任务已提交')
    syncModalVisible.value = false
    await loadSyncTasks()
    const first = result?.tasks?.[0]
    if (first?.id) {
      router.push({ name: 'TaskDetail', params: { id: first.id } })
    }
  } catch (err) {
    Message.error(err?.message || '提交同步失败')
    return false
  } finally {
    syncSubmitting.value = false
  }
  return true
}

const goFacilities = () => emit('goto-facilities')
const goCloudAccountSecrets = () => {
  router.push({
    name: 'EnvEdit',
    params: { id: props.environmentId },
    query: { focus: 'cloud_account_secret' },
  })
}
const goJobList = () =>
  router.push({ name: 'JobList', query: { namespace: SYSTEM_NS_CODE } })
const goTaskDetail = (record) => {
  if (!record?.id) return
  router.push({ name: 'TaskDetail', params: { id: record.id } })
}
const goResourceList = () => {
  router.push({
    name: 'ResourceSearch',
    query: { environment_id: props.environmentId },
  })
}

watch(
  () => props.environmentId,
  () => reloadAll(),
)

onMounted(async () => {
  await reloadAll()
})
</script>

<style scoped>
.sync-panel {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.sync-concept {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  padding: 18px 20px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.sync-concept-main {
  flex: 1;
  min-width: 0;
}

.sync-concept-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.sync-concept-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.sync-concept-badge {
  font-size: 12px;
  color: rgb(var(--primary-6));
  border: 1px solid rgba(var(--primary-6), 0.25);
  background: rgba(var(--primary-6), 0.06);
  padding: 2px 8px;
}

.sync-concept-desc {
  margin: 0 0 16px;
  max-width: 720px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-3);
}

.sync-concept-desc code {
  font-size: 12px;
}

.sync-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: stretch;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}

.sync-flow-step {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 140px;
  max-width: 200px;
  padding: 10px 12px;
  background: var(--color-bg-1);
  border: 1px solid var(--color-border-2);
}

.sync-flow-index {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid rgba(var(--primary-6), 0.35);
  background: rgba(var(--primary-6), 0.06);
  flex-shrink: 0;
}

.sync-flow-body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  color: var(--color-text-3);
}

.sync-flow-body strong {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.sync-flow-arrow {
  width: 20px;
  align-self: center;
  height: 1px;
  background: var(--color-border-3);
  position: relative;
  flex-shrink: 0;
}

.sync-flow-arrow::after {
  content: '';
  position: absolute;
  right: -1px;
  top: -3px;
  border: 4px solid transparent;
  border-left-color: var(--color-border-3);
}

.sync-concept-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.sync-section {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.sync-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.sync-section-title {
  margin: 0 0 4px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.sync-section-sub {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.sync-section-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.sync-spin {
  display: block;
  width: 100%;
}

.sync-resource-table {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  padding: 4px 8px 8px;
}

.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
  font-weight: 500;
}

.primary-link:hover {
  text-decoration: underline;
}

.muted-inline {
  margin-left: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.sync-channel-empty {
  text-align: center;
  padding: 32px 16px;
  border: 1px dashed var(--color-border-2);
  color: var(--color-text-3);
  font-size: 13px;
}

.sync-channel-empty p {
  margin: 0 0 14px;
}

.sync-channel-empty-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.sync-channel-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

.sync-channel-card {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  padding: 14px 16px;
}

.sync-channel-card.is-disabled {
  opacity: 0.65;
}

.sync-channel-head {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.sync-channel-identity {
  min-width: 0;
}

.sync-channel-kind {
  display: inline-block;
  margin-bottom: 4px;
  padding: 1px 6px;
  font-size: 11px;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
  border: 1px solid rgba(var(--primary-6), 0.2);
}

.sync-channel-name {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  word-break: break-all;
}

.sync-channel-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  justify-content: flex-end;
  flex-shrink: 0;
}

.sync-channel-endpoint,
.sync-channel-secret {
  margin: 0 0 6px;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
  word-break: break-all;
}

.sync-channel-yield {
  margin: 8px 0 12px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-1);
}

.sync-channel-yield-label {
  display: block;
  margin-bottom: 6px;
  font-size: 11px;
  color: var(--color-text-3);
}

.sync-channel-yield-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.sync-yield-tag {
  padding: 2px 8px;
  font-size: 12px;
  color: var(--color-text-2);
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.yield-draft {
  margin-left: 4px;
  font-size: 11px;
  color: rgb(var(--orange-6));
}

.sync-job-hint {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.sync-job-hint code {
  font-size: 11px;
}

.sync-channel-foot {
  margin-top: auto;
  display: flex;
  gap: 8px;
}

.sync-modal-lead {
  margin: 0 0 16px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.55;
}

.sync-job-checks {
  width: 100%;
}

.sync-job-meta {
  margin-left: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.agent-env-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}

.agent-env-row :deep(.arco-select) {
  flex: 1;
}

@media (max-width: 768px) {
  .sync-concept {
    flex-direction: column;
  }

  .sync-concept-actions {
    width: 100%;
  }

  .sync-concept-actions :deep(.arco-btn) {
    width: 100%;
  }

  .sync-flow-arrow {
    display: none;
  }
}
</style>

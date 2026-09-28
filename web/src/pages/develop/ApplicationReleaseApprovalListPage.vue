<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">发版准入待办</h1>
          <a-tag color="orangered" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          需要审批才能「去发布」的环境会出现在这里。站内审批可直接通过/驳回；走外部系统的须到外部完成。处理完后回发版单详情继续「去发布」。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="loadList">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-radio-group
            v-model="mineOnly"
            type="button"
            size="small"
            @change="onMineChange"
          >
            <a-radio :value="true">
              <a-tooltip content="只看你具备环境审批角色、需要你处理的准入单。">
                <span>仅我的</span>
              </a-tooltip>
            </a-radio>
            <a-radio :value="false">
              <a-tooltip content="看本空间全部准入单（含他人待办与外部审批通道）。">
                <span>空间全部</span>
              </a-tooltip>
            </a-radio>
          </a-radio-group>
          <a-select
            v-model="filterStatus"
            placeholder="状态"
            allow-clear
            style="width: 160px"
            @change="onSearch"
          >
            <a-option
              v-for="opt in APPLICATION_RELEASE_APPROVAL_STATUS_OPTIONS"
              :key="opt.value"
              :value="opt.value"
              :label="opt.label"
            />
          </a-select>
          <a-button @click="resetFilters">
            <template #icon><icon-refresh /></template>
            重置
          </a-button>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :columns="columns" :data="list" :pagination="false" row-key="id">
              <template #release="{ record }">
                <div class="name-cell">
                  <a
                    class="primary-link"
                    href="javascript:;"
                    @click.prevent="goRelease(record)"
                  >
                    {{ releaseLabel(record) }}
                  </a>
                  <span class="muted-text">{{ shortId(record.application_release_id) }}</span>
                </div>
              </template>
              <template #stage="{ record }">
                {{ envLabel(record.stage_key) }}
              </template>
              <template #status="{ record }">
                <a-space :size="4">
                  <a-tag
                    size="small"
                    :color="applicationReleaseApprovalStatusColor(record.status)"
                  >
                    {{ applicationReleaseApprovalStatusLabel(record.status) }}
                  </a-tag>
                  <a-tag
                    v-if="record.provider && record.provider !== 'builtin'"
                    size="small"
                    color="purple"
                  >
                    {{ applicationReleaseApprovalProviderLabel(record.provider) }}
                  </a-tag>
                </a-space>
              </template>
              <template #create_by="{ record }">
                {{ record.create_by || '-' }}
              </template>
              <template #create_at="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #actions="{ record }">
                <template v-if="record.status === 'pending'">
                  <template v-if="record.provider === 'webhook'">
                    <a-tooltip content="外部 Webhook 通道：请用回调接口决裁，站内不可通过/驳回">
                      <span class="is-muted">外部审批</span>
                    </a-tooltip>
                    <a
                      v-if="webhookHintUrl"
                      class="primary-link"
                      :href="webhookHintUrl"
                      target="_blank"
                      rel="noopener"
                    >
                      去外部
                    </a>
                  </template>
                  <template v-else>
                  <PermAction code="mdeploy.release:write">
                    <template #default="{ disabled }">
                      <a-button
                        type="text"
                        size="small"
                        :disabled="disabled || acting"
                        @click="doAdmit(record)"
                      >
                        <template #icon><icon-check /></template>
                        通过
                      </a-button>
                    </template>
                  </PermAction>
                  <PermAction code="mdeploy.release:write">
                    <template #default="{ disabled }">
                      <a-button
                        type="text"
                        size="small"
                        status="warning"
                        :disabled="disabled || acting"
                        @click="doReject(record)"
                      >
                        <template #icon><icon-close /></template>
                        驳回
                      </a-button>
                    </template>
                  </PermAction>
                  </template>
                </template>
                <span v-else class="is-muted">{{ record.decided_by || '-' }}</span>
              </template>
              <template #empty>
                <a-empty
                  :description="mineOnly ? '暂无需要你处理的准入待办' : '暂无准入待办'"
                />
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            v-model:current="pagination.page"
            :total="pagination.total"
            :page-size="pagination.pageSize"
            show-total
            show-jumper
            @change="onPageChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconCheck, IconClose, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  APPLICATION_RELEASE_APPROVAL_STATUS_OPTIONS,
  applicationReleaseApprovalProviderLabel,
  applicationReleaseApprovalStatusColor,
  applicationReleaseApprovalStatusLabel,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'
import token from '@/stores/token'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const acting = ref(false)
const list = ref([])
const filterStatus = ref('pending')
/** 默认仅我的；URL mine=0 为空间全部 */
const mineOnly = ref(true)
const releaseNameMap = ref(new Map())
const envNameMap = ref(new Map())
const webhookHintUrl = ref('')
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const columns = [
  { title: '发版单', slotName: 'release', width: 220 },
  { title: '阶段环境', slotName: 'stage', width: 160 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '申请人', slotName: 'create_by', width: 120 },
  { title: '申请时间', slotName: 'create_at', width: 170 },
  { title: '操作', slotName: 'actions', width: 160, align: 'center' },
]

const shortId = (id) => (id ? String(id).slice(0, 8) : '-')
const envLabel = (id) => envNameMap.value.get(id) || shortId(id)
const releaseLabel = (record) =>
  releaseNameMap.value.get(record.application_release_id) ||
  shortId(record.application_release_id)

const formatTime = (v) => {
  if (!v) return '-'
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString()
}

const parseMineFromQuery = (q) => {
  const raw = q?.mine
  if (raw === '0' || raw === 'false' || raw === false) return false
  return true
}

const syncMineToUrl = () => {
  const next = { ...route.query }
  if (mineOnly.value) {
    delete next.mine
  } else {
    next.mine = '0'
  }
  const same =
    (route.query.mine || undefined) === (next.mine || undefined)
  if (same) return
  router.replace({ query: next })
}

const loadMaps = async () => {
  try {
    const [envResp, relResp] = await Promise.all([
      API.cmdb.EnvironmentList({ page_size: 500, page_number: 1 }),
      API.mdeploy.ApplicationReleaseList({ page_size: 200, page_number: 1 }),
    ])
    const em = new Map()
    for (const item of envResp?.items || []) {
      em.set(item.id, item.display_name || item.name || item.id)
    }
    envNameMap.value = em
    const rm = new Map()
    for (const item of relResp?.items || []) {
      rm.set(item.id, item.name || shortId(item.id))
    }
    releaseNameMap.value = rm
  } catch {
    /* ignore */
  }
  try {
    const code = String(token.value?.namespace_name || '').trim()
    if (!code) return
    const policy = await API.mdeploy.SpaceReleasePolicyDescribe({ namespace: code })
    webhookHintUrl.value = String(policy?.approval_webhook_hint_url || '').trim()
  } catch {
    webhookHintUrl.value = ''
  }
}

const loadList = async () => {
  loading.value = true
  try {
    const resp = await API.mdeploy.ApplicationReleaseApprovalList({
      page_number: pagination.page,
      page_size: pagination.pageSize,
      status: filterStatus.value ? [filterStatus.value] : undefined,
      mine: mineOnly.value ? true : false,
    })
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const onSearch = () => {
  pagination.page = 1
  loadList()
}

const onMineChange = () => {
  pagination.page = 1
  syncMineToUrl()
  loadList()
}

const resetFilters = () => {
  filterStatus.value = 'pending'
  mineOnly.value = true
  pagination.page = 1
  syncMineToUrl()
  loadList()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goRelease = (record) => {
  if (!record?.application_release_id) return
  router.push({
    name: 'ApplicationReleaseDetail',
    params: { id: record.application_release_id },
  })
}

const doAdmit = async (record) => {
  acting.value = true
  try {
    await API.mdeploy.ApplicationReleaseApprovalAdmit(record.id, {})
    Message.success('已通过准入')
    await loadList()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  } finally {
    acting.value = false
  }
}

const doReject = async (record) => {
  acting.value = true
  try {
    await API.mdeploy.ApplicationReleaseApprovalReject(record.id, {})
    Message.success('已驳回准入')
    await loadList()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  } finally {
    acting.value = false
  }
}

watch(
  () => route.query.mine,
  () => {
    const next = parseMineFromQuery(route.query)
    if (next === mineOnly.value) return
    mineOnly.value = next
    pagination.page = 1
    loadList()
  },
)

onMounted(async () => {
  mineOnly.value = parseMineFromQuery(route.query)
  await Promise.all([ensureApplicationReleaseCatalog(), loadMaps()])
  await loadList()
})
</script>

<style scoped>
.table-spin {
  width: 100%;
}
.is-muted {
  color: var(--color-text-3);
}
</style>

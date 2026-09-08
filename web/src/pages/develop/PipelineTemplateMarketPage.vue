<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">选择流水线模板</h1>
          <a-tag color="arcoblue" size="medium">{{ filteredList.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          挑选已启用的模板（含平台货架），填写运行参数后发起一次流水线运行
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goManage">
          <template #icon><icon-settings /></template>
          管理模板
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索模板名称或描述"
            allow-clear
            class="search-input"
            @search="handleSearch"
            @press-enter="handleSearch"
            @clear="handleSearch"
          />
          <a-space :size="12">
            <a-button @click="resetFilters">
              <template #icon><icon-refresh /></template>
              重置
            </a-button>
          </a-space>
        </div>

        <a-spin :loading="loading" class="market-spin">
          <a-empty v-if="!loading && !filteredList.length" description="暂无已启用的流水线模板">
            <a-button type="primary" @click="goManage">去管理模板</a-button>
          </a-empty>
          <div v-else class="market-grid">
            <article v-for="item in filteredList" :key="item.id" class="market-card">
              <div class="market-card-head">
                <div class="market-card-avatar">
                  {{ (item.name || 'P').slice(0, 1).toUpperCase() }}
                </div>
                <div class="market-card-title-wrap">
                  <h3 class="market-card-title">{{ item.name }}</h3>
                  <p class="market-card-desc">{{ item.description || '暂无描述' }}</p>
                </div>
              </div>
              <div class="market-card-meta">
                <a-tag
                  v-if="isSystemTemplate(item)"
                  size="small"
                  color="purple"
                >
                  平台货架
                </a-tag>
                <a-tag size="small" color="arcoblue">{{ (item.tasks || []).length }} 步骤</a-tag>
                <a-tag v-if="item.catalog && item.catalog !== '*'" size="small">
                  {{ item.catalog }}
                </a-tag>
                <span class="last-run" :class="{ muted: !latestRunMap.get(item.id) }">
                  {{ lastRunLabel(item.id) }}
                </span>
              </div>
              <div class="market-card-actions">
                <a-tooltip v-if="runBlockReason(item)" :content="runBlockReason(item)">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" disabled>
                      <template #icon><icon-play-arrow /></template>
                      {{ isSystemTemplate(item) ? '引用运行' : '运行' }}
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else type="primary" @click="goRun(item)">
                  <template #icon><icon-play-arrow /></template>
                  {{ isSystemTemplate(item) ? '引用运行' : '运行' }}
                </a-button>
                <a-button
                  v-if="latestRunMap.get(item.id)"
                  @click="goLastRun(item.id)"
                >
                  最近运行
                </a-button>
                <a-button @click="goDetail(item)">查看详情</a-button>
              </div>
            </article>
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { IconPlayArrow, IconRefresh, IconSettings } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  formatRelativeRunTime,
  latestRunByTemplate,
} from '@/utils/pipelineCheckpoint'
import { pipelineStatusLabel } from '@/utils/pipelineRun'
import { ensurePipelineTaskCatalog } from '@/utils/pipelineTask'
import { canRunTemplate } from '@/utils/pipelineRunAuth'

const router = useRouter()
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const latestRunMap = ref(new Map())
const statusMap = ref({})
const profile = ref(null)

const runBlockReason = (item) => {
  const auth = canRunTemplate(item, profile.value)
  return auth.ok ? '' : auth.reason
}

const isSystemTemplate = (item) => String(item?.namespace || '').trim() === 'system'

const filteredList = computed(() => {
  const kw = searchKey.value.trim().toLowerCase()
  return (list.value || []).filter((item) => {
    if (item.enabled === false) return false
    if (!kw) return true
    const hay = `${item.name || ''} ${item.description || ''}`.toLowerCase()
    return hay.includes(kw)
  })
})

const lastRunLabel = (templateId) => {
  const run = latestRunMap.value.get(templateId)
  if (!run) return '暂无运行记录'
  const status = pipelineStatusLabel(run.status, statusMap.value)
  return `${formatRelativeRunTime(run.start_at)} · ${status}`
}

const loadList = async () => {
  try {
    loading.value = true
    const [tplResp, runResp] = await Promise.all([
      API.flow.PipelineTemplateList({
        page_size: 200,
        page_number: 1,
        enabled: true,
        include_system: true,
      }),
      API.flow.PipelineTaskList({
        page_size: 300,
        page_number: 1,
        with_template_name: true,
      }),
    ])
    list.value = tplResp?.items || []
    latestRunMap.value = latestRunByTemplate(runResp?.items || [])
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {}

const resetFilters = () => {
  searchKey.value = ''
}

const goManage = () => router.push({ name: 'PipelineManage' })
const goRun = (item) => {
  const q = {}
  if (isSystemTemplate(item)) q.source_namespace = 'system'
  router.push({
    name: 'PipelineRun',
    params: { templateId: item.id },
    query: q,
  })
}
const goDetail = (item) => {
  const q = {}
  if (isSystemTemplate(item)) q.source_namespace = 'system'
  router.push({
    name: 'PipelineTemplateDetail',
    params: { id: item.id },
    query: q,
  })
}
const goLastRun = (templateId) => {
  const run = latestRunMap.value.get(templateId)
  if (!run?.id) return
  router.push({ name: 'PipelineTaskDetail', params: { id: run.id } })
}

onMounted(async () => {
  try {
    profile.value = await API.mcenter.UserProfile()
  } catch {
    profile.value = null
  }
  const cat = await ensurePipelineTaskCatalog()
  statusMap.value = cat.statusMap
  await loadList()
})
</script>

<style scoped>
.market-spin {
  display: block;
  min-height: 280px;
}

.market-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.market-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.market-card-head {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.market-card-avatar {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  background: rgb(var(--primary-1));
  color: rgb(var(--primary-6));
  border: 1px solid var(--color-border-2);
}

.market-card-title-wrap {
  min-width: 0;
  flex: 1;
}

.market-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.market-card-desc {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.market-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}

.last-run {
  font-size: 12px;
  color: var(--color-text-2);
}

.last-run.muted {
  color: var(--color-text-3);
}

.market-card-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: auto;
}

.disabled-btn-wrap {
  display: inline-flex;
}
</style>

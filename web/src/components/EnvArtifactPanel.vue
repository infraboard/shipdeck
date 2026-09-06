<template>
  <div class="art-panel">
    <DetailTabOverviewShell
      title="部署制品"
      subtitle="环境内可发布的镜像/包制品；可钉住关键版本，并按策略清理过期产物"
    >
      <template #actions>
        <a-space wrap>
          <a-select
            v-model="filterStatus"
            placeholder="状态"
            allow-clear
            style="width: 140px"
            @change="onFilterChange"
          >
            <a-option value="available" label="可用" />
            <a-option value="deprecated" label="已弃用" />
            <a-option value="pending" label="待就绪" />
            <a-option value="yanked" label="已下架" />
          </a-select>
          <a-input-search
            v-model="keywords"
            placeholder="搜索 tag / digest / 仓库"
            allow-clear
            style="width: 220px"
            @search="onFilterChange"
            @clear="onFilterChange"
          />
          <a-button @click="goCreate">补录制品</a-button>
          <a-button @click="runGC(true)" :loading="gcLoading">预览清理</a-button>
          <a-popconfirm content="确认按当前环境策略执行清理？" @ok="runGC(false)">
            <a-button :loading="gcLoading">立即清理</a-button>
          </a-popconfirm>
          <a-button @click="goQualityGate">质量门禁</a-button>
          <a-button type="primary" @click="goRetention">清理策略</a-button>
        </a-space>
      </template>
      <template #metrics>
        <DetailTabMetricChip label="制品总数" :value="total" highlight>
          <template #icon><icon-storage /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="本页钉住" :value="pinnedCount">
          <template #icon><icon-pushpin /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="质量已评估" :value="qualityEvaluatedCount">
          <template #icon><icon-safe /></template>
        </DetailTabMetricChip>
        <DetailTabStatusPanel label="当前状态筛选">
          <a-tag v-if="filterStatus" size="small" :color="statusColor(filterStatus)">
            {{ statusLabel(filterStatus) }}
          </a-tag>
          <a-tag v-else size="small" color="gray">全部状态</a-tag>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <a-table
      :data="items"
      :loading="loading"
      :pagination="pagination"
      row-key="id"
      :bordered="false"
      @page-change="onPageChange"
    >
      <template #columns>
        <a-table-column title="名称 / 坐标" :width="260">
          <template #cell="{ record }">
            <a class="name-link" href="javascript:;" @click.prevent="goDetail(record)">
              {{ record.name || '-' }}
            </a>
            <div class="muted mono">{{ record.uri || `${record.repository || ''}:${record.tag || ''}` }}</div>
          </template>
        </a-table-column>
        <a-table-column title="变体" :width="100" data-index="variant" />
        <a-table-column title="架构" :width="120" data-index="platform" />
        <a-table-column title="Tag" :width="120" data-index="tag" />
        <a-table-column title="Digest" :width="160">
          <template #cell="{ record }">
            <span class="mono">{{ shortDigest(record.digest) }}</span>
          </template>
        </a-table-column>
        <a-table-column title="状态" :width="140">
          <template #cell="{ record }">
            <a-tag size="small" :color="statusColor(record.status)">{{ statusLabel(record.status) }}</a-tag>
            <a-tag v-if="record.pinned" size="small" color="orangered" style="margin-left: 4px">钉住</a-tag>
            <a-tag
              v-if="qualityMap[record.id]"
              size="small"
              :color="qualityEvalColor(qualityMap[record.id].result)"
              style="margin-left: 4px"
            >
              {{ qualityEvalLabel(qualityMap[record.id].result) }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="创建时间" :width="170">
          <template #cell="{ record }">{{ formatTime(record.create_at) }}</template>
        </a-table-column>
        <a-table-column title="操作" :width="220" align="center" fixed="right">
          <template #cell="{ record }">
            <div class="art-ops">
              <a-button type="text" @click="togglePin(record)">
                {{ record.pinned ? '取消钉住' : '钉住' }}
              </a-button>
              <a-button
                v-if="record.status === 'available'"
                type="text"
                @click="onDeprecate(record)"
              >
                弃用
              </a-button>
              <a-popconfirm content="确认下架？" @ok="onYank(record)">
                <a-button type="text" status="danger">下架</a-button>
              </a-popconfirm>
            </div>
          </template>
        </a-table-column>
      </template>
    </a-table>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconPushpin, IconSafe, IconStorage } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  loadQualityEvalMap,
  qualityEvalColor,
  qualityEvalLabel,
} from '@/utils/artifact'

const props = defineProps({
  environmentId: { type: String, required: true },
})

const router = useRouter()
const loading = ref(false)
const gcLoading = ref(false)
const items = ref([])
const qualityMap = ref({})
const total = ref(0)
const pageNumber = ref(1)
const pageSize = ref(20)
const filterStatus = ref('available')
const keywords = ref('')

const pagination = computed(() => ({
  current: pageNumber.value,
  pageSize: pageSize.value,
  total: total.value,
  showTotal: true,
}))

const pinnedCount = computed(() => items.value.filter((x) => x.pinned).length)
const qualityEvaluatedCount = computed(() => Object.keys(qualityMap.value || {}).length)

const statusLabel = (s) =>
  ({ available: '可用', deprecated: '已弃用', pending: '待就绪', yanked: '已下架' }[s] || s)
const statusColor = (s) =>
  ({ available: 'green', deprecated: 'orange', pending: 'gray', yanked: 'red' }[s] || 'gray')

function shortDigest(d) {
  if (!d) return '-'
  const x = String(d).replace(/^sha256:/, '')
  return x.length > 12 ? `${x.slice(0, 12)}…` : x
}

function formatTime(t) {
  if (!t) return '-'
  try {
    return new Date(t).toLocaleString()
  } catch {
    return t
  }
}

function onFilterChange() {
  pageNumber.value = 1
  reload()
}

async function reload() {
  if (!props.environmentId) return
  loading.value = true
  try {
    const params = {
      environment_id: props.environmentId,
      page_number: pageNumber.value,
      page_size: pageSize.value,
    }
    if (filterStatus.value) params.status = filterStatus.value
    if (keywords.value?.trim()) params.keywords = keywords.value.trim()
    const data = await API.flow.ArtifactList(params)
    items.value = data?.items || []
    total.value = Number(data?.total || 0)
    qualityMap.value = await loadQualityEvalMap(
      items.value.map((x) => x.id),
      props.environmentId,
    )
  } catch (e) {
    Message.error(e?.message || '加载制品失败')
  } finally {
    loading.value = false
  }
}

function onPageChange(p) {
  pageNumber.value = p
  reload()
}

function goRetention() {
  router.push({
    name: 'ArtifactRetention',
    params: { envId: props.environmentId },
  })
}

function goQualityGate() {
  router.push({
    name: 'ArtifactQualityGate',
    params: { envId: props.environmentId },
  })
}

function goDetail(record) {
  if (!record?.id) return
  router.push({
    name: 'AppArtifactDetail',
    params: { id: record.id },
    query: { tab: 'evidence' },
  })
}

function goCreate() {
  router.push({
    name: 'ArtifactCreate',
    params: { envId: props.environmentId },
  })
}

async function togglePin(record) {
  try {
    await API.flow.PinArtifact(record.id, { pinned: !record.pinned })
    Message.success(record.pinned ? '已取消钉住' : '已钉住')
    reload()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  }
}

async function onDeprecate(record) {
  try {
    await API.flow.DeprecateArtifact(record.id)
    Message.success('已弃用')
    reload()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  }
}

async function onYank(record) {
  try {
    await API.flow.YankArtifact(record.id)
    Message.success('已下架')
    reload()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  }
}

async function runGC(dryRun) {
  gcLoading.value = true
  try {
    const res = await API.flow.ArtifactGC({
      environment_id: props.environmentId,
      dry_run: dryRun,
    })
    Message.success(res?.message || (dryRun ? '预览完成' : '清理完成'))
    if (!dryRun) reload()
  } catch (e) {
    Message.error(e?.message || '清理失败')
  } finally {
    gcLoading.value = false
  }
}

watch(
  () => props.environmentId,
  () => {
    pageNumber.value = 1
    reload()
  },
)

onMounted(reload)
</script>

<style scoped>
.art-ops {
  display: flex;
  justify-content: center;
  gap: 0;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
  margin-top: 2px;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
.name-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.name-link:hover {
  text-decoration: underline;
}
</style>

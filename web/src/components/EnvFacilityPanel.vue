<template>
  <div class="facility-panel">
    <DetailTabOverviewShell
      title="公共设施目录"
      subtitle="只登记环境共享设施；业务自建资源请勿登记。Kubernetes 可挂多套同构集群，网关默认同环境一套公共入口。"
    >
      <template #actions>
        <a-button type="primary" @click="openKindPicker">
          <template #icon><icon-plus /></template>
          添加公共设施
        </a-button>
      </template>
      <template #metrics>
        <DetailTabMetricChip
          label="推荐覆盖"
          :value="`${completeness.covered}/${completeness.total}`"
          highlight
        >
          <template #icon><icon-apps /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="已登记" :value="items.length">
          <template #icon><icon-storage /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip
          label="可选登记"
          :value="`${optionalCoverage.covered}/${optionalCoverage.total}`"
        >
          <template #icon><icon-bookmark /></template>
        </DetailTabMetricChip>
        <DetailTabStatusPanel label="建设完整度">
          <!-- Arco 2.58 起 percent 为 0~1 比例（progress/line.js 内部 ×100 渲染），
               这里直接传 ratio；再乘 100 会显示成 4400%。
               文本插槽自行取整，避免 4/9 渲染成 44.44444444444444%。 -->
          <a-progress
            :percent="completeness.ratio || 0"
            :stroke-width="8"
            size="small"
            style="width: 100%"
          >
            <template #text>{{ completenessPercent }}%</template>
          </a-progress>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <a-alert
      v-if="optionalCoverage.done.includes('service_registry')"
      type="info"
      class="facility-k8s-advisory"
      :show-icon="true"
    >
      已登记服务注册中心：在 DeployUnit 绑定设施后，发布会话 deploy 将注入 MDEPLOY_RELEASE_TAG；入口 APISIX 可在会话内执行「同步网关染色」注入
      {{ TRAFFIC_CATALOG.release_tag_header || 'x-release-tag' }}。
    </a-alert>
    <a-alert
      v-if="productionK8sAdvisory.warn"
      type="warning"
      class="facility-k8s-advisory"
      :show-icon="true"
    >
      {{ productionK8sAdvisory.message }}
    </a-alert>

    <div class="facility-chip-section">
      <div class="facility-chip-section-head">
        <span class="facility-chip-section-title">推荐公共设施</span>
        <span class="facility-chip-section-meta">计入完整度</span>
      </div>
      <div class="facility-chips">
        <button
          v-for="kind in FACILITY_RECOMMENDED_KINDS"
          :key="kind"
          type="button"
          class="facility-chip"
          :class="{
            'is-done': completeness.done.includes(kind),
            'is-missing': !completeness.done.includes(kind),
          }"
          :title="
            completeness.done.includes(kind)
              ? kind === 'kubernetes'
                ? `${facilityKindLabel(kind)} 已配置（可再添加同构套）`
                : kind === 'gateway'
                  ? `${facilityKindLabel(kind)} 已配置（可再添加独占网关）`
                  : `${facilityKindLabel(kind)} 已配置`
              : `点击添加 ${facilityKindLabel(kind)}`
          "
          @click="openCreate(kind)"
        >
          <span class="facility-chip-dot" />
          {{ facilityKindLabel(kind) }}
          <span class="facility-chip-state">
            {{ completeness.done.includes(kind) ? '已配' : '未配' }}
          </span>
        </button>
      </div>
    </div>

    <div class="facility-chip-section">
      <div class="facility-chip-section-head">
        <span class="facility-chip-section-title">可选公共设施</span>
        <span class="facility-chip-section-meta">
          已登记 {{ optionalCoverage.covered }}/{{ optionalCoverage.total }} · 不计入完整度
        </span>
      </div>
      <div class="facility-chips">
        <button
          v-for="kind in FACILITY_OPTIONAL_KINDS"
          :key="kind"
          type="button"
          class="facility-chip is-optional"
          :class="{
            'is-done': optionalCoverage.done.includes(kind),
            'is-idle': !optionalCoverage.done.includes(kind),
          }"
          :title="
            optionalCoverage.done.includes(kind)
              ? `${facilityKindLabel(kind)} 已登记`
              : `点击添加公共 ${facilityKindLabel(kind)}（可选）`
          "
          @click="openCreate(kind)"
        >
          <span class="facility-chip-dot" />
          {{ facilityKindLabel(kind) }}
          <span class="facility-chip-state">
            {{ optionalCoverage.done.includes(kind) ? '已配' : '可选' }}
          </span>
        </button>
      </div>
    </div>

    <a-modal
      v-model:visible="kindPickerVisible"
      title="选择公共设施类型"
      :footer="false"
      :width="640"
      unmount-on-close
    >
      <p class="kind-picker-lead">
        先选择类型，再进入对应登记页。仅登记环境共享设施，业务自建资源请勿登记。
      </p>
      <div
        v-for="group in FACILITY_KIND_GROUPS"
        :key="group.key"
        class="kind-picker-group"
      >
        <div class="kind-picker-group-head">
          <span class="kind-picker-group-title">{{ group.label }}</span>
          <span v-if="group.hint" class="kind-picker-group-hint">{{ group.hint }}</span>
        </div>
        <div class="kind-picker-grid">
          <button
            v-for="opt in group.options"
            :key="opt.value"
            type="button"
            class="kind-picker-item"
            @click="pickKind(opt.value)"
          >
            <span class="kind-picker-item-label">{{ opt.label }}</span>
            <span v-if="opt.desc" class="kind-picker-item-desc">{{ opt.desc }}</span>
          </button>
        </div>
      </div>
    </a-modal>

    <a-spin :loading="loading" class="facility-spin">
      <div v-if="!loading && !items.length" class="facility-empty">
        <div class="facility-empty-visual" aria-hidden="true">
          <div class="facility-empty-ring" />
          <icon-apps class="facility-empty-icon" />
        </div>
        <h4 class="facility-empty-title">尚未登记公共设施</h4>
        <p class="facility-empty-desc">
          登记环境共享的 DNS、跳板机、监控、Kubernetes、流量网关
          等，以及可选的公共库 / 缓存 / MQ；业务自建资源不要登记。生产环境可先接入一套
          Kubernetes，成熟后再补充第二套同构集群。
        </p>
        <a-button type="primary" @click="openKindPicker">添加第一个公共设施</a-button>
      </div>

      <div v-else class="facility-grid">
        <article v-for="item in items" :key="item.id" class="facility-card">
          <header class="facility-card-head">
            <div class="facility-card-identity">
              <span class="facility-kind-badge">{{ facilityKindLabel(item.kind) }}</span>
              <h4 class="facility-card-name">
                <router-link
                  v-if="item.kind === 'gateway'"
                  class="primary-link"
                  :to="{ name: 'GatewayDetail', params: { id: item.id } }"
                >
                  {{ item.name }}
                </router-link>
                <template v-else>{{ item.name }}</template>
              </h4>
            </div>
            <div class="facility-card-tags">
              <a-tag size="small" :color="facilityStatusTagColor(item.status)">
                {{ facilityStatusLabel(item.status) }}
              </a-tag>
              <a-tag v-if="item.enabled === false" size="small" color="gray">已禁用</a-tag>
              <a-tag v-if="item.kind === 'kubernetes' && item.pool" size="small" color="arcoblue">
                池 {{ item.pool }}
              </a-tag>
              <a-tag v-if="item.kind === 'gateway' && item.share_mode" size="small" color="arcoblue">
                {{
                  item.share_mode === 'namespace' || item.share_mode === 'dedicated'
                    ? '空间独占'
                    : '公共'
                }}
              </a-tag>
            </div>
          </header>

          <div class="facility-card-body">
            <div class="facility-meta-row">
              <span class="facility-meta-label">接入地址</span>
              <div class="facility-meta-value">
                <a
                  v-if="isHttpUrl(facilityDisplayAddress(item))"
                  :href="facilityDisplayAddress(item)"
                  target="_blank"
                  rel="noopener"
                >
                  {{ facilityDisplayAddress(item) }}
                </a>
                <code v-else>{{ facilityDisplayAddress(item) }}</code>
              </div>
            </div>
            <div class="facility-meta-row">
              <span class="facility-meta-label">控制台</span>
              <div class="facility-meta-value">
                <a
                  v-if="item.console_url"
                  :href="item.console_url"
                  target="_blank"
                  rel="noopener"
                >
                  打开控制台
                </a>
                <span v-else class="is-muted">未配置</span>
              </div>
            </div>
            <div class="facility-meta-row">
              <span class="facility-meta-label">产品</span>
              <div class="facility-meta-value">{{ item.provider || '—' }}</div>
            </div>
            <div class="facility-meta-row">
              <span class="facility-meta-label">关键度</span>
              <div class="facility-meta-value">
                {{ facilityCriticalityLabel(item.criticality) }}
              </div>
            </div>
            <div v-if="item.usage_guide" class="facility-guide">
              <div class="facility-meta-label">使用说明</div>
              <MarkdownView :content="item.usage_guide" />
            </div>
          </div>

          <footer class="facility-card-foot">
            <a-button type="text" size="small" @click="openEdit(item)">编辑</a-button>
            <a-button type="text" size="small" status="danger" @click="confirmDelete(item)">
              删除
            </a-button>
          </footer>
        </article>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconApps, IconBookmark, IconPlus, IconStorage } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import MarkdownView from '@/components/MarkdownView.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  FACILITY_KIND_GROUPS,
  FACILITY_OPTIONAL_KINDS,
  FACILITY_RECOMMENDED_KINDS,
  assessProductionKubernetesFacilities,
  computeFacilityCompleteness,
  computeFacilityKindCoverage,
  ensureFacilityCatalog,
  facilityCriticalityLabel,
  facilityDisplayAddress,
  facilityKindLabel,
  facilityStatusLabel,
  facilityStatusTagColor,
  isHttpUrl,
} from '@/utils/facility'
import { TRAFFIC_CATALOG, ensureTrafficCatalog } from '@/utils/traffic'

const props = defineProps({
  environmentId: { type: String, required: true },
  isProduction: { type: Boolean, default: false },
})

const router = useRouter()
const loading = ref(false)
const items = ref([])
const kindPickerVisible = ref(false)

const completeness = computed(() => computeFacilityCompleteness(items.value))
/** 展示用整数百分比（progress percent 是 0~1 比例） */
const completenessPercent = computed(() =>
  Math.round((completeness.value.ratio || 0) * 100),
)
const optionalCoverage = computed(() =>
  computeFacilityKindCoverage(items.value, FACILITY_OPTIONAL_KINDS),
)
const productionK8sAdvisory = computed(() => {
  if (!props.isProduction) return { warn: false, message: '' }
  return assessProductionKubernetesFacilities(items.value)
})

const loadList = async () => {
  if (!props.environmentId) return
  try {
    loading.value = true
    const resp = await API.cmdb.FacilityList({
      environment_id: props.environmentId,
      page_size: 200,
      page_number: 1,
    })
    items.value = resp?.items || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

const openKindPicker = () => {
  kindPickerVisible.value = true
}

const openCreate = (kind) => {
  if (!kind) {
    openKindPicker()
    return
  }
  kindPickerVisible.value = false
  if (kind === 'gateway') {
    router.push({
      name: 'GatewayCreate',
      query: { environment_id: props.environmentId },
    })
    return
  }
  router.push({
    name: 'FacilityCreate',
    params: { envId: props.environmentId, kind },
  })
}

const pickKind = (kind) => {
  openCreate(kind)
}

const openEdit = (item) => {
  if (item.kind === 'gateway') {
    router.push({ name: 'GatewayEdit', params: { id: item.id } })
    return
  }
  router.push({
    name: 'FacilityEdit',
    params: { envId: props.environmentId, facilityId: item.id },
  })
}

const confirmDelete = (item) => {
  Modal.confirm({
    title: '删除公共设施',
    content: `确定删除「${item.name}」？此操作不可恢复。`,
    onOk: async () => {
      if (item.kind === 'gateway') {
        await API.mdeploy.DeleteGateway(item.id)
      } else {
        await API.cmdb.DeleteFacility(item.id)
      }
      Message.success('已删除')
      await loadList()
    },
  })
}

watch(
  () => props.environmentId,
  () => loadList(),
)

onMounted(async () => {
  await Promise.all([ensureFacilityCatalog(), ensureTrafficCatalog()])
  await loadList()
})

defineExpose({ reload: loadList })
</script>

<style scoped>
.facility-panel {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.facility-k8s-advisory {
  margin-bottom: 12px;
}

.facility-chip-section {
  margin-bottom: 14px;
}

.facility-chip-section + .facility-chip-section {
  margin-top: 0;
  padding-top: 14px;
  border-top: 1px dashed var(--color-border-2);
}

.facility-chip-section-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}

.facility-chip-section-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.facility-chip-section-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.facility-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.facility-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 1.2;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s, color 0.15s;
}

.facility-chip:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}

.facility-chip.is-done {
  border-color: rgba(0, 180, 42, 0.35);
  background: rgba(0, 180, 42, 0.06);
  color: var(--color-text-1);
}

.facility-chip.is-done .facility-chip-dot {
  background: rgb(var(--success-6));
}

.facility-chip.is-missing .facility-chip-dot {
  background: var(--color-text-4);
}

.facility-chip.is-optional.is-idle {
  border-style: dashed;
  background: transparent;
}

.facility-chip.is-optional.is-idle .facility-chip-dot {
  background: rgb(var(--primary-5));
  opacity: 0.45;
}

.facility-chip.is-optional.is-idle .facility-chip-state {
  color: rgb(var(--primary-6));
  opacity: 0.75;
}

.facility-chip-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.facility-chip-state {
  color: var(--color-text-3);
}

.facility-chip.is-done .facility-chip-state {
  color: rgb(var(--success-6));
}

.facility-spin {
  display: block;
  width: 100%;
}

.facility-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 48px 24px 56px;
  border: 1px dashed var(--color-border-2);
  background: var(--color-fill-1);
}

.facility-empty-visual {
  position: relative;
  width: 72px;
  height: 72px;
  margin-bottom: 16px;
  display: grid;
  place-items: center;
}

.facility-empty-ring {
  position: absolute;
  inset: 0;
  border: 1px solid rgba(var(--primary-6), 0.2);
  background: rgba(var(--primary-6), 0.06);
}

.facility-empty-icon {
  position: relative;
  font-size: 28px;
  color: rgb(var(--primary-6));
}

.facility-empty-title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.facility-empty-desc {
  margin: 0 0 20px;
  max-width: 420px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-3);
}

.facility-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.facility-card {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  min-height: 100%;
}

.facility-card-head {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px 16px 0;
}

.facility-card-identity {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.facility-kind-badge {
  align-self: flex-start;
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.08);
  border: 1px solid rgba(var(--primary-6), 0.16);
}

.facility-card-name {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
  word-break: break-word;
}

.facility-card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.facility-card-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  flex: 1;
}

.facility-meta-row {
  display: grid;
  grid-template-columns: 64px 1fr;
  gap: 10px;
  align-items: start;
}

.facility-meta-label {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.facility-meta-value {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
  line-height: 1.5;
}

.facility-meta-value code {
  font-size: 12px;
  padding: 1px 4px;
  background: var(--color-fill-2);
}

.facility-guide {
  margin-top: 4px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-1);
}

.facility-card-foot {
  display: flex;
  justify-content: flex-end;
  gap: 4px;
  padding: 8px 8px 10px;
  border-top: 1px solid var(--color-border-1);
  background: var(--color-fill-1);
}

.is-muted {
  color: var(--color-text-3);
}

.kind-picker-lead {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.kind-picker-group + .kind-picker-group {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px dashed var(--color-border-2);
}

.kind-picker-group-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.kind-picker-group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.kind-picker-group-hint {
  font-size: 12px;
  color: var(--color-text-3);
}

.kind-picker-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.kind-picker-item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s;
}

.kind-picker-item:hover {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
}

.kind-picker-item-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.kind-picker-item-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  .facility-grid {
    grid-template-columns: 1fr;
  }

  .kind-picker-grid {
    grid-template-columns: 1fr;
  }
}
</style>

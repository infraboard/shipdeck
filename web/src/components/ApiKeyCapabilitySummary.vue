<template>
  <div class="ak-cap" :class="{ 'is-compact': compact, 'is-empty': !items.length }">
    <template v-if="!items.length">
      <span class="is-muted">未配置能力</span>
    </template>
    <template v-else-if="compact">
      <div class="ak-cap-summary">
        <span class="ak-cap-count">{{ items.length }} 项能力</span>
        <span v-if="openEndpointTotal > 0" class="ak-cap-eps">
          · 约 {{ openEndpointTotal }} 个开放接口
        </span>
      </div>
      <div class="ak-cap-preview">
        <a-tag
          v-for="it in previewItems"
          :key="it.code"
          size="small"
          class="ak-cap-preview-tag"
        >
          {{ it.title }}
        </a-tag>
        <a-tag
          v-if="items.length > previewLimit"
          size="small"
          class="ak-cap-more"
          role="button"
          tabindex="0"
          :aria-label="`查看全部 ${items.length} 项能力`"
          @click.stop="openMarket"
          @keydown.enter.prevent="openMarket"
        >
          +{{ items.length - previewLimit }}
        </a-tag>
        <a-link
          v-else
          class="ak-cap-detail-link"
          @click.stop="openMarket"
        >
          明细
        </a-link>
      </div>
    </template>
    <template v-else>
      <header v-if="showHeader" class="ak-cap-head">
        <h4 class="ak-cap-title">{{ marketTitle }}</h4>
        <p v-if="marketHint" class="ak-cap-hint">{{ marketHint }}</p>
      </header>
      <ul class="ak-cap-list" role="list">
        <li v-for="it in items" :key="it.code" class="ak-cap-row">
          <div class="ak-cap-row-main">
            <span class="ak-cap-name">{{ it.title }}</span>
            <a-tag v-if="it.openCount > 0" size="small" color="green">
              {{ it.openCount }} 个开放接口
            </a-tag>
            <a-tag v-else-if="it.hasMeta" size="small">无开放接口</a-tag>
          </div>
          <p v-if="it.description" class="ak-cap-desc">{{ it.description }}</p>
          <div class="ak-cap-meta">
            <span v-if="it.domainLabel" class="ak-cap-domain">{{ it.domainLabel }}</span>
            <code class="ak-cap-code" :title="it.code">{{ it.code }}</code>
          </div>
        </li>
      </ul>
    </template>

    <a-modal
      v-model:visible="marketVisible"
      :width="modalWidth"
      :footer="false"
      unmount-on-close
      modal-class="ak-cap-market-modal"
      :title="marketTitle"
    >
      <p class="ak-market-lead">{{ marketHint }}</p>

      <div class="ak-market-toolbar">
        <a-input-search
          v-model="keyword"
          placeholder="搜索能力名称、说明或权限码"
          allow-clear
          class="ak-market-search"
        />
        <div v-if="domainOptions.length > 1" class="ak-market-filter-wrap">
          <a-radio-group v-model="domainFilter" type="button" class="ak-market-filter">
            <a-radio value="all">全部</a-radio>
            <a-radio v-for="d in domainOptions" :key="d" :value="d">{{ d }}</a-radio>
          </a-radio-group>
        </div>
      </div>

      <div class="ak-market-meta">
        <span class="ak-market-meta-count">
          {{ filteredItems.length }} / {{ items.length }} 项能力
        </span>
        <span v-if="openEndpointTotal > 0" class="ak-market-meta-eps">
          约 {{ openEndpointTotal }} 个开放接口
        </span>
      </div>

      <a-empty v-if="!filteredItems.length" description="没有匹配的能力" />
      <div v-else class="ak-market-grid" role="list">
        <article
          v-for="it in filteredItems"
          :key="it.code"
          class="ak-market-card"
          role="listitem"
        >
          <div class="ak-market-card-head">
            <div
              class="ak-market-card-avatar"
              :style="avatarStyle(it)"
              aria-hidden="true"
            >
              {{ avatarText(it) }}
            </div>
            <div class="ak-market-card-title-wrap">
              <h3 class="ak-market-card-title">{{ it.title }}</h3>
              <div class="ak-market-card-tags">
                <a-tag v-if="it.domainLabel" size="small">{{ it.domainLabel }}</a-tag>
                <a-tag v-if="it.openCount > 0" size="small" color="green">
                  {{ it.openCount }} 个开放接口
                </a-tag>
                <a-tag v-else-if="it.hasMeta" size="small">无开放接口</a-tag>
              </div>
            </div>
          </div>
          <p v-if="it.description" class="ak-market-card-desc">{{ it.description }}</p>
          <code class="ak-market-card-code" :title="it.code">{{ it.code }}</code>
        </article>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { permLabel } from '@/utils/perm'

const props = defineProps({
  scopes: { type: Array, default: () => [] },
  /** @type {Record<string, {display_name?:string,description?:string,domain_label?:string,has_open_api?:boolean,open_endpoint_count?:number}>} */
  metaByCode: { type: Object, default: () => ({}) },
  compact: { type: Boolean, default: false },
  previewLimit: { type: Number, default: 2 },
  showHeader: { type: Boolean, default: true },
  agentMode: { type: Boolean, default: false },
})

const marketVisible = ref(false)
const keyword = ref('')
const domainFilter = ref('all')

const items = computed(() => {
  const codes = (props.scopes || []).map((s) => String(s || '').trim()).filter(Boolean)
  return codes.map((code) => {
    const meta = props.metaByCode?.[code] || {}
    const title = meta.display_name || permLabel(code) || code
    const openCount = meta.has_open_api ? Number(meta.open_endpoint_count || 0) : 0
    return {
      code,
      title,
      description: meta.description || '',
      domainLabel: meta.domain_label || '',
      openCount,
      hasMeta: !!(meta.display_name || meta.description || meta.has_open_api != null),
    }
  })
})

const previewItems = computed(() => items.value.slice(0, props.previewLimit))

const openEndpointTotal = computed(() =>
  items.value.reduce((sum, it) => sum + (it.openCount > 0 ? it.openCount : 0), 0),
)

const marketTitle = computed(() =>
  props.agentMode ? '智能体可用能力' : 'API Key 可用能力',
)

const marketHint = computed(() =>
  props.agentMode
    ? '以下能力决定 Agent 在对话中能查到什么；默认只读，开放接口数表示可用 HTTP Tool 面。'
    : 'Scopes 决定 Bearer 可调用的开放接口范围。',
)

const modalWidth = computed(() => {
  if (typeof window === 'undefined') return 960
  return Math.min(1080, Math.max(840, window.innerWidth - 96))
})

const domainOptions = computed(() => {
  const set = new Set()
  items.value.forEach((it) => {
    if (it.domainLabel) set.add(it.domainLabel)
  })
  return [...set]
})

const filteredItems = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return items.value.filter((it) => {
    if (domainFilter.value !== 'all' && it.domainLabel !== domainFilter.value) return false
    if (!q) return true
    const blob = `${it.title} ${it.description} ${it.code} ${it.domainLabel}`.toLowerCase()
    return blob.includes(q)
  })
})

const DOMAIN_ACCENT = {
  AI: '#722ED1',
  交付: '#0FC6C2',
  流水线: '#3491FA',
  部署: '#F77234',
  发布: '#F5319D',
  事件: '#00B42A',
  应用: '#86909C',
}

function accentFor(it) {
  const label = it.domainLabel || ''
  for (const [k, color] of Object.entries(DOMAIN_ACCENT)) {
    if (label.includes(k)) return color
  }
  if (it.code.startsWith('ai.')) return DOMAIN_ACCENT.AI
  if (it.code.startsWith('flow.')) return DOMAIN_ACCENT.流水线
  if (it.code.startsWith('mdeploy.')) return DOMAIN_ACCENT.部署
  return '#722ED1'
}

function avatarText(it) {
  const t = (it.title || it.code || '?').trim()
  return t.slice(0, 1)
}

function avatarStyle(it) {
  const accent = accentFor(it)
  return {
    color: accent,
    borderColor: accent,
    background: `${accent}14`,
  }
}

function openMarket() {
  marketVisible.value = true
}

watch(marketVisible, (open) => {
  if (!open) return
  keyword.value = ''
  domainFilter.value = 'all'
})
</script>

<style scoped>
.ak-cap {
  min-width: 0;
  max-width: 100%;
}

.ak-cap.is-empty {
  color: var(--color-text-3);
}

.ak-cap.is-compact .ak-cap-summary {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ak-cap-summary {
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-1);
  font-variant-numeric: tabular-nums;
}

.ak-cap-eps {
  color: var(--color-text-3);
}

.ak-cap-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
  margin-top: 6px;
  min-width: 0;
  max-width: 100%;
}

.ak-cap-preview-tag,
.ak-cap-more {
  max-width: 7.5em;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ak-cap-more {
  cursor: pointer;
}

.ak-cap-more:hover {
  color: rgb(var(--primary-6));
  border-color: rgb(var(--primary-6));
}

.ak-cap-more:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}

.ak-cap-detail-link {
  font-size: 12px;
}

.ak-cap-head {
  margin-bottom: 12px;
}

.ak-cap-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.ak-cap-hint {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.ak-cap-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ak-cap-row {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  min-width: 0;
}

.ak-cap-row-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.ak-cap-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.ak-cap-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  text-wrap: pretty;
  color: var(--color-text-2);
}

.ak-cap-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.ak-cap-domain {
  font-size: 12px;
  color: var(--color-text-3);
}

.ak-cap-code {
  font-size: 11px;
  color: var(--color-text-3);
  background: var(--color-fill-2);
  padding: 0 4px;
}

.is-muted {
  color: var(--color-text-3);
}

.ak-market-lead {
  margin: 0 0 20px;
  max-width: 52em;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-2);
  text-wrap: pretty;
}

.ak-market-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px 24px;
  margin-bottom: 16px;
}

.ak-market-search {
  width: 280px;
  max-width: 100%;
  flex-shrink: 0;
}

.ak-market-filter-wrap {
  flex: 0 1 auto;
  margin-left: auto;
}

.ak-market-filter {
  display: inline-flex;
  flex-wrap: wrap;
}

.ak-market-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 18px;
  font-size: 13px;
  color: var(--color-text-3);
}

.ak-market-meta-count {
  font-variant-numeric: tabular-nums;
}

.ak-market-meta-eps {
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
}

.ak-market-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  max-height: min(62vh, 560px);
  overflow: auto;
  padding: 2px 4px 8px 2px;
}

.ak-market-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 168px;
  min-width: 0;
  padding: 20px 18px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  text-align: left;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.ak-market-card:hover {
  border-color: var(--color-border-3);
  background: #fafbfc;
}

.ak-market-card-head {
  display: flex;
  gap: 14px;
  align-items: flex-start;
}

.ak-market-card-avatar {
  width: 44px;
  height: 44px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  font-weight: 700;
  border: 1px solid;
}

.ak-market-card-title-wrap {
  min-width: 0;
  flex: 1;
}

.ak-market-card-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--color-text-1);
  text-wrap: balance;
}

.ak-market-card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.ak-market-card-desc {
  margin: 0;
  flex: 1;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-2);
  text-wrap: pretty;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.ak-market-card-code {
  display: block;
  margin-top: auto;
  padding: 6px 8px;
  font-size: 11px;
  line-height: 1.4;
  color: var(--color-text-3);
  background: var(--color-fill-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 720px) {
  .ak-market-search {
    width: 100%;
  }

  .ak-market-filter-wrap {
    margin-left: 0;
    width: 100%;
  }

  .ak-market-grid {
    grid-template-columns: 1fr;
    max-height: min(58vh, 480px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .ak-market-card {
    transition: none;
  }
}
</style>

<style>
.ak-cap-market-modal .arco-modal-header {
  border-bottom: 1px solid var(--color-border-2);
  padding: 20px 24px 16px;
}

.ak-cap-market-modal .arco-modal-title {
  font-size: 18px;
  font-weight: 600;
}

.ak-cap-market-modal .arco-modal-body {
  padding: 20px 24px 24px;
}
</style>

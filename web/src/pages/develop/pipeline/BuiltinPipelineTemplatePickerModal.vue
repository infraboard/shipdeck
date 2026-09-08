<template>
  <a-modal
    :visible="visible"
    title="从内置模板创建"
    :width="modalWidth"
    unmount-on-close
    modal-class="builtin-pipeline-picker-modal"
    ok-text="使用此模板"
    :ok-button-props="{ disabled: !selectedId }"
    @ok="confirmSelected"
    @cancel="close"
    @update:visible="(v) => emit('update:visible', v)"
  >
    <p class="picker-lead">
      挑选一份开箱即用的 CI 编排草稿。确认后进入新建编排页（不会立即落库）；请先准备好对应 Job / Secret，并统一 Agent 环境。
    </p>
    <a-alert type="info" class="picker-alert" show-icon>
      内置 JSON 为本地草稿，不含平台货架
      <code>fork_meta</code>
      ，也不会自动调度平台 CI Runner。需要平台机请从系统空间模板「Fork」或「引用运行」。
    </a-alert>

    <div class="picker-toolbar">
      <a-input-search
        v-model="keyword"
        placeholder="搜索模板名称、技术栈或说明"
        allow-clear
        class="picker-search"
      />
      <div class="catalog-filter-wrap">
        <a-radio-group v-model="catalogFilter" type="button" class="catalog-filter">
          <a-radio value="all">全部</a-radio>
          <a-radio v-for="opt in catalogOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </a-radio>
        </a-radio-group>
      </div>
    </div>

    <div class="picker-meta">
      <span class="picker-meta-count">{{ filteredTemplates.length }} 个模板</span>
      <span v-if="selectedItem" class="picker-meta-selected">
        已选：{{ selectedItem.title }}
      </span>
    </div>

    <a-empty v-if="!filteredTemplates.length" description="没有匹配的内置模板" />
    <div v-else class="picker-grid">
      <article
        v-for="item in filteredTemplates"
        :key="item.id"
        class="picker-card"
        :class="{ selected: selectedId === item.id }"
        role="button"
        tabindex="0"
        :aria-pressed="selectedId === item.id"
        @click="selectedId = item.id"
        @dblclick="confirm(item.id)"
        @keydown.enter.prevent="confirm(item.id)"
      >
        <div class="picker-card-head">
          <div
            class="picker-card-avatar"
            :style="{
              color: item.accent,
              borderColor: item.accent,
              background: `${item.accent}14`,
            }"
            aria-hidden="true"
          >
            {{ item.badge }}
          </div>
          <div class="picker-card-title-wrap">
            <h3 class="picker-card-title">{{ item.title }}</h3>
            <p class="picker-card-hint">{{ item.hint }}</p>
          </div>
        </div>
        <div class="picker-card-meta">
          <a-tag size="small" color="arcoblue">{{ stepCount(item) }} 步骤</a-tag>
          <a-tag size="small">{{ item.catalogLabel }}</a-tag>
        </div>
      </article>
    </div>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import {
  PIPELINE_BUILTIN_TEMPLATES,
  builtinTemplateStepCount,
} from '@/utils/pipelineBuiltinTemplates'

const props = defineProps({
  visible: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'select'])

const keyword = ref('')
const catalogFilter = ref('all')
const selectedId = ref('')

const modalWidth = computed(() => {
  if (typeof window === 'undefined') return 1120
  return Math.min(1180, Math.max(960, window.innerWidth - 96))
})

const catalogOptions = computed(() => {
  const seen = new Map()
  PIPELINE_BUILTIN_TEMPLATES.forEach((item) => {
    if (!seen.has(item.catalog)) {
      seen.set(item.catalog, item.catalogLabel || item.catalog)
    }
  })
  return [...seen.entries()].map(([value, label]) => ({ value, label }))
})

const filteredTemplates = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return PIPELINE_BUILTIN_TEMPLATES.filter((item) => {
    if (catalogFilter.value !== 'all' && item.catalog !== catalogFilter.value) {
      return false
    }
    if (!kw) return true
    const hay = `${item.title} ${item.hint} ${item.catalogLabel} ${item.catalog}`.toLowerCase()
    return hay.includes(kw)
  })
})

const selectedItem = computed(() =>
  PIPELINE_BUILTIN_TEMPLATES.find((t) => t.id === selectedId.value) || null,
)

const stepCount = (item) => builtinTemplateStepCount(item)

const close = () => {
  emit('update:visible', false)
}

const confirm = (id) => {
  if (!id) return
  emit('select', id)
  close()
}

const confirmSelected = () => {
  if (!selectedId.value) return false
  confirm(selectedId.value)
}

watch(
  () => props.visible,
  (open) => {
    if (!open) return
    keyword.value = ''
    catalogFilter.value = 'all'
    selectedId.value = filteredTemplates.value[0]?.id || ''
  },
)
</script>

<style scoped>
.picker-lead {
  margin: 0 0 12px;
  max-width: 52em;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-2);
  text-wrap: pretty;
}

.picker-alert {
  margin-bottom: 16px;
}

.picker-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px 24px;
  margin-bottom: 16px;
}

.picker-search {
  width: 280px;
  max-width: 100%;
  flex-shrink: 0;
}

.catalog-filter-wrap {
  flex: 0 1 auto;
  margin-left: auto;
  overflow-x: auto;
}

.catalog-filter {
  display: inline-flex;
  flex-wrap: wrap;
}

.picker-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 18px;
  font-size: 13px;
  color: var(--color-text-3);
}

.picker-meta-count {
  font-variant-numeric: tabular-nums;
}

.picker-meta-selected {
  color: var(--color-text-2);
}

.picker-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
  max-height: min(68vh, 640px);
  overflow: auto;
  padding: 2px 4px 8px 2px;
}

.picker-card {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 168px;
  padding: 22px 20px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  cursor: pointer;
  text-align: left;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.picker-card:hover {
  border-color: var(--color-border-3);
  background: #fafbfc;
}

.picker-card.selected {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.picker-card:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}

.picker-card-head {
  display: flex;
  gap: 14px;
  align-items: flex-start;
}

.picker-card-avatar {
  width: 48px;
  height: 48px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
  font-weight: 700;
  border: 1px solid;
}

.picker-card-title-wrap {
  min-width: 0;
  flex: 1;
}

.picker-card-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--color-text-1);
  text-wrap: balance;
}

.picker-card-hint {
  margin: 8px 0 0;
  font-size: 13px;
  line-height: 1.65;
  color: var(--color-text-3);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.picker-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-top: auto;
}
</style>

<style>
.builtin-pipeline-picker-modal .arco-modal-body {
  padding: 8px 28px 12px;
}

.builtin-pipeline-picker-modal .arco-modal-header {
  padding: 20px 28px 12px;
}

.builtin-pipeline-picker-modal .arco-modal-footer {
  padding: 16px 28px 20px;
}

.builtin-pipeline-picker-modal .arco-modal-title {
  font-size: 18px;
  font-weight: 600;
}
</style>

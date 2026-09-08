<template>
  <a-modal
    :visible="visible"
    title="从内置插件包导入"
    :width="modalWidth"
    unmount-on-close
    modal-class="builtin-job-pack-picker-modal"
    :ok-text="importing ? '导入中…' : '导入此插件包'"
    :ok-button-props="{ disabled: !selectedId || importing, loading: importing }"
    :cancel-button-props="{ disabled: importing }"
    :mask-closable="!importing"
    :esc-to-close="!importing"
    @ok="confirmSelected"
    @cancel="close"
    @update:visible="(v) => emit('update:visible', v)"
  >
    <p class="picker-lead">
      挑选内置 CI Job 包批量上架到当前空间，并自动发布，供流水线模板引用。同名已发布会跳过。
    </p>

    <div class="picker-toolbar">
      <a-input-search
        v-model="keyword"
        placeholder="搜索插件包名称、技术栈或说明"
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
      <span class="picker-meta-count">{{ filteredPacks.length }} 个插件包</span>
      <span v-if="selectedItem" class="picker-meta-selected">
        已选：{{ selectedItem.title }} · {{ packCount(selectedItem) }} 个 Job
      </span>
    </div>

    <a-empty v-if="!filteredPacks.length" description="没有匹配的内置插件包" />
    <div v-else class="picker-grid">
      <article
        v-for="item in filteredPacks"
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
          <a-tag size="small" color="arcoblue">{{ packCount(item) }} 个 Job</a-tag>
          <a-tag size="small">{{ item.catalogLabel }}</a-tag>
        </div>
        <div v-if="item.jobNames?.length" class="picker-card-jobs">
          <code
            v-for="name in item.jobNames.slice(0, 4)"
            :key="name"
            class="job-chip"
          >{{ name }}</code>
          <span v-if="item.jobNames.length > 4" class="job-more">
            +{{ item.jobNames.length - 4 }}
          </span>
        </div>
      </article>
    </div>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { JOB_BUILTIN_PACKS, builtinJobPackCount } from '@/utils/jobBuiltinPacks'

const props = defineProps({
  visible: { type: Boolean, default: false },
  importing: { type: Boolean, default: false },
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
  JOB_BUILTIN_PACKS.forEach((item) => {
    if (!seen.has(item.catalog)) {
      seen.set(item.catalog, item.catalogLabel || item.catalog)
    }
  })
  return [...seen.entries()].map(([value, label]) => ({ value, label }))
})

const filteredPacks = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return JOB_BUILTIN_PACKS.filter((item) => {
    if (catalogFilter.value !== 'all' && item.catalog !== catalogFilter.value) {
      return false
    }
    if (!kw) return true
    const jobs = (item.jobNames || []).join(' ')
    const hay = `${item.title} ${item.hint} ${item.catalogLabel} ${item.catalog} ${jobs}`.toLowerCase()
    return hay.includes(kw)
  })
})

const selectedItem = computed(() =>
  JOB_BUILTIN_PACKS.find((t) => t.id === selectedId.value) || null,
)

const packCount = (item) => builtinJobPackCount(item)

const close = () => {
  if (props.importing) return
  emit('update:visible', false)
}

const confirm = (id) => {
  if (!id || props.importing) return
  emit('select', id)
}

const confirmSelected = () => {
  if (!selectedId.value || props.importing) return false
  confirm(selectedId.value)
  return false
}

watch(
  () => props.visible,
  (open) => {
    if (!open) return
    keyword.value = ''
    catalogFilter.value = 'all'
    selectedId.value = filteredPacks.value[0]?.id || ''
  },
)
</script>

<style scoped>
.picker-lead {
  margin: 0 0 20px;
  max-width: 52em;
  font-size: 14px;
  line-height: 1.7;
  color: var(--color-text-2);
  text-wrap: pretty;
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
  gap: 14px;
  min-height: 188px;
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
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.picker-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.picker-card-jobs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  margin-top: auto;
}

.job-chip {
  font-size: 11px;
  line-height: 18px;
  padding: 0 6px;
  color: var(--color-text-2);
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-1);
}

.job-more {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>

<style>
.builtin-job-pack-picker-modal .arco-modal-body {
  padding: 8px 28px 12px;
}

.builtin-job-pack-picker-modal .arco-modal-header {
  padding: 20px 28px 12px;
}

.builtin-job-pack-picker-modal .arco-modal-footer {
  padding: 16px 28px 20px;
}

.builtin-job-pack-picker-modal .arco-modal-title {
  font-size: 18px;
  font-weight: 600;
}
</style>

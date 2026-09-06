<template>
  <aside class="plugin-picker">
    <div class="plugin-picker-head">
      <div class="plugin-picker-head-row">
        <h3>插件货架</h3>
        <a-tag size="small" color="arcoblue">{{ plugins.length }}</a-tag>
      </div>
      <p>
        仅展示<strong>已发布</strong>插件，可编排进流水线。
        草案请先到「插件市场」发布后再选用。
      </p>
    </div>
    <div class="plugin-picker-search-wrap">
      <a-input-search
        v-model="keywords"
        placeholder="搜索已发布插件"
        allow-clear
        @search="loadPlugins"
        @press-enter="loadPlugins"
        @clear="loadPlugins"
      />
    </div>
    <div class="plugin-picker-cats">
      <button
        type="button"
        class="cat-chip"
        :class="{ active: !category }"
        @click="selectCategory(undefined)"
      >
        全部
      </button>
      <button
        v-for="opt in JOB_CATEGORY_OPTIONS"
        :key="opt.value"
        type="button"
        class="cat-chip"
        :class="{ active: category === opt.value }"
        @click="selectCategory(opt.value)"
      >
        {{ opt.label }}
      </button>
    </div>
    <a-spin :loading="loading" class="plugin-picker-list-spin">
      <a-empty v-if="!loading && !plugins.length">
        <template #description>
          <div class="plugin-picker-empty">
            <p>暂无已发布插件</p>
            <p class="plugin-picker-empty-hint">
              插件市场中的草案需先发布，才会出现在此货架
            </p>
            <a-button type="outline" @click="goMarketplace">
              去插件市场
            </a-button>
          </div>
        </template>
      </a-empty>
      <div v-else class="plugin-picker-list">
        <div
          v-for="job in plugins"
          :key="job.id"
          class="plugin-picker-item"
          draggable="true"
          @dragstart="onDragStart($event, job)"
          @click="emit('add', job)"
        >
          <div class="plugin-picker-item-avatar">
            {{ (job.display_name || job.name || 'P').slice(0, 1).toUpperCase() }}
          </div>
          <div class="plugin-picker-item-body">
            <div class="plugin-picker-item-title">
              {{ job.display_name || job.name }}
            </div>
            <code>{{ job.name }}</code>
            <div class="plugin-picker-item-meta">
              <a-tag size="small" :color="jobCategoryTagColor(job.category)">
                {{ jobCategoryLabel(job.category) }}
              </a-tag>
            </div>
          </div>
          <icon-plus class="plugin-picker-add" />
        </div>
      </div>
    </a-spin>
  </aside>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  JOB_CATEGORY_OPTIONS,
  ensureJobEnumCatalog,
  jobCategoryLabel,
  jobCategoryTagColor,
} from '@/utils/job'

const emit = defineEmits(['add'])
const router = useRouter()

const loading = ref(false)
const plugins = ref([])
const keywords = ref('')
const category = ref(undefined)

const loadPlugins = async () => {
  try {
    loading.value = true
    const resp = await API.flow.JobList({
      page_size: 100,
      page_number: 1,
      status: 'published',
      keywords: keywords.value || undefined,
      category: category.value || undefined,
    })
    plugins.value = resp?.items || []
  } finally {
    loading.value = false
  }
}

const selectCategory = async (value) => {
  category.value = value
  await loadPlugins()
}

const goMarketplace = () => {
  router.push({ name: 'JobList' })
}

const onDragStart = (event, job) => {
  event.dataTransfer.setData('application/pipeline-plugin', JSON.stringify(job))
  event.dataTransfer.effectAllowed = 'copy'
}

onMounted(async () => {
  await ensureJobEnumCatalog()
  await loadPlugins()
})
</script>

<style scoped>
.plugin-picker {
  position: relative;
  display: flex;
  flex-direction: column;
  flex: 0 0 300px;
  width: 300px;
  min-width: 0;
  min-height: 0;
  align-self: stretch;
  border-right: 1px solid var(--color-border-2);
  background: #fff;
  overflow: hidden;
  box-sizing: border-box;
}

.plugin-picker-head {
  padding: 16px 16px 8px;
  flex-shrink: 0;
  box-sizing: border-box;
}

.plugin-picker-head-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.plugin-picker-head h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.plugin-picker-head p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 18px;
}

.plugin-picker-head p strong {
  color: rgb(var(--primary-6));
  font-weight: 600;
}

.plugin-picker-search-wrap {
  flex-shrink: 0;
  padding: 0 16px 8px;
  box-sizing: border-box;
}

.plugin-picker-search-wrap :deep(.arco-input-wrapper) {
  width: 100%;
}

.plugin-picker-cats {
  display: flex;
  flex-wrap: nowrap;
  gap: 6px;
  padding: 0 16px 10px;
  overflow-x: auto;
  flex-shrink: 0;
  border-bottom: 1px solid var(--color-border-1);
  box-sizing: border-box;
}

.plugin-picker-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.plugin-picker-empty p {
  margin: 0;
  color: var(--color-text-2);
}

.plugin-picker-empty-hint {
  font-size: 12px;
  color: var(--color-text-3);
  max-width: 200px;
  line-height: 18px;
}

.cat-chip {
  appearance: none;
  flex: 0 0 auto;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
  padding: 2px 8px;
  font-size: 12px;
  line-height: 20px;
  cursor: pointer;
  border-radius: 0;
}

.cat-chip.active {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  color: rgb(var(--primary-6));
}

.plugin-picker-list-spin {
  position: relative;
  flex: 1 1 auto;
  min-height: 0;
  height: 0;
  overflow: hidden;
}

.plugin-picker-list-spin :deep(.arco-spin) {
  position: absolute;
  inset: 0;
  display: block;
  height: auto !important;
}

.plugin-picker-list-spin :deep(.arco-spin-container) {
  position: absolute;
  inset: 0;
  height: auto !important;
  overflow-x: hidden;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 0;
  box-sizing: border-box;
}

.plugin-picker-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 16px 16px;
  box-sizing: border-box;
}

.plugin-picker-list-spin :deep(.arco-empty) {
  padding: 24px 16px;
  box-sizing: border-box;
}

.plugin-picker-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  border: 1px solid var(--color-border-2);
  cursor: grab;
  transition: border-color 0.15s ease, background 0.15s ease;
  box-sizing: border-box;
  min-width: 0;
}

.plugin-picker-item:hover {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
}

.plugin-picker-item-avatar {
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 13px;
  color: rgb(var(--primary-6));
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.plugin-picker-item-body {
  min-width: 0;
  flex: 1 1 auto;
  overflow: hidden;
}

.plugin-picker-item-title {
  font-size: 13px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-picker-item-body code {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.plugin-picker-item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 4px;
}

.plugin-picker-add {
  color: var(--color-text-3);
  flex-shrink: 0;
}
</style>

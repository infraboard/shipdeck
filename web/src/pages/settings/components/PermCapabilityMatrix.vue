<template>
  <div class="perm-matrix">
    <div v-if="showToolbar" class="perm-matrix-toolbar">
      <a-input
        v-model="keyword"
        allow-clear
        :placeholder="searchPlaceholder"
        class="perm-matrix-search"
      >
        <template #prefix><icon-search /></template>
      </a-input>
      <div v-if="groups.length > 1" class="perm-matrix-chips">
        <button
          type="button"
          class="perm-matrix-chip"
          :class="{ 'is-active': activeDomain === 'all' }"
          @click="activeDomain = 'all'"
        >
          全部
          <span class="perm-matrix-chip-count">{{ totalCount }}</span>
        </button>
        <button
          v-for="g in groups"
          :key="g.domain"
          type="button"
          class="perm-matrix-chip"
          :class="{ 'is-active': activeDomain === g.domain }"
          @click="activeDomain = g.domain"
        >
          {{ g.label }}
          <span class="perm-matrix-chip-count">{{ g.items.length }}</span>
        </button>
      </div>
    </div>

    <a-alert
      v-if="wildcard"
      type="warning"
      class="perm-matrix-alert"
      :closable="false"
    >
      持有通配能力 <code>*</code>（超管），等价于全部权限。
    </a-alert>

    <div v-if="!filteredGroups.length" class="perm-matrix-empty">
      <a-empty :description="emptyText" />
    </div>

    <div v-for="g in filteredGroups" :key="g.domain" class="perm-matrix-group">
      <div class="perm-matrix-group-head">
        <span class="perm-matrix-group-title">{{ g.label }}</span>
        <span class="perm-matrix-group-meta">{{ g.items.length }}</span>
      </div>
      <div class="perm-matrix-grid" :class="{ 'is-dense': dense }">
        <div
          v-for="item in g.items"
          :key="item.code"
          class="perm-matrix-cell"
        >
          <a-tooltip :content="item.code">
            <div class="perm-matrix-tile">
              <div class="perm-matrix-tile-title">{{ item.label }}</div>
              <code v-if="showCode" class="perm-matrix-tile-code">{{ item.code }}</code>
              <div v-if="item.sensitive || item.scope" class="perm-matrix-tile-tags">
                <a-tag v-if="item.sensitive" size="small" color="red">敏感</a-tag>
                <a-tag
                  v-if="item.scope === 'namespace'"
                  size="small"
                  color="arcoblue"
                >
                  空间
                </a-tag>
                <a-tag v-else-if="item.scope === 'global'" size="small">全局</a-tag>
              </div>
            </div>
          </a-tooltip>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { IconSearch } from '@arco-design/web-vue/es/icon'
import { permDomainLabel, permLabel } from '@/utils/perm'

const props = defineProps({
  /** 能力码列表，或 { code, label, sensitive, scope, domain }[] */
  items: { type: Array, default: () => [] },
  wildcard: { type: Boolean, default: false },
  showToolbar: { type: Boolean, default: true },
  showCode: { type: Boolean, default: true },
  dense: { type: Boolean, default: false },
  emptyText: { type: String, default: '暂无能力点' },
  searchPlaceholder: { type: String, default: '搜索能力名称或编码' },
})

const keyword = ref('')
const activeDomain = ref('all')

watch(
  () => props.items,
  () => {
    activeDomain.value = 'all'
  },
)

const normalized = computed(() => {
  const out = []
  for (const raw of props.items || []) {
    if (!raw) continue
    if (typeof raw === 'string') {
      const code = raw
      if (code === '*') {
        out.push({
          code: '*',
          label: '平台全部能力（超管）',
          domain: '*',
          sensitive: true,
        })
        continue
      }
      out.push({
        code,
        label: permLabel(code) || code,
        domain: String(code).split('.')[0] || 'other',
      })
      continue
    }
    const code = raw.code
    if (!code) continue
    out.push({
      code,
      label: raw.label || raw.display_name || permLabel(code) || code,
      domain: raw.domain || String(code).split('.')[0] || 'other',
      sensitive: !!raw.sensitive,
      scope: raw.scope,
    })
  }
  return out
})

const groups = computed(() => {
  if (props.wildcard || normalized.value.some((i) => i.code === '*')) {
    return [
      {
        domain: '*',
        label: '全部能力',
        items: [{ code: '*', label: '平台全部能力（超管）', sensitive: true }],
      },
    ]
  }
  const map = new Map()
  for (const item of normalized.value) {
    if (!map.has(item.domain)) {
      map.set(item.domain, {
        domain: item.domain,
        label: permDomainLabel(item.code) || item.domain,
        items: [],
      })
    }
    map.get(item.domain).items.push(item)
  }
  return [...map.values()]
    .map((g) => ({
      ...g,
      items: g.items.sort((a, b) => String(a.label).localeCompare(String(b.label), 'zh')),
    }))
    .sort((a, b) => String(a.label).localeCompare(String(b.label), 'zh'))
})

const totalCount = computed(() =>
  groups.value.reduce((n, g) => n + g.items.length, 0),
)

const filteredGroups = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return groups.value
    .filter((g) => activeDomain.value === 'all' || g.domain === activeDomain.value)
    .map((g) => {
      if (!kw) return g
      return {
        ...g,
        items: g.items.filter((item) => {
          const code = String(item.code || '').toLowerCase()
          const label = String(item.label || '').toLowerCase()
          return code.includes(kw) || label.includes(kw)
        }),
      }
    })
    .filter((g) => g.items.length > 0)
})
</script>

<style scoped>
.perm-matrix {
  width: 100%;
  min-width: 0;
}

.perm-matrix-toolbar {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}

.perm-matrix-search {
  max-width: 360px;
}

.perm-matrix-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.perm-matrix-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: var(--color-text-2);
  font-size: 13px;
  cursor: pointer;
}

.perm-matrix-chip:hover {
  border-color: var(--color-primary-light-3);
  color: var(--color-text-1);
}

.perm-matrix-chip.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
  color: rgb(var(--primary-6));
}

.perm-matrix-chip-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.perm-matrix-chip.is-active .perm-matrix-chip-count {
  color: rgb(var(--primary-6));
}

.perm-matrix-alert {
  margin-bottom: 16px;
}

.perm-matrix-empty {
  padding: 12px 0;
}

.perm-matrix-group {
  width: 100%;
  margin-bottom: 18px;
}

.perm-matrix-group:last-child {
  margin-bottom: 0;
}

.perm-matrix-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.perm-matrix-group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.perm-matrix-group-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.perm-matrix-grid {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 10px;
}

.perm-matrix-grid.is-dense {
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
}

.perm-matrix-cell {
  min-width: 0;
}

.perm-matrix-cell :deep(.arco-tooltip) {
  display: block;
  width: 100%;
}

.perm-matrix-tile {
  width: 100%;
  box-sizing: border-box;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: default;
  min-width: 0;
}

.perm-matrix-tile-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
  line-height: 1.4;
}

.perm-matrix-tile-code {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--color-text-3);
  word-break: break-all;
}

.perm-matrix-tile-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 8px;
}

@media (max-width: 768px) {
  .perm-matrix-grid,
  .perm-matrix-grid.is-dense {
    grid-template-columns: 1fr;
  }

  .perm-matrix-search {
    max-width: none;
  }
}
</style>

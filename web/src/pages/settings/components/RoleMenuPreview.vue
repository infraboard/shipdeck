<template>
  <div class="role-menu-preview">
    <p v-if="description" class="role-menu-preview-desc">{{ description }}</p>
    <a-alert
      v-if="wildcard"
      type="warning"
      class="role-menu-preview-alert"
      :closable="false"
    >
      通配能力 <code>*</code>：投影为全部导航入口。
    </a-alert>

    <div v-if="systemCards.length" class="role-menu-preview-grid">
      <article
        v-for="sys in systemCards"
        :key="sys.key"
        class="role-menu-preview-card"
        :class="{ 'is-empty': !sys.count }"
      >
        <header class="role-menu-preview-card-head">
          <h4 class="role-menu-preview-card-title">{{ sys.title }}</h4>
          <span class="role-menu-preview-card-count">{{ sys.count }} 项</span>
        </header>

        <p v-if="sys.emptyHint" class="role-menu-preview-empty-hint">
          {{ sys.emptyHint }}
        </p>

        <div
          v-else
          class="role-menu-preview-card-body"
          @wheel="onCardBodyWheel"
        >
          <section
            v-for="(sec, idx) in sys.sections"
            :key="`${sys.key}-${sec.title || 'root'}-${idx}`"
            class="role-menu-preview-section"
          >
            <div v-if="sec.title" class="role-menu-preview-section-title">
              {{ sec.title }}
            </div>
            <div class="role-menu-preview-tiles">
              <div
                v-for="item in sec.items"
                :key="item.key"
                class="role-menu-preview-tile"
              >
                <span class="role-menu-preview-tile-name">{{ item.title }}</span>
                <code v-if="item.perm" class="role-menu-preview-tile-perm">{{ item.perm }}</code>
              </div>
            </div>
          </section>
        </div>
      </article>
    </div>

    <div v-else class="role-menu-preview-empty">
      <a-empty :description="emptyText" />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  /** /authz/me 或 PreviewUI 的 menu_tree */
  menuTree: { type: Array, default: () => [] },
  /** 兼容旧扁平 visible_menus */
  menus: { type: Array, default: () => [] },
  wildcard: { type: Boolean, default: false },
  description: { type: String, default: '' },
  emptyText: {
    type: String,
    default: '当前能力不会投影出业务导航（仅工作台/项目等基础入口，或空包）',
  },
})

const ORDER = ['DashBoard', 'project', 'flow', 'mdeploy', 'cmdb', 'settings', 'profile', 'other']

function countLeaves(menus = []) {
  let n = 0
  const walk = (list) => {
    for (const m of list || []) {
      if (m.children?.length) walk(m.children)
      else n += 1
    }
  }
  walk(menus)
  return n
}

function collectLeaves(menus = [], out = []) {
  for (const m of menus || []) {
    if (!m) continue
    if (m.children?.length) collectLeaves(m.children, out)
    else {
      out.push({
        key: m.key || m.perm || m.title,
        title: m.title || m.display_name || m.code || m.key,
        perm: m.perm || m.code || '',
      })
    }
  }
  return out
}

function buildSectionsFromMenus(menus = []) {
  const sections = []
  const loose = []
  for (const m of menus || []) {
    if (!m) continue
    if (m.children?.length) {
      sections.push({
        title: m.title || m.key,
        items: collectLeaves(m.children),
      })
    } else {
      loose.push({
        key: m.key || m.perm || m.title,
        title: m.title || m.key,
        perm: m.perm || '',
      })
    }
  }
  if (loose.length) sections.unshift({ title: '', items: loose })
  return sections.filter((s) => s.items.length)
}

function buildCardsFromTree(tree = []) {
  return tree
    .filter(
      (s) => s?.key && (s.always_visible || (s.menus || []).length || s.key === 'DashBoard'),
    )
    .map((sys) => {
      const menus = sys.menus || []
      const count = countLeaves(menus)
      return {
        key: sys.key,
        title: sys.title || sys.key,
        count,
        emptyHint: count ? '' : '仅顶栏入口',
        sections: count ? buildSectionsFromMenus(menus) : [],
      }
    })
    .sort((a, b) => {
      const ia = ORDER.indexOf(a.key)
      const ib = ORDER.indexOf(b.key)
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib)
    })
}

function buildCardsFromLegacy(menus = []) {
  const map = new Map()
  for (const item of menus || []) {
    if (!item?.code) continue
    const key = item.group || 'other'
    const label = item.group_label || key
    if (!map.has(key)) map.set(key, { key, title: label, items: [] })
    map.get(key).items.push({
      key: item.code,
      title: item.display_name || item.code,
      perm: item.code,
    })
  }
  return [...map.values()]
    .map((g) => ({
      key: g.key,
      title: g.title,
      count: g.items.length,
      emptyHint: '',
      sections: [{ title: '', items: g.items }],
    }))
    .sort((a, b) => {
      const ia = ORDER.indexOf(a.key)
      const ib = ORDER.indexOf(b.key)
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib)
    })
}

const systemCards = computed(() => {
  const fromTree = buildCardsFromTree(props.menuTree || [])
  if (fromTree.length) return fromTree
  return buildCardsFromLegacy(props.menus || [])
})

/** 内层滚到顶/底时把滚轮交给外层页面，避免嵌套滚动卡住 */
const onCardBodyWheel = (event) => {
  const el = event.currentTarget
  if (!el) return
  const delta = event.deltaY
  if (!delta) return

  const atTop = el.scrollTop <= 0
  const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 1
  const shouldChain = (delta < 0 && atTop) || (delta > 0 && atBottom)
  if (!shouldChain) return

  const page =
    el.closest('.scrollable-content') ||
    el.closest('.content-scroll-wrapper') ||
    document.scrollingElement ||
    document.documentElement
  if (page) page.scrollTop += delta
}
</script>

<style scoped>
.role-menu-preview {
  width: 100%;
  min-width: 0;
}

.role-menu-preview-desc {
  margin: 0 0 14px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.role-menu-preview-alert {
  margin-bottom: 14px;
}

.role-menu-preview-empty {
  padding: 8px 0 4px;
}

.role-menu-preview-grid {
  display: grid;
  width: 100%;
  /* auto-fit：折叠空轨，少卡片时横向拉满；多域并排 */
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
  gap: 12px;
  align-items: stretch;
}

.role-menu-preview-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  min-width: 0;
  min-height: 0;
  max-height: 300px;
  box-sizing: border-box;
  padding: 14px 16px 12px;
  background: var(--color-bg-2);
  border: 1px solid var(--color-border-2);
  overflow: hidden;
}

.role-menu-preview-card.is-empty {
  background: var(--color-fill-1);
  max-height: none;
}

.role-menu-preview-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-shrink: 0;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--color-border-1);
}

.role-menu-preview-card-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.3;
}

.role-menu-preview-card-count {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 500;
  color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
  padding: 2px 8px;
  border: 1px solid var(--color-primary-light-3);
}

.role-menu-preview-empty-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.role-menu-preview-card-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  flex: 1 1 auto;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
  /* 触底/顶后把滚轮还给页面，避免卡住外层滚动 */
  overscroll-behavior: auto;
}

.role-menu-preview-section-title {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
  letter-spacing: 0.02em;
}

.role-menu-preview-tiles {
  display: grid;
  width: 100%;
  grid-template-columns: 1fr;
  gap: 8px;
}

.role-menu-preview-tile {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding: 8px 10px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-1);
}

.role-menu-preview-tile-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
  line-height: 1.35;
  word-break: break-word;
}

.role-menu-preview-tile-perm {
  font-size: 11px;
  line-height: 1.35;
  color: var(--color-text-3);
  word-break: break-all;
}

@media (min-width: 720px) {
  .role-menu-preview-tiles {
    grid-template-columns: repeat(auto-fill, minmax(148px, 1fr));
  }
}
</style>

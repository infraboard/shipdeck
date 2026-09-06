<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
            <a-tag v-if="isBuiltin" color="purple" size="medium">系统内置</a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mcenter.role:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button
                type="primary"
                :disabled="disabled"
                :loading="submitting"
                @click="handleSubmit"
              >
                {{ editMode ? '保存更改' : '创建角色' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <!-- 基础信息 -->
        <div class="form-card page-panel">
          <div class="form-section-title">基础信息</div>
          <p class="form-section-lead">定义角色身份与作用范围；能力勾选在下方矩阵中完成。</p>
          <a-form :model="form" layout="vertical" class="role-form">
            <div class="form-grid">
              <a-form-item
                label="角色名称"
                field="name"
                :rules="[{ required: true, message: '请输入角色名称' }]"
              >
                <a-input
                  v-model="form.name"
                  placeholder="例如：developer，创建后不可修改"
                  allow-clear
                  :disabled="editMode"
                />
              </a-form-item>

              <a-form-item
                label="显示名称"
                field="display_name"
                :rules="[{ required: true, message: '请输入显示名称' }]"
              >
                <a-input
                  v-model="form.display_name"
                  placeholder="例如：开发人员"
                  allow-clear
                />
              </a-form-item>

              <a-form-item
                class="is-full"
                label="角色描述"
                field="description"
                :rules="[{ required: true, message: '请输入角色描述' }]"
              >
                <a-textarea
                  v-model="form.description"
                  placeholder="用一句话说明这个角色适合谁、能做什么"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>

              <a-form-item
                class="is-full"
                label="作用域"
                field="scope"
                :rules="[{ required: true, message: '请选择作用域' }]"
              >
                <div class="scope-cards" :class="{ 'is-disabled': editMode }">
                  <button
                    v-for="opt in scopeOptions"
                    :key="opt.value"
                    type="button"
                    class="scope-card"
                    :class="{ 'is-active': form.scope === opt.value }"
                    :disabled="editMode"
                    @click="form.scope = opt.value"
                  >
                    <div class="scope-card-head">
                      <span class="scope-card-title">{{ opt.title }}</span>
                      <a-tag v-if="form.scope === opt.value" size="small" color="purple">
                        当前
                      </a-tag>
                    </div>
                    <p class="scope-card-desc">{{ opt.desc }}</p>
                  </button>
                </div>
              </a-form-item>

              <a-form-item label="标签" field="labels">
                <LabelsEditor ref="labelsEditorRef" v-model="form.labels" />
              </a-form-item>

              <a-form-item label="启用状态" field="enabled">
                <div class="enabled-row">
                  <a-switch v-model="form.enabled" />
                  <span class="enabled-hint">
                    {{ form.enabled ? '启用后可被授权绑定' : '停用后不可再新绑定' }}
                  </span>
                </div>
              </a-form-item>
            </div>
          </a-form>
        </div>

        <!-- 能力 + 导航预览 -->
        <div class="role-workbench">
          <div class="form-card page-panel perm-card">
            <div class="panel-head">
              <div class="panel-head-main">
                <div class="panel-title-row">
                  <h2 class="panel-title">能力矩阵</h2>
                  <a-tag size="small" color="purple">已选 {{ selectedCount }}</a-tag>
                  <a-tag v-if="form.scope === 'namespace'" size="small" color="arcoblue">
                    仅空间能力
                  </a-tag>
                  <a-tag v-else size="small">仅全局能力</a-tag>
                </div>
                <p class="panel-desc">{{ permCardDesc }}</p>
              </div>
              <div v-if="!isBuiltin" class="panel-head-actions">
                <a-button @click="selectAllVisible">全选当前</a-button>
                <a-button @click="clearVisible">清空当前</a-button>
              </div>
            </div>

            <div class="perm-toolbar">
              <a-input
                v-model="permKeyword"
                allow-clear
                placeholder="搜索能力名称或编码"
                class="perm-search"
              >
                <template #prefix><icon-search /></template>
              </a-input>
              <div class="domain-chips">
                <button
                  type="button"
                  class="domain-chip"
                  :class="{ 'is-active': activeDomain === 'all' }"
                  @click="activeDomain = 'all'"
                >
                  全部
                  <span class="domain-chip-count">{{ visiblePerms.length }}</span>
                </button>
                <button
                  v-for="group in permGroups"
                  :key="group.domain"
                  type="button"
                  class="domain-chip"
                  :class="{ 'is-active': activeDomain === group.domain }"
                  @click="activeDomain = group.domain"
                >
                  {{ group.label }}
                  <span class="domain-chip-count">{{ group.items.length }}</span>
                </button>
              </div>
            </div>

            <a-spin :loading="permLoading" class="perm-spin">
              <a-alert
                v-if="selectedPerms.includes('*')"
                type="warning"
                class="perm-wildcard-alert"
                :closable="false"
              >
                该角色持有通配能力 <code>*</code>（超管），等价于全部权限。
              </a-alert>

              <div v-if="filteredGroups.length === 0" class="perm-empty">
                <a-empty :description="permEmptyText" />
              </div>

              <div
                v-for="group in filteredGroups"
                :key="group.domain"
                class="perm-group"
              >
                <div class="perm-group-head">
                  <span class="perm-group-title">{{ group.label }}</span>
                  <span class="perm-group-meta">
                    {{ selectedInGroup(group) }}/{{ group.items.length }}
                  </span>
                </div>
                <div class="perm-tile-grid">
                  <div
                    v-for="item in group.items"
                    :key="item.code"
                    class="perm-tile"
                    :class="{
                      'is-checked': selectedPerms.includes(item.code),
                      'is-readonly': isBuiltin,
                    }"
                    role="checkbox"
                    :aria-checked="selectedPerms.includes(item.code)"
                    :tabindex="isBuiltin ? -1 : 0"
                    @click="togglePerm(item.code, !selectedPerms.includes(item.code))"
                    @keydown.enter.prevent="togglePerm(item.code, !selectedPerms.includes(item.code))"
                    @keydown.space.prevent="togglePerm(item.code, !selectedPerms.includes(item.code))"
                  >
                    <a-checkbox
                      :model-value="selectedPerms.includes(item.code)"
                      :disabled="isBuiltin"
                      @click.stop
                      @change="(checked) => togglePerm(item.code, checked)"
                    />
                    <div class="perm-tile-body">
                      <div class="perm-tile-title">
                        {{ item.display_name || item.code }}
                      </div>
                      <code class="perm-tile-code">{{ item.code }}</code>
                      <div class="perm-tile-tags">
                        <a-tag v-if="item.sensitive" size="small" color="red">敏感</a-tag>
                        <a-tag
                          v-if="item.scope === 'namespace'"
                          size="small"
                          color="arcoblue"
                        >
                          空间
                        </a-tag>
                        <a-tag v-else size="small">全局</a-tag>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </a-spin>
          </div>

          <aside class="form-card page-panel preview-card">
            <div class="panel-head">
              <div class="panel-head-main">
                <div class="panel-title-row">
                  <h2 class="panel-title">可见导航</h2>
                  <a-tag size="small">{{ menuLeafCountLabel }}</a-tag>
                </div>
                <p class="panel-desc">
                  勾选能力后实时投影，与侧栏同源；菜单不可单独勾选。
                </p>
              </div>
            </div>
            <a-spin :loading="menuPreviewLoading">
              <RoleMenuPreview
                :menu-tree="menuTree"
                :menus="visibleMenus"
                :wildcard="selectedPerms.includes('*')"
                empty-text="尚未勾选会投影到导航的能力"
              />
            </a-spin>
          </aside>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconSearch } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import LabelsEditor from '@/pages/project/components/LabelsEditor.vue'
import RoleMenuPreview from '@/pages/settings/components/RoleMenuPreview.vue'
import { ensurePermissionCatalog, permDomainLabel } from '@/utils/perm'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'RoleList' })
const loading = ref(false)
const permLoading = ref(false)
const menuPreviewLoading = ref(false)
const submitting = ref(false)
const labelsEditorRef = ref(null)
const roleId = computed(() => route.params.id)
const editMode = computed(() => !!roleId.value)

const form = ref({
  name: '',
  display_name: '',
  description: '',
  scope: 'global',
  labels: {},
  enabled: true,
})

const allPerms = ref([])
const selectedPerms = ref([])
const visibleMenus = ref([])
const menuTree = ref([])
const permKeyword = ref('')
const activeDomain = ref('all')
let previewTimer = null

const scopeOptions = [
  {
    value: 'global',
    title: '全局角色',
    desc: '绑定平台级能力，跨空间生效（如用户、角色、个人中心）。',
  },
  {
    value: 'namespace',
    title: '空间角色',
    desc: '仅绑定空间资源能力，需加入空间后才会生效。',
  },
]

const isBuiltin = computed(() => form.value.labels?.builtin === 'true')

const visiblePerms = computed(() => {
  const scope = form.value.scope || 'global'
  return (allPerms.value || []).filter((p) => {
    if (!p?.code || p.code === '*') return false
    if (isBuiltin.value) return true
    if (p.sensitive) return false
    if (scope === 'namespace') return p.scope === 'namespace'
    return p.scope === 'global'
  })
})

const permGroups = computed(() => {
  const map = new Map()
  for (const item of visiblePerms.value) {
    const domain = item.domain || 'other'
    if (!map.has(domain)) {
      map.set(domain, {
        domain,
        label: permDomainLabel(item.code) || domain,
        items: [],
      })
    }
    map.get(domain).items.push(item)
  }
  return [...map.values()]
    .map((g) => ({
      ...g,
      items: g.items.sort((x, y) =>
        String(x.display_name || x.code).localeCompare(String(y.display_name || y.code), 'zh'),
      ),
    }))
    .sort((a, b) => String(a.label).localeCompare(String(b.label), 'zh'))
})

const filteredGroups = computed(() => {
  const kw = permKeyword.value.trim().toLowerCase()
  return permGroups.value
    .filter((g) => activeDomain.value === 'all' || g.domain === activeDomain.value)
    .map((g) => {
      if (!kw) return g
      return {
        ...g,
        items: g.items.filter((item) => {
          const code = String(item.code || '').toLowerCase()
          const name = String(item.display_name || '').toLowerCase()
          return code.includes(kw) || name.includes(kw)
        }),
      }
    })
    .filter((g) => g.items.length > 0)
})

const selectedCount = computed(() => {
  if (selectedPerms.value.includes('*')) return '∞'
  return selectedPerms.value.length
})

const selectedSet = computed(() => new Set(selectedPerms.value))

const permCardDesc = computed(() => {
  if (isBuiltin.value) return '内置角色能力由系统 Ensure，只读展示'
  if (form.value.scope === 'namespace') {
    return '空间角色只能勾选「空间」能力，不可勾选平台全局能力'
  }
  return '全局角色只能勾选全局能力，不可勾选空间资源能力'
})

const permEmptyText = computed(() => {
  if (permKeyword.value.trim() || activeDomain.value !== 'all') {
    return '没有匹配的能力，试试清空筛选'
  }
  return '暂无可用能力点'
})

const menuLeafCountLabel = computed(() => {
  if (selectedPerms.value.includes('*')) return '全部'
  const n = countMenuLeaves(menuTree.value)
  if (n) return `${n} 项`
  const flat = visibleMenus.value.length
  return flat ? `${flat} 项` : '0 项'
})

const heroTitle = computed(() => {
  if (editMode.value) {
    return form.value.display_name.trim() || form.value.name.trim() || '编辑角色'
  }
  return '新建角色'
})

const heroDesc = computed(() => {
  if (editMode.value) {
    return isBuiltin.value
      ? '更新展示信息；能力矩阵由系统维护'
      : '更新展示信息与能力矩阵；角色名称与作用域不可修改'
  }
  return '创建自定义角色：先定作用域，再勾选能力；右侧实时预览可见导航'
})

const submitBlockReason = computed(() => {
  if (!editMode.value && !form.value.name.trim()) return '请填写角色名称'
  if (!form.value.display_name.trim()) return '请填写显示名称'
  if (!form.value.description.trim()) return '请填写角色描述'
  if (!isBuiltin.value && selectedPerms.value.length === 0) {
    return '请至少勾选一个能力点'
  }
  return ''
})

function countMenuLeaves(tree = []) {
  let n = 0
  const walk = (menus) => {
    for (const m of menus || []) {
      if (m.children?.length) walk(m.children)
      else n += 1
    }
  }
  for (const s of tree || []) walk(s.menus)
  return n
}

function selectedInGroup(group) {
  return (group.items || []).filter((item) => selectedSet.value.has(item.code)).length
}

const togglePerm = (code, checked) => {
  if (isBuiltin.value) return
  const set = new Set(selectedPerms.value)
  if (checked) set.add(code)
  else set.delete(code)
  selectedPerms.value = [...set]
}

const loadPermissionsCatalog = async () => {
  try {
    permLoading.value = true
    await ensurePermissionCatalog()
    const data = await API.mcenter.PermissionList({ page_size: 500, page_number: 1 })
    allPerms.value = data?.items || []
  } catch {
    allPerms.value = []
  } finally {
    permLoading.value = false
  }
}

const loadRolePermissions = async () => {
  if (!editMode.value) return
  try {
    const data = await API.mcenter.RolePermissions(roleId.value)
    selectedPerms.value = [...(data?.perm_codes || [])]
    visibleMenus.value = [...(data?.visible_menus || [])]
    menuTree.value = [...(data?.menu_tree || [])]
  } catch {
    selectedPerms.value = []
    visibleMenus.value = []
    menuTree.value = []
  }
}

const refreshMenuPreview = async () => {
  try {
    menuPreviewLoading.value = true
    const data = await API.mcenter.AuthzUIPreview({ perm_codes: selectedPerms.value })
    visibleMenus.value = [...(data?.visible_menus || [])]
    menuTree.value = [...(data?.menu_tree || [])]
  } catch {
    visibleMenus.value = []
    menuTree.value = []
  } finally {
    menuPreviewLoading.value = false
  }
}

const scheduleMenuPreview = () => {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(() => {
    refreshMenuPreview()
  }, 280)
}

watch(
  selectedPerms,
  () => {
    scheduleMenuPreview()
  },
  { deep: true },
)

watch(
  () => form.value.scope,
  () => {
    activeDomain.value = 'all'
    permKeyword.value = ''
    if (isBuiltin.value) return
    const allow = new Set(visiblePerms.value.map((p) => p.code))
    selectedPerms.value = selectedPerms.value.filter((c) => allow.has(c))
  },
)

const loadDetail = async () => {
  if (!editMode.value) return
  try {
    loading.value = true
    const data = await API.mcenter.RoleDetail(roleId.value)
    form.value = {
      name: data.name || '',
      display_name: data.display_name || data.name || '',
      description: data.description || '',
      scope: data.scope || 'global',
      labels: { ...(data.labels || {}) },
      enabled: data.enabled !== false,
    }
  } finally {
    loading.value = false
  }
}

const selectAllVisible = () => {
  const codes = new Set(selectedPerms.value)
  const source =
    activeDomain.value === 'all' && !permKeyword.value.trim()
      ? visiblePerms.value
      : filteredGroups.value.flatMap((g) => g.items)
  source.forEach((p) => codes.add(p.code))
  selectedPerms.value = [...codes]
}

const clearVisible = () => {
  const source =
    activeDomain.value === 'all' && !permKeyword.value.trim()
      ? visiblePerms.value
      : filteredGroups.value.flatMap((g) => g.items)
  const drop = new Set(source.map((p) => p.code))
  selectedPerms.value = selectedPerms.value.filter((c) => !drop.has(c))
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  const labelError = labelsEditorRef.value?.validate?.()
  if (labelError) {
    Message.error(labelError)
    return
  }

  try {
    submitting.value = true
    let id = Number(roleId.value)
    if (editMode.value) {
      await API.mcenter.UpdateRole({
        id,
        display_name: form.value.display_name.trim(),
        description: form.value.description.trim(),
        labels: form.value.labels || {},
        enabled: form.value.enabled,
      })
    } else {
      const created = await API.mcenter.CreateRole({
        name: form.value.name.trim(),
        display_name: form.value.display_name.trim(),
        description: form.value.description.trim(),
        scope: form.value.scope || 'global',
        labels: form.value.labels || {},
        enabled: form.value.enabled,
      })
      id = created?.id
    }

    if (!isBuiltin.value && id) {
      await API.mcenter.SetRolePermissions(id, { perm_codes: selectedPerms.value })
    }

    Message.success(editMode.value ? '角色已更新' : '角色创建成功')
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadPermissionsCatalog(), loadDetail()])
  await loadRolePermissions()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.form-spin :deep(.arco-spin),
.form-spin :deep(.arco-spin-children) {
  display: block;
  width: 100%;
}

.detail-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-section-title {
  margin: 0 0 6px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-lead {
  margin: 0 0 16px;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.role-form :deep(.arco-form-item-label) {
  font-weight: 500;
}

.scope-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.scope-cards.is-disabled {
  opacity: 0.85;
}

.scope-card {
  text-align: left;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.scope-card:hover:not(:disabled) {
  border-color: var(--color-primary-light-3);
}

.scope-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.scope-card:disabled {
  cursor: not-allowed;
}

.scope-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.scope-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.scope-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.enabled-row {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 32px;
}

.enabled-hint {
  font-size: 13px;
  color: var(--color-text-3);
}

.role-workbench {
  display: grid;
  grid-template-columns: minmax(0, 1.7fr) minmax(280px, 0.9fr);
  gap: 16px;
  align-items: start;
}

.preview-card {
  position: sticky;
  top: 76px;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--color-border-2);
}

.panel-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.panel-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.panel-desc {
  margin: 6px 0 0;
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.panel-head-actions {
  display: flex;
  flex-shrink: 0;
  gap: 8px;
}

.perm-toolbar {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}

.perm-search {
  max-width: 360px;
}

.domain-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.domain-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  color: var(--color-text-2);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease, color 0.15s ease;
}

.domain-chip:hover {
  border-color: var(--color-primary-light-3);
  color: var(--color-text-1);
}

.domain-chip.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
  color: rgb(var(--primary-6));
}

.domain-chip-count {
  font-size: 12px;
  color: var(--color-text-3);
}

.domain-chip.is-active .domain-chip-count {
  color: rgb(var(--primary-6));
}

.perm-wildcard-alert {
  margin-bottom: 16px;
}

.perm-spin {
  display: block;
  width: 100%;
}

.perm-spin :deep(.arco-spin),
.perm-spin :deep(.arco-spin-children) {
  display: block;
  width: 100%;
}

.perm-empty {
  padding: 24px 0 8px;
}

.perm-group {
  width: 100%;
  margin-bottom: 20px;
}

.perm-group:last-child {
  margin-bottom: 0;
}

.perm-group-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
}

.perm-group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.perm-group-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

/* 能力横排；spin 子节点须占满宽度，否则 auto-fill 会塌成单列 */
.perm-tile-grid {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}

.perm-tile {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
  margin: 0;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.perm-tile:hover {
  border-color: var(--color-primary-light-3);
}

.perm-tile.is-checked {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.perm-tile.is-readonly {
  cursor: default;
}

.perm-tile-body {
  min-width: 0;
  flex: 1;
}

.perm-tile-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
  line-height: 1.4;
}

.perm-tile-code {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--color-text-3);
  word-break: break-all;
}

.perm-tile-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 8px;
}

@media (max-width: 1100px) {
  .role-workbench {
    grid-template-columns: 1fr;
  }

  .preview-card {
    position: static;
  }
}

@media (max-width: 768px) {
  .form-grid,
  .scope-cards,
  .perm-tile-grid {
    grid-template-columns: 1fr;
  }

  .panel-head {
    flex-direction: column;
  }

  .perm-search {
    max-width: none;
  }
}
</style>

<template>
  <a-modal
    :visible="visible"
    title="选择 Agent 环境"
    :width="920"
    unmount-on-close
    modal-class="agent-env-picker-modal"
    :popup-container="popupContainer"
    :style="modalZIndex != null ? { zIndex: modalZIndex } : undefined"
    @cancel="close"
    @update:visible="(v) => emit('update:visible', v)"
  >
    <p class="picker-lead">
      按 <code>env_name</code> 环境标签浏览 Agent，确认后写入表单。仅展示已注册 Agent 的有效标签，避免手填无效值。
    </p>

    <div class="picker-toolbar">
      <a-input-search
        v-model="keyword"
        placeholder="搜索环境标签或 Agent 名称"
        allow-clear
        class="picker-search"
      />
      <a-select v-model="statusFilter" :popup-container="popupContainer" style="width: 132px">
        <a-option value="all">全部状态</a-option>
        <a-option value="online">仅在线</a-option>
        <a-option value="offline">仅离线</a-option>
      </a-select>
      <a-button :loading="loading" @click="loadAgents">
        <template #icon><icon-refresh /></template>
        刷新
      </a-button>
    </div>

    <a-spin :loading="loading" class="picker-spin">
      <div v-if="filteredGroups.length" class="picker-body">
        <aside class="tag-panel page-panel">
          <div class="panel-head">
            <span class="panel-title">环境标签</span>
            <a-tag size="small">{{ filteredGroups.length }}</a-tag>
          </div>
          <div class="tag-list">
            <button
              v-for="group in filteredGroups"
              :key="group.env"
              type="button"
              class="tag-card"
              :class="{
                selected: selectedEnv === group.env,
                disabled: !group.hasOnline,
              }"
              @click="selectEnv(group.env)"
            >
              <div class="tag-card-top">
                <a-tag color="arcoblue" size="medium">{{ group.env }}</a-tag>
                <span v-if="!group.hasOnline" class="tag-warn">无在线</span>
              </div>
              <div class="tag-card-meta">
                <span class="online">{{ group.onlineCount }} 在线</span>
                <span class="sep">/</span>
                <span>{{ group.total }} 总计</span>
              </div>
            </button>
          </div>
        </aside>

        <section class="agent-panel page-panel">
          <div class="panel-head">
            <span class="panel-title">标签下 Agent</span>
            <span v-if="selectedGroup" class="panel-sub">
              {{ selectedGroup.env }} · {{ selectedGroup.total }} 个
            </span>
          </div>
          <a-table
            v-if="selectedGroup"
            :columns="columns"
            :data="selectedGroup.agents"
            :pagination="false"
            row-key="id"
            size="small"
            class="agent-table"
          >
            <template #name="{ record }">
              <div class="name-cell">
                <span class="name-text">{{ record.name }}</span>
                <span v-if="record.description" class="desc-text">{{ record.description }}</span>
              </div>
            </template>
            <template #status="{ record }">
              <a-tag :color="agentStatusColor(record.status)" size="small">
                {{ agentStatusLabel(record.status) }}
              </a-tag>
            </template>
            <template #features="{ record }">
              <a-space v-if="record.features?.length" :size="4" wrap>
                <a-tag v-for="feat in record.features" :key="feat" size="small">
                  {{ feat }}
                </a-tag>
              </a-space>
              <span v-else class="muted">-</span>
            </template>
            <template #enabled="{ record }">
              <a-tag :color="record.enabled ? 'green' : 'gray'" size="small">
                {{ record.enabled ? '已启用' : '已禁用' }}
              </a-tag>
            </template>
          </a-table>
          <a-empty v-else description="请从左侧选择环境标签" />
        </section>
      </div>

      <a-empty v-else-if="!loading" description="暂无符合筛选条件的 Agent 环境标签">
        <template v-if="noEnvCount" #image>
          <span />
        </template>
        <p v-if="noEnvCount" class="no-env-hint">
          另有 {{ noEnvCount }} 个 Agent 未配置环境标签，请先在 Agent 管理中补充「环境标签」。
        </p>
      </a-empty>
    </a-spin>

    <template #footer>
      <ModalSubmitFooter
        ok-text="确认选择"
        :block-reason="confirmBlockReason"
        @ok="confirm"
        @cancel="close"
      />
    </template>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import { useEditorPopupContainer, useEditorPopupZIndex } from '@/composables/useEditorOverlay'
import {
  agentStatusColor,
  agentStatusLabel,
  fetchAgentList,
  filterAgentGroups,
  groupAgentsByEnv,
} from '@/utils/agentEnv'
import { ensureAgentCatalog } from '@/utils/agent'

const props = defineProps({
  visible: { type: Boolean, default: false },
  modelValue: { type: String, default: '' },
})

const emit = defineEmits(['update:visible', 'update:modelValue', 'confirm'])

const popupContainer = useEditorPopupContainer()
const modalZIndex = useEditorPopupZIndex()

const loading = ref(false)
const keyword = ref('')
const statusFilter = ref('all')
const selectedEnv = ref('')
const allGroups = ref([])
const noEnvCount = ref(0)

const columns = [
  { title: '名称', slotName: 'name', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'status', width: 88 },
  { title: '特性', slotName: 'features', width: 180 },
  { title: '启用', slotName: 'enabled', width: 88 },
]

const filteredGroups = computed(() =>
  filterAgentGroups(allGroups.value, {
    keyword: keyword.value,
    status: statusFilter.value,
  }),
)

const selectedGroup = computed(
  () => filteredGroups.value.find((group) => group.env === selectedEnv.value) || null,
)

const confirmBlockReason = computed(() => {
  if (!selectedEnv.value) return '请选择一个环境标签'
  if (!selectedGroup.value?.hasOnline) return '该环境标签下无在线 Agent，请选择其他标签'
  return ''
})

const close = () => {
  emit('update:visible', false)
}

const selectEnv = (env) => {
  selectedEnv.value = env
}

const syncSelection = () => {
  const current = String(props.modelValue || '').trim()
  const matched = filteredGroups.value.find((group) => group.env === current)
  if (matched) {
    selectedEnv.value = matched.env
    return
  }
  const firstOnline = filteredGroups.value.find((group) => group.hasOnline)
  selectedEnv.value = firstOnline?.env || filteredGroups.value[0]?.env || ''
}

const loadAgents = async () => {
  try {
    loading.value = true
    await ensureAgentCatalog()
    const items = await fetchAgentList()
    const grouped = groupAgentsByEnv(items)
    allGroups.value = grouped.groups
    noEnvCount.value = grouped.noEnvAgents.length
    syncSelection()
    if (grouped.noEnvAgents.length) {
      Message.warning(`${grouped.noEnvAgents.length} 个 Agent 未配置环境标签，未纳入选项`)
    }
  } catch (error) {
    allGroups.value = []
    noEnvCount.value = 0
    Message.error(error?.message || '加载 Agent 失败')
  } finally {
    loading.value = false
  }
}

const confirm = () => {
  if (confirmBlockReason.value) return
  emit('update:modelValue', selectedEnv.value)
  emit('confirm', selectedEnv.value)
  close()
}

watch(
  () => props.visible,
  (visible) => {
    if (!visible) return
    keyword.value = ''
    statusFilter.value = 'all'
    selectedEnv.value = String(props.modelValue || '').trim()
    loadAgents()
  },
)

watch(filteredGroups, () => {
  if (!props.visible) return
  if (selectedEnv.value && filteredGroups.value.some((group) => group.env === selectedEnv.value)) {
    return
  }
  syncSelection()
})
</script>

<style scoped>
.picker-lead {
  margin: 0 0 14px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-3);
}

.picker-lead code {
  font-size: 12px;
}

.picker-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
}

.picker-search {
  flex: 1;
  min-width: 0;
}

.picker-spin {
  display: block;
  width: 100%;
}

.picker-body {
  display: flex;
  gap: 12px;
  min-height: 360px;
}

.tag-panel {
  width: 280px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  min-height: 360px;
}

.agent-panel {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  min-height: 360px;
}

.panel-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--color-border-1);
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.panel-sub {
  font-size: 12px;
  color: var(--color-text-3);
}

.tag-list {
  flex: 1;
  overflow: auto;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.tag-card {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.tag-card:hover {
  border-color: rgb(var(--primary-4));
}

.tag-card.selected {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 0 0 1px rgb(var(--primary-6));
}

.tag-card.disabled {
  opacity: 0.72;
}

.tag-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 6px;
}

.tag-warn {
  font-size: 11px;
  color: rgb(var(--orange-6));
}

.tag-card-meta {
  font-size: 12px;
  color: var(--color-text-3);
}

.tag-card-meta .online {
  color: rgb(var(--green-6));
}

.tag-card-meta .sep {
  margin: 0 4px;
}

.agent-table {
  flex: 1;
}

.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.name-text {
  font-weight: 500;
  color: var(--color-text-1);
}

.desc-text {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.muted {
  color: var(--color-text-3);
}

.no-env-hint {
  margin: 8px 0 0;
  font-size: 13px;
  color: var(--color-text-3);
}

:deep(.agent-env-picker-modal .arco-modal-body) {
  padding-bottom: 12px;
}

:deep(.agent-env-picker-modal .arco-modal-footer) {
  padding-top: 0;
}
</style>

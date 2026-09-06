<template>
  <a-modal
    :visible="visible"
    :title="modalTitle"
    :footer="false"
    unmount-on-close
    width="820px"
    @cancel="emit('update:visible', false)"
  >
    <a-spin :loading="loading" style="width: 100%">
      <template v-if="revisionData">
        <div class="rev-meta">
          <span v-if="revisionData.change_summary">{{ revisionData.change_summary }}</span>
          <span class="rev-meta-sub">
            {{ revisionData.create_by || '-' }} · {{ revisionData.create_at || '-' }}
          </span>
        </div>

        <template v-if="kind === 'env'">
          <a-table
            v-if="(revisionData.env_entries || []).length"
            :columns="envColumns"
            :data="revisionData.env_entries"
            :pagination="false"
            row-key="key"
            size="small"
          >
            <template #value_mode="{ record }">
              {{ configValueModeLabel(record.value_mode) }}
            </template>
            <template #remark="{ record }">
              <span :class="{ 'is-muted': !record.remark }">{{ record.remark || '-' }}</span>
            </template>
            <template #value="{ record }">
              <template v-if="record.value_mode === 'secret'">
                <code>{{ record.secret_name }}</code>
              </template>
              <template v-else>{{ record.value || '-' }}</template>
            </template>
            <template #enabled="{ record }">
              <a-tag size="small" :color="record.enabled !== false ? 'green' : 'gray'">
                {{ record.enabled !== false ? '启用' : '停用' }}
              </a-tag>
            </template>
          </a-table>
          <a-empty v-else description="该版本无环境变量" />
        </template>

        <template v-else>
          <div class="file-meta">
            <span>格式：{{ configFileFormatLabel(revisionData.file_format) }}</span>
            <span v-if="fileEntries.length > 1" class="file-meta-count">
              · {{ fileEntries.length }} 个文件
            </span>
          </div>

          <template v-if="fileEntries.length > 1">
            <a-collapse :bordered="false" expand-icon-position="right" class="file-entries-collapse">
              <a-collapse-item
                v-for="(entry, index) in fileEntries"
                :key="entry.mount_path || index"
                :name="String(index)"
              >
                <template #header>
                  <div class="file-entry-collapse-header">
                    <span class="file-entry-index">{{ index + 1 }}</span>
                    <div class="file-entry-header-main">
                      <span class="file-entry-name">{{ fileEntryTitle(entry, index) }}</span>
                      <code class="file-entry-path">{{ entry.mount_path || '-' }}</code>
                    </div>
                  </div>
                </template>
                <div class="file-entry-meta">
                  权限 <code>{{ entry.file_mode || '0644' }}</code>
                </div>
                <div class="file-viewer-shell">
                  <ConfigFileCodeViewer
                    v-if="entry.content"
                    :content="entry.content"
                    :format="revisionData.file_format || 'text'"
                    :max-height="420"
                    :min-height="160"
                  />
                  <div v-else class="file-empty">（空）</div>
                </div>
              </a-collapse-item>
            </a-collapse>
          </template>

          <template v-else>
            <div v-if="fileEntries[0]" class="file-entry-meta">
              路径 <code>{{ fileEntries[0].mount_path || '-' }}</code>
              · 权限 <code>{{ fileEntries[0].file_mode || '0644' }}</code>
            </div>
            <div class="file-viewer-shell">
              <ConfigFileCodeViewer
                v-if="fileEntries[0]?.content || revisionData.file_content"
                :content="fileEntries[0]?.content || revisionData.file_content"
                :format="revisionData.file_format || 'text'"
                :max-height="420"
                :min-height="160"
              />
              <div v-else class="file-empty">（空）</div>
            </div>
          </template>
        </template>
      </template>
      <a-empty v-else-if="!loading" description="版本不存在" />
    </a-spin>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import ConfigFileCodeViewer from '@/components/ConfigFileCodeViewer.vue'
import { configFileFormatLabel, configValueModeLabel, formatConfigBlockRevision, resolveConfigBlockFileEntries } from '@/utils/deployConfig'

const props = defineProps({
  visible: { type: Boolean, default: false },
  blockId: { type: String, default: '' },
  revision: { type: Number, default: 0 },
  kind: { type: String, default: 'file' },
})

const emit = defineEmits(['update:visible'])

const loading = ref(false)
const revisionData = ref(null)

const modalTitle = computed(() =>
  props.revision ? `版本内容 · ${formatConfigBlockRevision(props.revision)}` : '版本内容',
)

const fileEntries = computed(() =>
  resolveConfigBlockFileEntries(
    revisionData.value ? { ...revisionData.value, kind: props.kind } : null,
  ),
)

const fileEntryTitle = (entry, index) => {
  const path = String(entry.mount_path || '').trim()
  if (path) {
    const base = path.split('/').filter(Boolean).pop()
    return base || `文件 ${index + 1}`
  }
  return `文件 ${index + 1}`
}

const envColumns = [
  { title: 'Key', dataIndex: 'key', width: 160 },
  { title: '说明', slotName: 'remark', ellipsis: true, tooltip: true },
  { title: '模式', slotName: 'value_mode', width: 120 },
  { title: '值', slotName: 'value' },
  { title: '状态', slotName: 'enabled', width: 90 },
]

const loadRevision = async () => {
  if (!props.blockId || !props.revision) return
  loading.value = true
  revisionData.value = null
  try {
    revisionData.value = await API.mdeploy.DescribeConfigBlockRevision(
      props.blockId,
      props.revision,
    )
  } catch (e) {
    Message.error(e?.message || '加载版本内容失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.visible, props.blockId, props.revision],
  ([vis]) => {
    if (vis) loadRevision()
  },
)
</script>

<style scoped>
.rev-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--color-text-2);
}
.rev-meta-sub {
  font-size: 12px;
  color: var(--color-text-3);
}
.file-meta {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}
.file-meta-count {
  margin-left: 4px;
}
.file-entry-meta {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}
.file-viewer-shell {
  border: 1px solid var(--color-border-2);
  overflow: hidden;
}
.file-empty {
  padding: 24px 12px;
  text-align: center;
  color: var(--color-text-3);
  font-size: 13px;
  background: var(--color-fill-1);
}
.file-entries-collapse {
  border: 1px solid var(--color-border-2);
}
.file-entries-collapse :deep(.arco-collapse-item-header) {
  padding: 10px 14px;
  background: var(--color-fill-1);
}
.file-entry-collapse-header {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.file-entry-index {
  flex: 0 0 auto;
  width: 22px;
  height: 22px;
  background: var(--color-fill-3);
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 22px;
  text-align: center;
}
.file-entry-header-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.file-entry-name {
  font-size: 13px;
  font-weight: 500;
}
.file-entry-path {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.is-muted {
  color: var(--color-text-3);
}
</style>

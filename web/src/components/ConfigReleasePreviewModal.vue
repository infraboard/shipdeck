<template>
  <a-modal
    :visible="visible"
    :title="modalTitle"
    :footer="false"
    unmount-on-close
    width="720px"
    @cancel="emit('update:visible', false)"
  >
    <a-spin :loading="loading" style="width: 100%">
      <div v-if="release" class="release-meta">
        <a-tag size="small" :color="configRolloutStatusColor(release.rollout_status)">
          {{ configRolloutStatusLabel(release.rollout_status) }}
        </a-tag>
        <span class="meta-item">来源 {{ configReleaseSourceLabel(release.source) }}</span>
        <span class="meta-item">{{ formatConfigTime(release.create_at) }}</span>
        <span v-if="release.remark" class="meta-item">{{ release.remark }}</span>
      </div>

      <section class="preview-section">
        <h4 class="preview-title">关联配置块（当时快照）</h4>
        <a-table
          v-if="attachmentRows.length"
          :columns="attachColumns"
          :data="attachmentRows"
          :pagination="false"
          row-key="block_id"
          size="small"
        >
          <template #kind="{ record }">
            {{ configBlockKindLabel(record.kind) }}
          </template>
          <template #revision="{ record }">{{ formatConfigBlockRevision(record.block_revision) }}</template>
          <template #mount="{ record }">
            <a-tooltip
              v-if="configAttachmentMountTooltip(record)"
              :content="configAttachmentMountTooltip(record)"
            >
              <span>{{ formatConfigAttachmentMountLabel(record) }}</span>
            </a-tooltip>
            <span v-else>{{ formatConfigAttachmentMountLabel(record) }}</span>
          </template>
        </a-table>
        <a-empty v-else description="该版本无关联配置块" />
      </section>

      <section class="preview-section">
        <h4 class="preview-title">生效配置（脱敏）</h4>
        <template v-if="showEnvSection || fileEntries.length">
          <div v-if="showEnvSection">
            <div v-if="envEntries.length" class="kv-list">
              <div v-for="item in envEntries" :key="item.key" class="kv-row">
                <code class="kv-key">{{ item.key }}</code>
                <span class="kv-eq">=</span>
                <span class="kv-value">{{ item.value }}</span>
                <a-tag v-if="item.secret" size="small" color="orangered">secret</a-tag>
              </div>
            </div>
            <a-empty v-else description="暂无 env 项" />
          </div>
          <div
            v-if="fileEntries.length"
            class="file-list"
            :class="{ 'has-env-above': showEnvSection }"
          >
            <div v-for="item in fileEntries" :key="item.path" class="file-item">
              <div class="file-head">
                <code class="kv-key">{{ item.path }}</code>
                <span class="is-muted">
                  {{ item.format || 'file' }} · {{ item.size }} bytes
                  <template v-if="item.size > 400"> · 可滚动查看完整内容</template>
                </span>
              </div>
              <ConfigFileCodeViewer
                v-if="item.content"
                :content="item.content"
                :format="item.format || 'text'"
                :max-height="480"
              />
            </div>
          </div>
        </template>
        <a-empty v-else description="该版本无生效配置内容" />
      </section>
    </a-spin>
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import ConfigFileCodeViewer from '@/components/ConfigFileCodeViewer.vue'
import {
  configAttachmentMountTooltip,
  configBlockKindLabel,
  configReleaseSourceLabel,
  configRolloutStatusColor,
  configRolloutStatusLabel,
  formatConfigAttachmentMountLabel,
  formatConfigBlockRevision,
  formatConfigTime,
} from '@/utils/deployConfig'

const props = defineProps({
  visible: { type: Boolean, default: false },
  deployUnitId: { type: String, default: '' },
  release: { type: Object, default: null },
})

const emit = defineEmits(['update:visible'])

const loading = ref(false)
const effective = ref({ env: {}, files: {}, secret_env_keys: [] })
const detailSnap = ref([])

const modalTitle = computed(() =>
  props.release ? `配置发布 #${props.release.release_no}` : '配置发布详情',
)

const attachmentRows = computed(() => {
  const snap =
    detailSnap.value?.length > 0
      ? detailSnap.value
      : props.release?.attachments_snapshot || []
  return (snap || []).map((a) => ({
    ...a,
    block_id: a.block_id || a.BlockId,
  }))
})

const secretKeySet = computed(() => new Set(effective.value?.secret_env_keys || []))

const envEntries = computed(() => {
  const env = effective.value?.env || {}
  return Object.keys(env)
    .sort()
    .map((key) => ({
      key,
      value: env[key],
      secret: secretKeySet.value.has(key),
    }))
})

/** 有关联 env 块或已有 env 项时才展示 env 区域 */
const showEnvSection = computed(() => {
  if (envEntries.value.length > 0) return true
  return attachmentRows.value.some((a) => a.kind === 'env')
})

const fileEntries = computed(() => {
  const files = effective.value?.files || {}
  return Object.keys(files)
    .sort()
    .map((path) => {
      const blob = files[path]
      let size = 0
      let format = ''
      let content = ''
      if (blob && typeof blob === 'object') {
        format = blob.format || ''
        content = blob.content_text || ''
        size = content.length
      } else if (typeof blob === 'string') {
        content = blob
        size = blob.length
      }
      return { path, size, format, content }
    })
})

const attachColumns = [
  { title: '配置块', dataIndex: 'block_name', ellipsis: true },
  { title: '类型', slotName: 'kind', width: 90 },
  { title: '版本', slotName: 'revision', width: 80 },
  { title: '挂载', slotName: 'mount', width: 160, ellipsis: true },
]

const loadPreview = async () => {
  if (!props.deployUnitId || !props.release?.release_no) return
  loading.value = true
  effective.value = { env: {}, files: {}, secret_env_keys: [] }
  detailSnap.value = props.release?.attachments_snapshot || []
  try {
    const tasks = [
      API.mdeploy.PreviewEffectiveConfig({
        deploy_unit_id: props.deployUnitId,
        release_no: props.release.release_no,
        mask_secret: true,
      }),
    ]
    if (props.release.id) {
      tasks.push(
        API.mdeploy.ConfigReleaseDetail(props.release.id).catch(() => null),
      )
    }
    const [preview, detail] = await Promise.all(tasks)
    effective.value = preview || { env: {}, files: {}, secret_env_keys: [] }
    if (detail?.attachments_snapshot?.length) {
      detailSnap.value = detail.attachments_snapshot
    }
  } catch (e) {
    Message.error(e?.message || '加载历史配置失败')
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.visible, props.release?.id, props.release?.release_no],
  ([vis]) => {
    if (vis) loadPreview()
  },
)
</script>

<style scoped>
.release-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  margin-bottom: 16px;
  color: var(--color-text-2);
  font-size: 13px;
}
.meta-item::before {
  content: '·';
  margin-right: 8px;
  color: var(--color-text-3);
}
.meta-item:first-of-type::before {
  content: none;
  margin: 0;
}
.preview-section + .preview-section {
  margin-top: 20px;
}
.preview-title {
  margin: 0 0 10px;
  font-size: 14px;
  font-weight: 600;
}
.kv-list {
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.kv-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-2);
  font-size: 13px;
}
.kv-row:last-child {
  border-bottom: none;
}
.kv-key {
  flex: 0 0 auto;
  max-width: 40%;
  word-break: break-all;
}
.kv-eq {
  color: var(--color-text-3);
}
.kv-value {
  flex: 1;
  min-width: 0;
  word-break: break-all;
}
.file-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.file-list.has-env-above {
  margin-top: 12px;
}
.file-item {
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.file-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--color-border-2);
  font-size: 13px;
}
.is-muted {
  color: var(--color-text-3);
}
</style>

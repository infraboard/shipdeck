<template>
  <a-modal
    :visible="visible"
    title="凭证引用"
    :width="820"
    :footer="false"
    :mask-closable="true"
    class="config-secret-ref-modal"
    @cancel="close"
  >
    <div class="csr-dialog">
      <p class="csr-desc">
        选择 Secret 与引用字段，复制或插入到配置文件中。双击列表项可快速插入 value 引用。
      </p>

      <div class="csr-toolbar">
        <a-input-search
          v-model="keyword"
          placeholder="搜索密钥名称或描述"
          allow-clear
          class="csr-search"
        />
        <a-button :loading="loading" @click="refreshSecrets">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank" class="csr-create-link">
          <a-button>
            <template #icon><icon-plus /></template>
            新建密钥
          </a-button>
        </router-link>
      </div>

      <div class="csr-body">
        <div class="csr-list-panel">
          <a-spin :loading="loading" class="csr-list-spin">
            <div v-if="!filteredSecrets.length" class="csr-empty">
              <template v-if="keyword.trim()">
                未找到匹配的 Secret，可尝试调整关键词或
                <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank">新建密钥</router-link>
              </template>
              <template v-else>
                暂无可用 Secret，
                <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank">去新建</router-link>
                后点击刷新
              </template>
            </div>
            <div v-else ref="listRef" class="csr-list">
              <button
                v-for="item in filteredSecrets"
                :key="item.id || item.secret_name"
                type="button"
                class="csr-list-item"
                :class="{ 'is-active': selectedName === item.secret_name }"
                @click="selectSecret(item)"
                @dblclick="quickInsert(item)"
              >
                <div class="csr-item-head">
                  <span class="csr-item-name">{{ item.secret_name }}</span>
                  <a-tag v-if="metadataCount(item)" size="small" color="arcoblue">
                    {{ metadataCount(item) }} 个 metadata
                  </a-tag>
                </div>
                <div v-if="item.secret_desc" class="csr-item-desc">{{ item.secret_desc }}</div>
              </button>
            </div>
          </a-spin>
        </div>

        <div class="csr-detail-panel">
          <template v-if="selectedSecret">
            <div class="csr-detail-title">{{ selectedSecret.secret_name }}</div>
            <p v-if="selectedSecret.secret_desc" class="csr-detail-desc">{{ selectedSecret.secret_desc }}</p>

            <div class="csr-field-section">
              <div class="csr-field-label">引用字段</div>
              <a-radio-group v-model="selectedField" direction="vertical" class="csr-field-group">
                <a-radio value="value">value（密钥值）</a-radio>
                <a-radio
                  v-for="key in metadataKeys(selectedSecret)"
                  :key="key"
                  :value="`metadata.${key}`"
                >
                  metadata.{{ key }}
                </a-radio>
              </a-radio-group>
              <p v-if="!metadataKeys(selectedSecret).length" class="csr-field-hint">
                该 Secret 暂无 metadata，可使用 value 引用密钥值
              </p>
            </div>
          </template>
          <div v-else class="csr-placeholder">
            <icon-safe class="csr-placeholder-icon" />
            <p>从左侧列表选择一个 Secret</p>
            <p class="csr-placeholder-sub">支持 value 与 metadata 字段引用</p>
          </div>

          <div v-if="refText" class="csr-preview">
            <div class="csr-preview-label">引用预览</div>
            <code class="csr-preview-code">{{ refText }}</code>
          </div>
        </div>
      </div>

      <div class="csr-footer">
        <a-button
          type="primary"
          :disabled="!refText || insertDisabled"
          @click="handleInsert"
        >
          插入到配置
        </a-button>
        <a-button :disabled="!refText" @click="handleCopy">
          <template #icon><icon-copy /></template>
          复制引用
        </a-button>
        <a-button @click="close">取消</a-button>
      </div>
    </div>
  </a-modal>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconCopy, IconPlus, IconRefresh, IconSafe } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  configFileSecretRefFieldOptions,
  formatConfigFileSecretRef,
} from '@/utils/deployConfig'

const props = defineProps({
  visible: { type: Boolean, default: false },
  insertDisabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'insert'])

const loading = ref(false)
const secrets = ref([])
const listRef = ref(null)
const keyword = ref('')
const selectedName = ref('')
const selectedField = ref('value')
const secretsLoaded = ref(false)

const selectedSecret = computed(
  () => secrets.value.find((s) => s.secret_name === selectedName.value) || null,
)

const filteredSecrets = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return secrets.value
  return secrets.value.filter((item) => {
    const name = String(item.secret_name || '').toLowerCase()
    const desc = String(item.secret_desc || '').toLowerCase()
    return name.includes(q) || desc.includes(q)
  })
})

const refText = computed(() =>
  formatConfigFileSecretRef(selectedName.value, selectedField.value),
)

const metadataKeys = (secret) => {
  const meta = secret?.metadata || {}
  return Object.keys(meta)
    .filter((k) => String(k || '').trim())
    .sort()
}

const metadataCount = (secret) => metadataKeys(secret).length

const close = () => {
  emit('update:visible', false)
}

const selectSecret = (item) => {
  const name = String(item?.secret_name || '').trim()
  if (!name) return
  selectedName.value = name
  const fields = configFileSecretRefFieldOptions(item)
  if (!fields.some((o) => o.value === selectedField.value)) {
    selectedField.value = 'value'
  }
}

const quickInsert = (item) => {
  if (props.insertDisabled) return
  selectSecret(item)
  selectedField.value = 'value'
  handleInsert()
}

const loadSecrets = async () => {
  if (loading.value) return
  loading.value = true
  try {
    const resp = await API.flow.SecretList({
      page_size: 200,
      page_number: 1,
      domain: 'ops',
    })
    secrets.value = resp?.items || []
    secretsLoaded.value = true
    if (selectedName.value && !secrets.value.some((s) => s.secret_name === selectedName.value)) {
      selectedName.value = ''
      selectedField.value = 'value'
    }
  } catch {
    secrets.value = []
    Message.error('加载 Secret 列表失败')
  } finally {
    loading.value = false
  }
}

const refreshSecrets = () => loadSecrets()

const scrollToSelected = () => {
  nextTick(() => {
    const el = listRef.value?.querySelector('.csr-list-item.is-active')
    el?.scrollIntoView({ block: 'nearest' })
  })
}

const handleInsert = () => {
  if (!refText.value || props.insertDisabled) return
  emit('insert', refText.value)
  close()
}

const handleCopy = async () => {
  if (!refText.value) return
  try {
    await navigator.clipboard.writeText(refText.value)
    Message.success('已复制引用')
  } catch {
    Message.error('复制失败')
  }
}

watch(
  () => props.visible,
  async (open) => {
    if (!open) return
    if (!secretsLoaded.value) {
      await loadSecrets()
    }
    scrollToSelected()
  },
)
</script>

<style scoped>
.csr-dialog {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.csr-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.csr-desc code {
  padding: 1px 6px;
  font-size: 12px;
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
}

.csr-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
}

.csr-search {
  flex: 1;
  min-width: 0;
}

.csr-create-link {
  flex-shrink: 0;
  text-decoration: none;
}

.csr-body {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 0.9fr);
  gap: 12px;
  min-height: 360px;
}

.csr-list-panel,
.csr-detail-panel {
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  min-height: 360px;
}

.csr-list-spin {
  display: block;
  width: 100%;
  min-height: 360px;
}

.csr-list {
  max-height: 360px;
  overflow: auto;
}

.csr-list-item {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: none;
  border-bottom: 1px solid var(--color-border-1);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background 0.15s ease;
}

.csr-list-item:hover {
  background: var(--color-fill-2);
}

.csr-list-item.is-active {
  background: rgba(var(--primary-6), 0.08);
  box-shadow: inset 3px 0 0 rgb(var(--primary-6));
}

.csr-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.csr-item-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.csr-item-desc {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.csr-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 360px;
  padding: 24px;
  font-size: 13px;
  color: var(--color-text-3);
  text-align: center;
  line-height: 1.6;
}

.csr-detail-panel {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.csr-detail-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.csr-detail-desc {
  margin: -4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.csr-field-section {
  flex: 1;
  min-height: 0;
}

.csr-field-label {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-2);
}

.csr-field-group :deep(.arco-radio) {
  margin-bottom: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.csr-field-hint {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-4);
}

.csr-placeholder {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--color-text-3);
  text-align: center;
}

.csr-placeholder-icon {
  font-size: 28px;
  color: var(--color-text-4);
}

.csr-placeholder p {
  margin: 0;
  font-size: 13px;
}

.csr-placeholder-sub {
  font-size: 12px;
  color: var(--color-text-4);
}

.csr-preview {
  margin-top: auto;
  padding: 10px 12px;
  background: #fff;
  border: 1px solid var(--color-border-2);
}

.csr-preview-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.csr-preview-code {
  display: block;
  font-size: 13px;
  line-height: 1.5;
  word-break: break-all;
  color: rgb(var(--primary-6));
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.csr-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 4px;
  border-top: 1px solid var(--color-border-1);
}
</style>

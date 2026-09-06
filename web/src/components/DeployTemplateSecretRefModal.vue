<template>
  <a-modal
    :visible="visible"
    title="部署凭证引用"
    :width="840"
    :modal-style="{ maxWidth: 'calc(100vw - 32px)' }"
    :body-style="{ maxHeight: 'calc(100vh - 200px)', overflow: 'auto' }"
    modal-class="dt-secret-ref-modal"
    :footer="false"
    :mask-closable="true"
    @update:visible="(v) => emit('update:visible', v)"
    @cancel="close"
  >
    <div class="dts-dialog">
      <p class="dts-desc">
        从<strong>运维部署 · 密钥管理</strong>选择 Secret，生成 Go template 占位符插入模版正文。
        部署时需在 <code>secret_bindings</code> 将<strong>插槽键</strong>绑定到对应 Secret。
        双击列表项可快速插入 Value 引用。
      </p>

      <div class="dts-toolbar">
        <a-input-search
          v-model="ui.keyword"
          placeholder="搜索密钥名称或描述"
          allow-clear
          class="dts-search"
        />
        <a-button :loading="loading" @click="refreshSecrets">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank" class="dts-create-link">
          <a-button>
            <template #icon><icon-plus /></template>
            新建密钥
          </a-button>
        </router-link>
      </div>

      <div class="dts-body">
        <div class="dts-list-panel">
          <a-spin :loading="loading" class="dts-list-spin">
            <div v-if="!filteredSecrets.length" class="dts-empty">
              <template v-if="ui.keyword.trim()">
                未找到匹配的 Secret，可调整关键词或
                <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank">新建密钥</router-link>
              </template>
              <template v-else>
                暂无可用 Secret，
                <router-link :to="{ name: 'OpsSecretCreate' }" target="_blank">去新建</router-link>
                后点击刷新
              </template>
            </div>
            <div v-else ref="listRef" class="dts-list">
              <button
                v-for="item in filteredSecrets"
                :key="item.id || item.secret_name"
                type="button"
                class="dts-list-item"
                :class="{ 'is-active': ui.selectedName === item.secret_name }"
                @click="selectSecret(item)"
                @dblclick="quickInsert(item)"
              >
                <div class="dts-item-head">
                  <span class="dts-item-name">{{ item.secret_name }}</span>
                  <a-tag v-if="metadataCount(item)" size="small" color="arcoblue">
                    {{ metadataCount(item) }} 个 metadata
                  </a-tag>
                </div>
                <div v-if="item.secret_desc" class="dts-item-desc">{{ item.secret_desc }}</div>
              </button>
            </div>
          </a-spin>
        </div>

        <div class="dts-detail-panel">
          <template v-if="selectedSecret">
            <div class="dts-detail-title">{{ selectedSecret.secret_name }}</div>
            <p v-if="selectedSecret.secret_desc" class="dts-detail-desc">{{ selectedSecret.secret_desc }}</p>

            <div class="dts-slot-field">
              <div class="dts-field-label">插槽键</div>
              <a-input
                v-model="ui.slotKey"
                allow-clear
                placeholder="模版内 .Secrets.<插槽键>，建议与 secret_name 一致"
              />
              <p class="dts-field-hint">部署时 secret_bindings 使用该键绑定到所选 Secret</p>
            </div>

            <div class="dts-field-section">
              <div class="dts-field-label">引用字段</div>
              <a-radio-group v-model="ui.selectedField" direction="vertical" class="dts-field-group">
                <a-radio
                  v-for="opt in fieldOptions"
                  :key="opt.value"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </a-radio>
              </a-radio-group>
            </div>
          </template>
          <div v-else class="dts-placeholder">
            <icon-safe class="dts-placeholder-icon" />
            <p>从左侧列表选择一个 Secret</p>
            <p class="dts-placeholder-sub">支持 Value / Id / Name / Metadata 字段</p>
          </div>

          <div v-if="refText" class="dts-preview">
            <div class="dts-preview-label">引用预览</div>
            <code class="dts-preview-code">{{ refText }}</code>
          </div>
        </div>
      </div>

      <div class="dts-footer">
        <a-button type="primary" :disabled="!refText" @click="handleInsert">
          插入到模版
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
  deployTemplateSecretFieldOptions,
  deployTemplateSecretRefState,
  formatDeployTemplateSecretRef,
} from '@/utils/deployTemplate'

const props = defineProps({
  visible: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'insert'])

const ui = deployTemplateSecretRefState
const loading = ref(false)
const secrets = ref([])
const listRef = ref(null)

const selectedSecret = computed(
  () => secrets.value.find((s) => s.secret_name === ui.selectedName) || null,
)

const filteredSecrets = computed(() => {
  const q = ui.keyword.trim().toLowerCase()
  if (!q) return secrets.value
  return secrets.value.filter((item) => {
    const name = String(item.secret_name || '').toLowerCase()
    const desc = String(item.secret_desc || '').toLowerCase()
    return name.includes(q) || desc.includes(q)
  })
})

const fieldOptions = computed(() => deployTemplateSecretFieldOptions(selectedSecret.value))

const refText = computed(() =>
  formatDeployTemplateSecretRef(ui.slotKey, ui.selectedField),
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
  const prev = ui.selectedName
  ui.selectedName = name
  if (!ui.slotKey || ui.slotKey === prev) {
    ui.slotKey = name
  }
  const fields = deployTemplateSecretFieldOptions(item)
  if (!fields.some((o) => o.value === ui.selectedField)) {
    ui.selectedField = 'Value'
  }
}

const quickInsert = (item) => {
  selectSecret(item)
  ui.selectedField = 'Value'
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
    ui.secretsLoaded = true
    if (ui.selectedName && !secrets.value.some((s) => s.secret_name === ui.selectedName)) {
      ui.selectedName = ''
      ui.slotKey = ''
      ui.selectedField = 'Value'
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
    const el = listRef.value?.querySelector('.dts-list-item.is-active')
    el?.scrollIntoView({ block: 'nearest' })
  })
}

const handleInsert = () => {
  if (!refText.value) return
  emit('insert', refText.value)
  Message.success('已插入引用')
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
  () => fieldOptions.value,
  (opts) => {
    if (!opts.some((o) => o.value === ui.selectedField)) {
      ui.selectedField = 'Value'
    }
  },
)

watch(
  () => props.visible,
  async (open) => {
    if (!open) return
    if (!ui.secretsLoaded) {
      await loadSecrets()
    }
    scrollToSelected()
  },
)
</script>

<style scoped>
.dts-dialog {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.dts-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}
.dts-desc code {
  padding: 1px 6px;
  font-size: 12px;
  background: var(--color-fill-2);
  border: 1px solid var(--color-border-2);
}
.dts-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
}
.dts-search {
  flex: 1;
  min-width: 0;
}
.dts-create-link {
  flex-shrink: 0;
  text-decoration: none;
}
.dts-body {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 0.9fr);
  gap: 12px;
  min-height: 360px;
}
.dts-list-panel,
.dts-detail-panel {
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  min-height: 360px;
}
.dts-list-spin {
  display: block;
  width: 100%;
  min-height: 360px;
}
.dts-list {
  max-height: 360px;
  overflow: auto;
}
.dts-list-item {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: none;
  border-bottom: 1px solid var(--color-border-2);
  background: #fff;
  text-align: left;
  cursor: pointer;
}
.dts-list-item:hover {
  background: rgba(var(--primary-6), 0.04);
}
.dts-list-item.is-active {
  background: rgba(var(--primary-6), 0.08);
  box-shadow: inset 3px 0 0 rgb(var(--primary-6));
}
.dts-item-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.dts-item-name {
  font-weight: 600;
  color: var(--color-text-1);
}
.dts-item-desc {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.dts-empty {
  padding: 48px 16px;
  text-align: center;
  font-size: 13px;
  color: var(--color-text-3);
}
.dts-detail-panel {
  padding: 14px 16px;
}
.dts-detail-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}
.dts-detail-desc {
  margin: 6px 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.dts-slot-field {
  margin-bottom: 8px;
}
.dts-field-hint {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.dts-field-section {
  margin-top: 8px;
}
.dts-field-label {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.dts-field-group {
  width: 100%;
}
.dts-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 220px;
  color: var(--color-text-3);
  text-align: center;
}
.dts-placeholder-icon {
  font-size: 32px;
  margin-bottom: 8px;
  color: var(--color-text-4);
}
.dts-placeholder-sub {
  margin: 4px 0 0;
  font-size: 12px;
}
.dts-preview {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}
.dts-preview-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}
.dts-preview-code {
  display: block;
  padding: 10px 12px;
  font-size: 12px;
  line-height: 1.5;
  word-break: break-all;
  background: #fff;
  border: 1px solid var(--color-border-2);
  color: rgb(var(--primary-6));
}
.dts-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}
@media (max-width: 900px) {
  .dts-body {
    grid-template-columns: 1fr;
  }
}
</style>

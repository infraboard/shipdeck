<template>
  <div class="config-file-entries-editor">
    <div v-if="entries.length" class="entries-summary">
      共 {{ entries.length }} 个文件
    </div>

    <a-collapse
      v-if="entries.length"
      v-model:active-key="expandedKeys"
      :bordered="false"
      expand-icon-position="right"
      class="entries-collapse"
    >
      <a-collapse-item
        v-for="(entry, index) in entries"
        :key="entry._key"
        :name="entry._key"
      >
        <template #header>
          <div class="entry-collapse-header">
            <span class="entry-index">{{ index + 1 }}</span>
            <div class="entry-header-main">
              <span class="entry-name">{{ blockTitle(entry, index) }}</span>
              <code class="entry-path">{{ entry.mount_path || '未设置挂载路径' }}</code>
            </div>
          </div>
        </template>

        <div class="entry-panel">
          <div v-if="entries.length > 1" class="entry-panel-toolbar">
            <span class="entry-panel-toolbar-hint">编辑文件配置</span>
            <a-popconfirm
              content="确认删除此配置文件？"
              ok-text="删除"
              cancel-text="取消"
              @ok="removeFile(entry._key)"
            >
              <a-button type="outline" size="small" status="danger" class="entry-delete-btn">
                <template #icon><icon-delete /></template>
                删除此文件
              </a-button>
            </a-popconfirm>
          </div>
          <div class="entry-form-grid">
            <a-form-item label="挂载路径" required>
              <MountPathPresetInput
                v-model="entry.mount_path"
                :format="format"
                :placeholder="mountPathPlaceholder"
                @change="emitEntries"
              />
            </a-form-item>
            <a-form-item label="文件权限" required>
              <a-select
                v-model="entry.file_mode"
                placeholder="选择权限"
                :trigger-props="catalogSelectTriggerProps"
                @change="emitEntries"
              >
                <a-option
                  v-for="opt in fileModeOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label"
                />
              </a-select>
            </a-form-item>
          </div>

          <ConfigFileCodeEditor
            v-if="isExpanded(entry._key)"
            :ref="(el) => setEditorRef(entry._key, el)"
            v-model="entry.content"
            :format="format"
            :placeholder="editorPlaceholder"
            :min-height="220"
            :max-lines="24"
            @update:model-value="emitEntries"
          />
        </div>
      </a-collapse-item>
    </a-collapse>

    <a-empty v-else description="暂无配置文件" />

    <div class="entries-actions">
      <a-button class="entries-add-btn" type="dashed" long @click="addFile">
        <template #icon><icon-plus /></template>
        添加文件
      </a-button>
      <a-button type="outline" long @click="triggerImport">
        <template #icon><icon-upload /></template>
        导入本地文件
      </a-button>
      <input
        ref="fileInputRef"
        type="file"
        multiple
        accept=".conf,.cfg,.ini,.json,.properties,.toml,.xml,.yaml,.yml,.txt,.env,text/*"
        class="entries-file-input"
        @change="onImportFiles"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconDelete, IconPlus, IconUpload } from '@arco-design/web-vue/es/icon'
import { CONFIG_FILE_MODE_OPTIONS } from '@/utils/deployConfig'
import { validateConfigFileContent } from '@/utils/configFileSyntax'
import MountPathPresetInput from '@/components/MountPathPresetInput.vue'

const ConfigFileCodeEditor = defineAsyncComponent(
  () => import('@/components/ConfigFileCodeEditor.vue'),
)

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  format: { type: String, default: 'text' },
})

const emit = defineEmits(['update:modelValue'])

const catalogSelectTriggerProps = {
  contentClass: 'config-block-catalog-select-dropdown',
}

const fileModeOptions = computed(() => CONFIG_FILE_MODE_OPTIONS || [])
const entries = ref([])
const expandedKeys = ref([])
const editorRefs = ref({})
const fileInputRef = ref(null)

let fileSeq = 0
const nextFileKey = () => {
  fileSeq += 1
  return `f-${fileSeq}`
}

const editorPlaceholder = computed(() => {
  if (props.format === 'nginx') {
    return 'Nginx 配置；支持 ${secret:name} 占位符'
  }
  if (props.format === 'lua') {
    return 'Lua 源码（OpenResty/APISIX 插件）；支持 ${secret:name} 占位符'
  }
  return '支持 ${secret:name} 与 ${secret:name.metadata.key} 占位符'
})

const mountPathPlaceholder = computed(() => {
  if (props.format === 'nginx') return '/etc/nginx/conf.d/default.conf'
  if (props.format === 'lua') return '/usr/local/apisix/apisix/plugins/my-plugin.lua'
  return '/etc/app/config.yaml'
})

const normalizeIncoming = (list) =>
  (list || []).map((item) => ({
    _key: item._key || nextFileKey(),
    mount_path: item.mount_path || '',
    file_mode: item.file_mode || '0644',
    content: item.content || '',
  }))

const blockTitle = (entry, index) => {
  const path = String(entry.mount_path || '').trim()
  if (path) {
    const base = path.split('/').filter(Boolean).pop()
    return base || `文件 ${index + 1}`
  }
  return `文件 ${index + 1}`
}

const isExpanded = (key) => expandedKeys.value.includes(key)

const setEditorRef = (key, el) => {
  if (el) editorRefs.value[key] = el
  else delete editorRefs.value[key]
}

const emitEntries = () => {
  emit(
    'update:modelValue',
    entries.value.map(({ _key, mount_path, file_mode, content }) => ({
      _key,
      mount_path,
      file_mode,
      content,
    })),
  )
}

const ensureExpanded = (key) => {
  if (!expandedKeys.value.includes(key)) {
    expandedKeys.value = [...expandedKeys.value, key]
  }
}

const addFile = () => {
  const index = entries.value.length
  const entry = {
    _key: nextFileKey(),
    mount_path: props.format === 'nginx' ? defaultNginxMountPath(index) : '',
    file_mode: '0644',
    content: props.format === 'nginx' ? defaultNginxSnippet(index) : '',
  }
  entries.value.push(entry)
  ensureExpanded(entry._key)
  emitEntries()
}

const triggerImport = () => {
  fileInputRef.value?.click()
}

const importMountPath = (filename, index) => {
  const name = String(filename || '').trim().replace(/^.*[\\/]/, '')
  if (!name) return `/etc/app/file-${index + 1}`
  if (props.format === 'nginx') {
    if (name === 'nginx.conf') return '/etc/nginx/nginx.conf'
    return `/etc/nginx/conf.d/${name}`
  }
  // 导入 .lua 落到 APISIX 插件目录 ✓（lua 在当前平台最真实的落点 ✓）
  if (props.format === 'lua') return `/usr/local/apisix/apisix/plugins/${name}`
  return `/etc/app/${name}`
}

const ensureUniqueMountPath = (path) => {
  const existing = new Set(entries.value.map((e) => String(e.mount_path || '').trim()).filter(Boolean))
  if (!existing.has(path)) return path
  const slash = path.lastIndexOf('/')
  const dir = slash >= 0 ? path.slice(0, slash + 1) : ''
  const file = slash >= 0 ? path.slice(slash + 1) : path
  const dot = file.lastIndexOf('.')
  const hasExt = dot > 0
  const stem = hasExt ? file.slice(0, dot) : file
  const ext = hasExt ? file.slice(dot) : ''
  let i = 2
  while (existing.has(`${dir}${stem}-${i}${ext}`)) i += 1
  return `${dir}${stem}-${i}${ext}`
}

const readFileAsText = (file) =>
  new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result || ''))
    reader.onerror = () => reject(reader.error || new Error('读取文件失败'))
    reader.readAsText(file)
  })

const onImportFiles = async (event) => {
  const files = Array.from(event.target?.files || [])
  if (event.target) event.target.value = ''
  if (!files.length) return

  try {
    const imported = await Promise.all(
      files.map(async (file) => ({
        file,
        content: await readFileAsText(file),
      })),
    )

    const isOnlyEmpty =
      entries.value.length === 1 &&
      !String(entries.value[0].mount_path || '').trim() &&
      !String(entries.value[0].content || '').trim()

    if (isOnlyEmpty) {
      entries.value = []
      expandedKeys.value = []
      editorRefs.value = {}
    }

    const startIndex = entries.value.length
    for (let i = 0; i < imported.length; i += 1) {
      const { file, content } = imported[i]
      const mountPath = ensureUniqueMountPath(importMountPath(file.name, startIndex + i))
      const entry = {
        _key: nextFileKey(),
        mount_path: mountPath,
        file_mode: '0644',
        content,
      }
      entries.value.push(entry)
      ensureExpanded(entry._key)
    }
    emitEntries()
    Message.success(`已导入 ${imported.length} 个文件，请确认挂载路径`)
  } catch {
    Message.error('导入文件失败，请重试')
  }
}

const removeFile = (key) => {
  if (entries.value.length <= 1) return
  const idx = entries.value.findIndex((e) => e._key === key)
  if (idx < 0) return
  entries.value.splice(idx, 1)
  expandedKeys.value = expandedKeys.value.filter((k) => k !== key)
  delete editorRefs.value[key]
  emitEntries()
}

function defaultNginxMountPath(index) {
  if (index === 0) return '/etc/nginx/nginx.conf'
  return `/etc/nginx/conf.d/site-${index}.conf`
}

function defaultNginxSnippet(index) {
  if (index === 0) {
    return `user nginx;
worker_processes auto;
error_log /var/log/nginx/error.log warn;
pid /var/run/nginx.pid;

events {
    worker_connections 1024;
}

http {
    include /etc/nginx/mime.types;
    default_type application/octet-stream;
    include /etc/nginx/conf.d/*.conf;
}
`
  }
  return `server {
    listen 80;
    server_name _;

    location / {
        proxy_pass http://127.0.0.1:8080;
    }
}
`
}

const validateEntryContent = (entry) => {
  const editor = editorRefs.value[entry._key]
  if (editor?.validate) return editor.validate() !== false
  return validateConfigFileContent(props.format, entry.content).ok
}

const validate = () => {
  if (!entries.value.length) return false
  for (const entry of entries.value) {
    const path = String(entry.mount_path || '').trim()
    if (!path || !path.startsWith('/')) return false
    if (!validateEntryContent(entry)) return false
  }
  return true
}

const getFirstError = () => {
  if (!entries.value.length) return '请添加至少一个配置文件'
  for (const entry of entries.value) {
    const path = String(entry.mount_path || '').trim()
    if (!path) return '请填写所有文件的挂载路径'
    if (!path.startsWith('/')) return '挂载路径须为绝对路径'
    const editor = editorRefs.value[entry._key]
    if (editor?.validate?.() === false) {
      return editor?.errorText?.value || '文件内容语法有误'
    }
    const result = validateConfigFileContent(props.format, entry.content)
    if (!result.ok) return result.error || '文件内容语法有误'
  }
  return ''
}

watch(
  () => props.modelValue,
  (val) => {
    const next = normalizeIncoming(val)
    const prevSig = JSON.stringify(
      entries.value.map(({ mount_path, file_mode, content }) => ({ mount_path, file_mode, content })),
    )
    const nextSig = JSON.stringify(
      next.map(({ mount_path, file_mode, content }) => ({ mount_path, file_mode, content })),
    )
    if (prevSig !== nextSig) {
      entries.value = next
      if (!expandedKeys.value.length && next.length) {
        expandedKeys.value = [next[0]._key]
      }
    }
  },
  { immediate: true, deep: true },
)

watch(
  () => props.format,
  (fmt, prev) => {
    if (prev == null || fmt === prev || !entries.value.length) return
    if (fmt === 'nginx' && entries.value.length === 1 && !entries.value[0].content.trim()) {
      entries.value[0].content = defaultNginxSnippet(0)
      if (!entries.value[0].mount_path) {
        entries.value[0].mount_path = defaultNginxMountPath(0)
      }
      emitEntries()
    }
  },
)

defineExpose({ validate, getFirstError })
</script>

<style scoped>
.config-file-entries-editor {
  width: 100%;
}

.entries-summary {
  margin-bottom: 10px;
  font-size: 13px;
  color: var(--color-text-3);
}

.entries-collapse {
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  background: var(--color-bg-1);
}

.entries-collapse :deep(.arco-collapse-item) {
  border-bottom: 1px solid var(--color-border-2);
}

.entries-collapse :deep(.arco-collapse-item:last-child) {
  border-bottom: none;
}

.entries-collapse :deep(.arco-collapse-item-header) {
  padding: 10px 14px;
  background: var(--color-fill-1);
}

.entries-collapse :deep(.arco-collapse-item-header-title) {
  flex: 1;
  min-width: 0;
}

.entries-collapse :deep(.arco-collapse-item-content) {
  padding: 0;
  background: var(--color-bg-1);
}

.entry-collapse-header {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  min-width: 0;
  padding-right: 28px;
}

.entry-index {
  flex: 0 0 auto;
  width: 22px;
  height: 22px;
  border-radius: 0;
  background: var(--color-fill-3);
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 22px;
  text-align: center;
}

.entry-header-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.entry-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-1);
}

.entry-path {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.entry-delete-btn {
  flex-shrink: 0;
}

.entry-panel-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-2);
}

.entry-panel-toolbar-hint {
  font-size: 13px;
  color: var(--color-text-3);
}

.entry-panel {
  padding: 14px 14px 16px;
}

.entry-form-grid {
  display: grid;
  grid-template-columns: 1fr 200px;
  gap: 12px 16px;
  margin-bottom: 12px;
}

.entries-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 12px;
}

.entries-file-input {
  display: none;
}

.entries-add-btn {
  margin-top: 0;
}

@media (max-width: 768px) {
  .entry-form-grid {
    grid-template-columns: 1fr;
  }

  .entries-actions {
    grid-template-columns: 1fr;
  }
}
</style>

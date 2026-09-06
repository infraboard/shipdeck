<template>
  <a-alert
    v-if="visible"
    :type="alertType"
    :title="title"
    show-icon
    class="env-status-notice"
  >
    <MarkdownView v-if="hasNotice" :content="noticeContent" class="env-status-notice-md" />
    <div v-else class="env-status-notice-fallback">{{ fallbackBody }}</div>
    <div v-if="migrateLabel || migrateCode" class="env-status-notice-migrate">
      建议部署到：
      <strong>{{ migrateLabel || migrateCode }}</strong>
      <span v-if="migrateLabel && migrateCode" class="muted">（{{ migrateCode }}）</span>
    </div>
    <div v-if="sunsetText" class="env-status-notice-meta">
      计划关闭时间：{{ sunsetText }}
    </div>
    <div v-if="policyHint" class="env-status-notice-meta">
      {{ policyHint }}
    </div>
  </a-alert>
</template>

<script setup>
import { computed } from 'vue'
import MarkdownView from '@/components/MarkdownView.vue'
import {
  envBlocksDeploy,
  envDisplayTitle,
  isEnvSunsetting,
} from '@/utils/environment'

const props = defineProps({
  /** 当前选中的环境对象 */
  env: { type: Object, default: null },
  /** 建议迁移目标环境对象（可选，用于友好名称） */
  migrateEnv: { type: Object, default: null },
  /** 覆盖标题 */
  title: { type: String, default: '环境即将关闭' },
})

const visible = computed(() => isEnvSunsetting(props.env))

const alertType = computed(() => (envBlocksDeploy(props.env) ? 'error' : 'warning'))

const noticeContent = computed(() => String(props.env?.deprecation_notice || '').trim())

const hasNotice = computed(() => !!noticeContent.value)

const fallbackBody = computed(() => {
  const name = envDisplayTitle(props.env)
  return `当前环境「${name}」即将关闭，请尽快迁移部署目标。`
})

const migrateLabel = computed(() => {
  if (props.migrateEnv) return envDisplayTitle(props.migrateEnv)
  return ''
})

const migrateCode = computed(() => {
  if (props.migrateEnv?.name) return props.migrateEnv.name
  const raw = String(props.env?.migrate_to || '').trim()
  return raw || ''
})

const sunsetText = computed(() => {
  const raw = props.env?.sunset_at
  if (!raw) return ''
  const t = new Date(raw)
  if (Number.isNaN(t.getTime())) return ''
  return t.toLocaleString('zh-CN')
})

const policyHint = computed(() => {
  const p = props.env?.deprecation_policy || 'warn'
  if (p === 'block_all') return '当前策略：禁止一切部署'
  if (p === 'block_new') return '当前策略：禁止新建部署'
  return '当前策略：仍可部署，请尽快迁移'
})
</script>

<style scoped>
.env-status-notice {
  margin-bottom: 12px;
}

.env-status-notice-md,
.env-status-notice-fallback {
  margin-top: 2px;
}

.env-status-notice-migrate {
  margin-top: 6px;
}

.env-status-notice-meta {
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.muted {
  color: var(--color-text-3);
  font-weight: 400;
}
</style>

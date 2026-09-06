<template>
  <div class="env-select-field">
    <div class="env-select-row">
      <a-select
        :model-value="modelValue"
        :placeholder="placeholder"
        :loading="loading"
        :disabled="disabled"
        allow-clear
        allow-search
        class="env-select-input"
        @change="onChange"
        @clear="onClear"
      >
        <a-option
          v-for="item in options"
          :key="item.id"
          :value="item.id"
          :label="optionLabel(item)"
          :disabled="isOptionDisabled(item)"
        >
          <div class="env-option">
            <div class="env-option-title">
              <span>{{ envDisplayTitle(item) }}</span>
              <a-tag
                size="small"
                :color="envStatusTagColor(item.status)"
              >
                {{ envStatusLabel(item.status) }}
              </a-tag>
            </div>
            <span class="env-option-meta">
              <code>{{ item.name }}</code>
              <span v-if="item.env_type" class="env-option-chip">{{ item.env_type }}</span>
              <span v-if="item.purpose" class="env-option-chip">{{ item.purpose }}</span>
            </span>
          </div>
        </a-option>
      </a-select>
      <a-button
        v-if="showRefresh"
        :loading="loading"
        title="刷新环境列表"
        @click="loadOptions"
      >
        <template #icon><icon-refresh /></template>
      </a-button>
    </div>
    <EnvStatusNotice
      v-if="selectedEnv"
      :env="selectedEnv"
      :migrate-env="migrateEnv"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import EnvStatusNotice from '@/components/EnvStatusNotice.vue'
import {
  envBlocksDeploy,
  envDisplayTitle,
  envStatusLabel,
  envStatusTagColor,
  ensureEnvironmentCatalog,
} from '@/utils/environment'

const props = defineProps({
  modelValue: { type: String, default: undefined },
  placeholder: { type: String, default: '选择部署环境' },
  disabled: { type: Boolean, default: false },
  showRefresh: { type: Boolean, default: true },
  /** 是否禁用已停用/归档；即将关闭仍可选（由公告提示） */
  disableInactive: { type: Boolean, default: true },
  /** 额外查询参数 */
  query: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['update:modelValue', 'change'])

const loading = ref(false)
const options = ref([])
const migrateEnv = ref(null)

const selectedEnv = computed(
  () => options.value.find((item) => item.id === props.modelValue) || null,
)

const optionLabel = (item) => {
  const title = envDisplayTitle(item)
  return item.name ? `${title}（${item.name}）` : title
}

const isOptionDisabled = (item) => {
  if (!props.disableInactive) return false
  const s = item.status === 'deprecating' ? 'sunsetting'
    : item.status === 'disabled' ? 'retired'
      : item.status
  return s === 'setup' || s === 'retired' || s === 'archived' || s === 'disabled'
}

const resolveMigrateEnv = async (env) => {
  migrateEnv.value = null
  const migrateTo = env?.migrate_to
  if (!migrateTo) return
  const cached = options.value.find(
    (item) => item.id === migrateTo || item.name === migrateTo,
  )
  if (cached) {
    migrateEnv.value = cached
    return
  }
  try {
    migrateEnv.value = await API.cmdb.EnvironmentDetail(migrateTo)
  } catch {
    migrateEnv.value = null
  }
}

const onChange = (val) => {
  emit('update:modelValue', val)
  const env = options.value.find((item) => item.id === val) || null
  emit('change', env)
  resolveMigrateEnv(env)
}

const onClear = () => {
  emit('update:modelValue', undefined)
  emit('change', null)
  migrateEnv.value = null
}

const loadOptions = async () => {
  try {
    loading.value = true
    await ensureEnvironmentCatalog()
    const resp = await API.cmdb.EnvironmentList({
      page_size: 200,
      page_number: 1,
      ...props.query,
    })
    const items = resp?.items || []
    // 可用优先，筹备/停用靠后，便于快速选中
    const rank = (item) => {
      const s = item.status === 'deprecating' ? 'sunsetting'
        : item.status === 'disabled' ? 'retired'
          : item.status
      if (s === 'active') return 0
      if (s === 'sunsetting') return 1
      if (s === 'setup') return 2
      return 3
    }
    options.value = [...items].sort((a, b) => {
      const d = rank(a) - rank(b)
      if (d !== 0) return d
      return String(envDisplayTitle(a)).localeCompare(String(envDisplayTitle(b)), 'zh')
    })
    if (props.modelValue) {
      const env = options.value.find((item) => item.id === props.modelValue)
      if (env) {
        await resolveMigrateEnv(env)
        // 外部预填 id 时，列表到位后通知父组件水合 selectedEnv
        emit('change', env)
      }
    }
  } catch {
    options.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => props.modelValue,
  (val) => {
    if (!val) {
      migrateEnv.value = null
      return
    }
    const env = options.value.find((item) => item.id === val)
    if (env) resolveMigrateEnv(env)
  },
)

onMounted(loadOptions)

defineExpose({
  reload: loadOptions,
  selectedEnv,
  blocksDeploy: computed(() => envBlocksDeploy(selectedEnv.value)),
})
</script>

<style scoped>
.env-select-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.env-select-input {
  flex: 1;
  min-width: 0;
}

.env-option {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 2px 0;
}

.env-option-title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-1);
  font-weight: 500;
}

.env-option-meta {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.env-option-chip {
  padding: 0 6px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
  line-height: 18px;
}
</style>

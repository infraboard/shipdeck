<template>
  <div class="suite-locations">
    <p class="form-hint">
      命令写在该目录的 <code>.shipdeck/verify.yaml</code>，这里只填位置。外部仓库留空则用应用仓库。仓库根目录填 .
    </p>
    <section v-for="opt in options" :key="opt.value" class="suite-block">
      <div class="suite-label">
        {{ opt.label }}
        <span v-if="gapText(opt)" class="suite-gap">{{ gapText(opt) }}</span>
      </div>
      <p v-if="opt.description" class="form-hint">{{ opt.description }}</p>
      <a-row :gutter="16">
        <a-col :span="8">
          <a-input
            :model-value="row(opt.value).path"
            placeholder="目录，如 tests/e2e"
            allow-clear
            @update:model-value="(v) => patch(opt.value, 'path', v)"
          />
        </a-col>
        <a-col :span="10">
          <a-input
            :model-value="row(opt.value).repo_url"
            placeholder="外部仓库，可留空"
            allow-clear
            @update:model-value="(v) => patch(opt.value, 'repo_url', v)"
          />
        </a-col>
        <a-col :span="6">
          <a-input
            :model-value="row(opt.value).git_ref"
            placeholder="钉住 ref，可留空"
            allow-clear
            @update:model-value="(v) => patch(opt.value, 'git_ref', v)"
          />
        </a-col>
      </a-row>
      <div v-if="configured(row(opt.value))" class="suite-agent">
        <div class="suite-label">Agent 环境</div>
        <AgentEnvField
          layout="inline"
          :model-value="row(opt.value).agent_env_name"
          placeholder="要跑这条验证时选择。压测和安全建议与构建分开"
          @update:model-value="(v) => patch(opt.value, 'agent_env_name', v)"
        />
      </div>
    </section>
  </div>
</template>

<script setup>
import AgentEnvField from '@/components/AgentEnvField.vue'

const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  options: { type: Array, default: () => [] },
  criticality: { type: String, default: 'medium' },
})

const emit = defineEmits(['update:modelValue'])

const blank = (kind) => ({
  kind,
  repo_url: '',
  path: '',
  git_ref: '',
  agent_env_name: '',
})

const row = (kind) => {
  const hit = (props.modelValue || []).find((item) => item?.kind === kind)
  return hit ? { ...blank(kind), ...hit, kind } : blank(kind)
}

const configured = (item) =>
  Boolean(String(item?.path || '').trim() || String(item?.repo_url || '').trim() || String(item?.git_ref || '').trim())

const detailTokens = (opt) => String(opt?.detail || '').split(/\s+/).filter(Boolean)

const gapText = (opt) => {
  if (configured(row(opt.value))) return ''
  const tokens = detailTokens(opt)
  const level = String(props.criticality || 'medium').toLowerCase()
  if (tokens.includes('critical') && level === 'critical') {
    return '核心还没配。发到测试环境时，这条验证会停在待完成'
  }
  if (tokens.includes('high') && (level === 'high' || level === 'critical')) {
    return level === 'critical'
      ? '核心还没配。发到测试环境时，这条验证会停在待完成'
      : '高关键级还没配。配上之后，测试环境会出现这条可选验证'
  }
  return ''
}

const patch = (kind, field, value) => {
  const next = (props.options || []).map((opt) => {
    const cur = row(opt.value)
    if (opt.value === kind) cur[field] = value
    return cur
  }).filter((item) => configured(item))
  emit('update:modelValue', next)
}
</script>

<style scoped>
.form-hint {
  margin: 0 0 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.suite-block + .suite-block {
  margin-top: 16px;
}

.suite-label {
  margin-bottom: 6px;
  font-size: 14px;
  color: var(--color-text-1);
}

.suite-gap {
  margin-left: 8px;
  font-size: 12px;
  color: var(--color-warning-6);
}

.suite-agent {
  margin-top: 8px;
}

code {
  font-size: 12px;
}
</style>

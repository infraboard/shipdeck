<template>
  <a-modal
    :visible="visible"
    title="单实例精准同步"
    :ok-loading="submitting"
    ok-text="提交同步"
    unmount-on-close
    width="520px"
    @ok="submit"
    @cancel="close"
    @update:visible="(v) => !v && close()"
  >
    <p class="sync-lead">
      将通过系统空间资源同步 Job，按
      <code>instance_ids</code>
      精准拉取该实例；云侧不存在时标记为已删除。
    </p>
    <a-form :model="form" layout="vertical">
      <a-form-item label="实例 Id">
        <a-input :model-value="resource?.external_id || ''" readonly />
      </a-form-item>
      <a-form-item label="Region">
        <a-input :model-value="resource?.region || '-'" readonly />
      </a-form-item>
      <a-form-item label="Agent 环境 (env_name)" required>
        <div class="agent-env-row">
          <a-select
            v-model="form.envName"
            placeholder="选择 Agent 标签环境"
            allow-search
            :loading="agentLoading"
            :options="agentOptions"
          />
          <a-button :loading="agentLoading" @click="loadAgents({ preserveSelection: true })">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>
        <template #extra>调度时按 agent_lable.env_name 匹配在线 Agent</template>
      </a-form-item>
      <a-form-item label="仅演练 (dry_run)">
        <a-switch v-model="form.dryRun" />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup>
import { reactive, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'

const props = defineProps({
  visible: { type: Boolean, default: false },
  resource: { type: Object, default: null },
  preferEnvName: { type: String, default: '' },
})

const emit = defineEmits(['update:visible', 'success'])

const submitting = ref(false)
const agentLoading = ref(false)
const agentOptions = ref([])
const form = reactive({
  envName: '',
  dryRun: false,
})

const close = () => emit('update:visible', false)

const loadAgents = async ({ preserveSelection = false } = {}) => {
  try {
    agentLoading.value = true
    const prev = String(form.envName || '').trim()
    const resp = await API.flow.AgentList({ page_size: 100, page_number: 1 })
    const items = resp?.items || []
    const options = []
    const seen = new Set()
    items.forEach((agent) => {
      const env = String(agent?.label?.env || agent?.label?.env_name || '').trim()
      if (!env || seen.has(env)) return
      seen.add(env)
      const online = String(agent.status || '').toUpperCase() === 'ONLINE'
      options.push({
        value: env,
        label: `${env}${agent.name ? ` · ${agent.name}` : ''}${online ? '' : '（离线）'}`,
        disabled: !online,
      })
    })
    agentOptions.value = options
    const prefer = String(props.preferEnvName || '').trim()
    const keep = preserveSelection
      ? options.find((item) => item.value === prev && !item.disabled)
      : null
    const matchPrefer = options.find((item) => item.value === prefer && !item.disabled)
    const firstOnline = options.find((item) => !item.disabled)
    form.envName = keep?.value || matchPrefer?.value || firstOnline?.value || ''
  } catch (e) {
    agentOptions.value = []
    Message.error(e?.message || '加载 Agent 失败')
  } finally {
    agentLoading.value = false
  }
}

const submit = async () => {
  if (!props.resource?.id) {
    Message.error('缺少资源')
    return false
  }
  if (!form.envName) {
    Message.error('请选择 Agent 环境')
    return false
  }
  try {
    submitting.value = true
    const resp = await API.cmdb.SyncResource(props.resource.id, {
      agent_env_name: form.envName,
      dry_run: form.dryRun,
    })
    Message.success(resp?.message || '同步任务已提交')
    emit('success', resp)
    close()
  } catch (e) {
    Message.error(e?.message || '提交同步失败')
    return false
  } finally {
    submitting.value = false
  }
  return true
}

watch(
  () => props.visible,
  async (v) => {
    if (!v) return
    form.dryRun = false
    await loadAgents()
  },
)
</script>

<style scoped>
.sync-lead {
  margin: 0 0 16px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.agent-env-row {
  display: flex;
  gap: 8px;
  width: 100%;
}

.agent-env-row :deep(.arco-select) {
  flex: 1;
}
</style>

<template>
  <a-modal
    :visible="visible"
    title="提交域名同步"
    :ok-loading="submitting"
    :ok-button-props="{ disabled: !!submitBlockReason }"
    ok-text="提交同步"
    unmount-on-close
    width="520px"
    @ok="submit"
    @cancel="close"
    @update:visible="(v) => !v && close()"
  >
    <p class="sync-lead">
      将提交
      <code>tencent_domain_sync</code>
      Job，由 Agent 拉云侧解析并回写本平台 Zone 镜像；主仓不直连云商。
    </p>
    <a-form :model="form" layout="vertical">
      <a-form-item label="根域名">
        <a-input :model-value="zone?.apex || ''" readonly />
      </a-form-item>
      <a-form-item label="Agent 环境 (env_name)" required>
        <AgentEnvField v-model="form.envName" />
      </a-form-item>
      <a-form-item label="仅演练 (dry_run)">
        <a-switch v-model="form.dryRun" />
      </a-form-item>
    </a-form>
    <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
  </a-modal>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import AgentEnvField from '@/components/AgentEnvField.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  zone: { type: Object, default: null },
})

const emit = defineEmits(['update:visible', 'success'])

const submitting = ref(false)
const form = reactive({
  envName: '',
  dryRun: false,
})

const submitBlockReason = computed(() => {
  if (!String(form.envName || '').trim()) return '请选择 Agent 环境'
  return ''
})

const close = () => emit('update:visible', false)

watch(
  () => props.visible,
  (v) => {
    if (!v) return
    form.envName = ''
    form.dryRun = false
  },
)

const submit = async () => {
  if (!props.zone?.id) {
    Message.error('缺少 Zone')
    return false
  }
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return false
  }
  try {
    submitting.value = true
    const resp = await API.cmdb.SyncDomainZone(props.zone.id, {
      agent_env_name: form.envName,
      dry_run: form.dryRun,
    })
    Message.success(resp?.message || '已提交同步任务')
    emit('success', resp)
    close()
  } catch (e) {
    Message.error(e?.message || '提交失败')
    return false
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.sync-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}

.sync-lead code {
  font-size: 12px;
}

.submit-block-hint {
  margin: 8px 0 0;
  color: rgb(var(--orange-6));
  font-size: 13px;
}
</style>

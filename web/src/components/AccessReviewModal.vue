<template>
  <a-modal
    :visible="visible"
    :title="action === 'approve' ? '同意申请' : '拒绝申请'"
    :footer="false"
    unmount-on-close
    :width="560"
    @update:visible="onVisible"
    @cancel="onVisible(false)"
  >
    <div class="review-card">
      <div class="review-summary">
        将{{ action === 'approve' ? '为' : '拒绝' }}「{{ applicantLabel }}」
        {{ action === 'approve' ? '授予' : '申请的' }}「{{ roleLabel }}」
        <a-tag v-if="record?.grant_type === 'temporary'" size="small" color="orangered">
          临时
        </a-tag>
      </div>
      <div v-if="record?.namespace" class="review-meta">
        空间：<code>{{ record.namespace }}</code>
      </div>
    </div>

    <div v-if="record?.reason" class="review-reason">
      <div class="review-reason-label">申请理由</div>
      <div class="review-reason-body">{{ record.reason }}</div>
    </div>

    <div v-if="caps.length" class="role-cap-preview">
      <div class="role-cap-title">授予后能做什么</div>
      <div class="role-cap-grid">
        <div v-for="cap in caps" :key="cap" class="role-cap-tile">{{ cap }}</div>
        <div v-if="capMore > 0" class="role-cap-tile is-more">+{{ capMore }} 项</div>
      </div>
    </div>

    <a-form layout="vertical" class="review-form">
      <a-form-item
        :label="action === 'approve' ? '审批备注（可选）' : '拒绝原因'"
        :required="action === 'reject'"
      >
        <a-textarea
          v-model="comment"
          :placeholder="
            action === 'approve'
              ? '可选：补充说明，申请人可见'
              : '请说明拒绝原因，便于申请人调整后重提'
          "
          :auto-size="{ minRows: 3, maxRows: 6 }"
        />
      </a-form-item>
    </a-form>

    <ModalSubmitFooter
      :ok-text="action === 'approve' ? '同意并授权' : '确认拒绝'"
      :loading="submitting"
      :block-reason="blockReason"
      @cancel="onVisible(false)"
      @ok="submitManual"
    />
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import token from '@/stores/token'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  /** pending access request record */
  record: { type: Object, default: null },
  /** approve | reject */
  action: { type: String, default: 'approve' },
})

const emit = defineEmits(['update:visible', 'done'])

const submitting = ref(false)
const comment = ref('')
const roleOptions = ref([])

const applicantLabel = computed(() => {
  const r = props.record
  if (!r) return '申请人'
  return r.applicant_nick_name || r.applicant_name || '申请人'
})

const roleLabel = computed(() => {
  const r = props.record
  if (!r) return '角色'
  return r.target_role_display_name || r.target_role_name || '角色'
})

const roleHit = computed(() => {
  const id = props.record?.target_role_id
  if (!id) return null
  return roleOptions.value.find((r) => Number(r.id) === Number(id)) || null
})

const caps = computed(() => roleHit.value?.capabilities || [])

const capMore = computed(() => {
  const hit = roleHit.value
  if (!hit) return 0
  const total = Number(hit.capability_total || 0)
  const shown = (hit.capabilities || []).length
  return total > shown ? total - shown : 0
})

const blockReason = computed(() => {
  if (props.action === 'reject' && !comment.value.trim()) {
    return '请填写拒绝原因'
  }
  return ''
})

const loadRoles = async () => {
  try {
    const ns = props.record?.namespace || token.value?.namespace_name
    const data = await API.mcenter.AccessRequestRoleOptions(ns ? { namespace: ns } : undefined)
    roleOptions.value = data?.items || []
  } catch {
    roleOptions.value = []
  }
}

watch(
  () => props.visible,
  (v) => {
    if (v) {
      comment.value = ''
      loadRoles()
    }
  },
)

const onVisible = (v) => emit('update:visible', v)

const submit = async () => {
  const record = props.record
  if (!record?.id) return false
  if (blockReason.value) {
    Message.error(blockReason.value)
    return false
  }
  const text = comment.value.trim()
  try {
    submitting.value = true
    if (props.action === 'approve') {
      await API.mcenter.ApproveAccessRequest(record.id, { comment: text || '同意' })
      Message.success('已同意，授权已生效')
    } else {
      await API.mcenter.RejectAccessRequest(record.id, { comment: text })
      Message.success('已拒绝')
    }
    emit('update:visible', false)
    emit('done', { action: props.action, record })
    return true
  } catch {
    return false
  } finally {
    submitting.value = false
  }
}

const submitManual = async () => {
  await submit()
}
</script>

<style scoped>
.review-card {
  margin-bottom: 14px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.review-summary {
  color: var(--color-text-1);
  line-height: 1.5;
  font-weight: 500;
}

.review-meta {
  margin-top: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.review-reason {
  margin-bottom: 14px;
  padding: 12px 14px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.review-reason-label {
  margin-bottom: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-3);
}

.review-reason-body {
  color: var(--color-text-2);
  line-height: 1.5;
  white-space: pre-wrap;
}

.role-cap-preview {
  margin-bottom: 14px;
}

.role-cap-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.role-cap-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.role-cap-tile {
  padding: 8px 10px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  font-size: 12px;
  color: var(--color-text-1);
}

.role-cap-tile.is-more {
  color: var(--color-text-3);
}

.review-form {
  margin-bottom: 8px;
}
</style>

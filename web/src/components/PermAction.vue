<template>
  <a-tooltip :disabled="!denyReason" position="top">
    <template #content>
      <div class="perm-tip">
        <div class="perm-tip-reason">{{ denyReason }}</div>
        <button
          v-if="nextLabel"
          type="button"
          class="perm-tip-cta"
          @click.stop="goNext"
        >
          {{ nextLabel }}
          <span class="perm-tip-cta-arrow" aria-hidden="true">→</span>
        </button>
      </div>
    </template>
    <span class="perm-action-wrap" :class="{ 'is-blocked': !!denyReason }">
      <slot
        :allowed="allowed"
        :disabled="!!denyReason || disabled"
        :deny-reason="denyReason"
      />
    </span>
  </a-tooltip>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthzStore } from '@/stores/authz'
import { accessRequestRoute, hasPerm, permDenyReason } from '@/utils/perm'

const props = defineProps({
  /** 能力码，空表示不校验 */
  code: { type: String, default: '' },
  /** 额外业务禁用（与权限无关） */
  disabled: { type: Boolean, default: false },
  /** 额外阻断原因（权限通过后仍可能禁用） */
  blockReason: { type: String, default: '' },
})

const router = useRouter()
const authz = useAuthzStore()
const allowed = computed(() => hasPerm(props.code))

const permReason = computed(() => (props.code ? permDenyReason(props.code) : ''))
const denyReason = computed(() => permReason.value || props.blockReason || '')

/** 仅真正缺权限时引导申请；业务阻断（如 SoD）不误导「去申请权限」 */
const nextLabel = computed(() => {
  if (!props.code || !permReason.value) return ''
  return authz.canCreateAccessRequest() ? '去申请权限' : '查看项目空间'
})

const goNext = () => {
  if (authz.canCreateAccessRequest()) {
    router.push(accessRequestRoute(props.code || {}))
    return
  }
  router.push({ name: 'ProjectList' })
}
</script>

<style scoped>
.perm-action-wrap {
  display: inline-block;
}

.perm-action-wrap.is-blocked {
  cursor: not-allowed;
}

.perm-tip {
  max-width: 300px;
  line-height: 1.5;
}

.perm-tip-reason {
  color: rgba(255, 255, 255, 0.92);
  font-size: 13px;
}

.perm-tip-cta {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  width: 100%;
  margin-top: 10px;
  padding: 7px 12px;
  border: none;
  border-radius: 0;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: #1d2129;
  background: #fff;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.35);
  transition: background 0.15s ease, transform 0.15s ease;
}

.perm-tip-cta:hover {
  background: #f2e8ff;
  color: #531dab;
}

.perm-tip-cta:active {
  transform: translateY(1px);
}

.perm-tip-cta-arrow {
  font-size: 14px;
  line-height: 1;
}
</style>

<template>
  <section class="dwc-target-card">
    <div class="dwc-target-head">
      <span class="dwc-target-title">投放与档案</span>
      <a-tag v-if="platformKind" size="small" color="arcoblue">{{ platformKind }}</a-tag>
    </div>
    <div class="dwc-target-grid">
      <div class="dwc-target-item">
        <span class="dwc-target-key">环境</span>
        <span class="dwc-target-val">{{ unit?.env_name || unit?.environment_id || '-' }}</span>
      </div>
      <div class="dwc-target-item">
        <span class="dwc-target-key">投放目标</span>
        <span class="dwc-target-val">{{ placementText }}</span>
      </div>
      <div class="dwc-target-item">
        <span class="dwc-target-key">发布档案</span>
        <span class="dwc-target-val">{{ releaseProfileText }}</span>
      </div>
      <div class="dwc-target-item">
        <span class="dwc-target-key">单元 ID</span>
        <code class="dwc-target-val is-mono">{{ unit?.id || '-' }}</code>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import {
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
} from '@/utils/deployUnit'

const props = defineProps({
  unit: { type: Object, required: true },
})

const platformKind = computed(() => {
  const u = props.unit
  if (!u?.platform) return ''
  return `${u.platform} / ${u.kind || '-'}`
})

const placementText = computed(() => {
  const t = props.unit?.target || {}
  const parts = []
  if (t.k8s_namespace) parts.push(`NS ${t.k8s_namespace}`)
  if (t.host_group_id) parts.push(`主机组 ${t.host_group_id}`)
  if (t.facility_ref || t.cluster_ref) parts.push(t.facility_ref || t.cluster_ref)
  else if (t.facility_pool || t.cluster_pool) parts.push(`池 ${t.facility_pool || t.cluster_pool}`)
  if (t.region) parts.push(t.region)
  if (t.account_ref) parts.push(`账号 ${t.account_ref}`)
  return parts.join(' · ') || '-'
})

const releaseProfileText = computed(() => {
  const u = props.unit || {}
  const parts = []
  if (u.release_shape) parts.push(deployUnitReleaseShapeLabel(u.release_shape))
  if (u.slot_role) parts.push(deployUnitSlotRoleLabel(u.slot_role))
  if (u.lane_id) parts.push(u.lane_id)
  return parts.join(' · ') || '单槽直发'
})
</script>

<style scoped>
.dwc-target-card {
  margin-bottom: 16px;
  padding: 14px 16px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.dwc-target-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.dwc-target-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.dwc-target-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 20px;
}

.dwc-target-key {
  display: block;
  font-size: 11px;
  color: var(--color-text-3);
  margin-bottom: 2px;
}

.dwc-target-val {
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
}

.dwc-target-val.is-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

@media (max-width: 640px) {
  .dwc-target-grid {
    grid-template-columns: 1fr;
  }
}
</style>

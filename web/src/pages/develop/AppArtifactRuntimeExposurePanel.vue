<template>
  <div class="runtime-exposure-panel">
    <div class="rex-toolbar">
      <span class="rex-hint">
        运行时观测按 digest 归并 · 声明入口不等于已验证可达 · 实例明细默认不加载
      </span>
      <div class="rex-actions">
        <a-button size="small" :loading="loading" @click="$emit('refresh')">刷新</a-button>
        <a-button size="small" :loading="loading" @click="$emit('toggle-instances')">
          {{ includeInstances ? '隐藏实例明细' : '加载实例明细' }}
        </a-button>
      </div>
    </div>

    <a-empty v-if="!loading && !report" description="暂无运行时暴露面数据" />
    <a-spin v-else :loading="loading">
      <template v-if="report">
        <div class="rex-summary">
          <div class="rex-stat"><span>精确部署</span><strong>{{ report.summary?.exact_deployments || 0 }}</strong></div>
          <div class="rex-stat"><span>精确运行实例</span><strong>{{ report.summary?.exact_running_instances || 0 }}</strong></div>
          <div class="rex-stat"><span>就绪实例</span><strong>{{ report.summary?.ready_instances || 0 }}</strong></div>
          <div class="rex-stat"><span>active 入口</span><strong>{{ report.summary?.active_entrypoints || 0 }}</strong></div>
          <div class="rex-stat"><span>stale 实例</span><strong>{{ report.summary?.stale_instances || 0 }}</strong></div>
          <div class="rex-stat"><span>未解析实例</span><strong>{{ report.summary?.unresolved_instances || 0 }}</strong></div>
          <div class="rex-stat"><span>观测覆盖</span><strong>{{ report.summary?.coverage?.observed_instances || 0 }} / {{ report.summary?.coverage?.total_instances || 0 }}</strong></div>
        </div>

        <a-alert v-if="report.summary?.unresolved_instances" type="warning" class="rex-alert">
          有 {{ report.summary.unresolved_instances }} 个候选实例未取得可归因镜像观测，不能当成“无暴露”。
        </a-alert>

        <a-empty v-if="!report.deployments?.length" description="没有匹配的运行时部署" />
        <div v-for="dep in report.deployments" :key="dep.deploy_unit_id" class="rex-deployment">
          <div class="rex-deployment-head">
            <div class="rex-deployment-title">
              <a-tag :color="confidenceColor(dep.match?.confidence)" size="small">
                {{ confidenceLabel(dep.match?.confidence) }}
              </a-tag>
              <strong>{{ dep.service_name || dep.service_id }}</strong>
              <span class="muted">/ {{ dep.environment_name || dep.environment_id }}</span>
              <span class="muted">· {{ dep.deploy_unit_name || dep.deploy_unit_id }}</span>
            </div>
            <a-button
              v-if="dep.instance_count"
              type="text"
              size="small"
              @click="expandDeployment(dep)"
            >
              {{ includeInstances && expandedId === dep.deploy_unit_id ? '收起实例' : '查看实例' }}
            </a-button>
          </div>
          <div class="rex-deployment-meta">
            <span v-if="dep.slot_role">槽位 {{ dep.slot_role }}</span>
            <span v-if="dep.phase">阶段 {{ dep.phase }}</span>
            <span>实例 {{ dep.ready_instance_count || 0 }}/{{ dep.instance_count || 0 }} 就绪</span>
            <span v-if="dep.match?.basis">依据 {{ dep.match.basis }}</span>
          </div>

          <div v-if="dep.entrypoints?.declared?.length" class="rex-entrypoints">
            <span class="rex-entry-label">声明入口</span>
            <span v-for="(ep, i) in dep.entrypoints.declared" :key="'d' + i" class="rex-entry">
              {{ ep.host || '-' }}{{ ep.path || '' }}
              <small>{{ ep.scope || 'unknown' }} · {{ ep.type || '-' }} · 未探测</small>
            </span>
          </div>
          <div v-if="dep.entrypoints?.active?.length" class="rex-entrypoints">
            <span class="rex-entry-label">active 入口</span>
            <span v-for="(ep, i) in dep.entrypoints.active" :key="'a' + i" class="rex-entry">
              {{ ep.host || '-' }}{{ ep.path || '' }}
              <small>{{ ep.scope || 'unknown' }} · {{ ep.evidence }} · {{ ep.reachability }}</small>
            </span>
          </div>

          <div v-if="includeInstances && expandedId === dep.deploy_unit_id" class="rex-instances">
            <a-empty v-if="!dep.instances?.length" description="实例明细为空" />
            <div v-for="inst in dep.instances || []" :key="inst.id" class="rex-instance">
              <div class="rex-instance-line">
                <a-tag :color="inst.stale ? 'orange' : 'green'" size="small">
                  {{ inst.stale ? 'stale' : inst.status }}
                </a-tag>
                <span>{{ inst.pod_name || inst.id }}</span>
                <span v-if="inst.ready" class="muted">ready</span>
                <span v-if="inst.node_name" class="muted">· {{ inst.node_name }}</span>
                <span v-if="inst.observed_at" class="muted">· 观测 {{ formatTime(inst.observed_at) }}</span>
              </div>
              <div v-for="img in inst.images || []" :key="img.container" class="rex-image-line">
                <span class="rex-container">{{ img.container }}</span>
                <code>{{ img.observed_digest || '未解析 digest' }}</code>
                <span class="muted">{{ img.image || '' }}</span>
              </div>
            </div>
          </div>
        </div>

        <div v-if="report.unresolved?.length" class="rex-unresolved">
          <h4>未解析实例</h4>
          <div v-for="u in report.unresolved" :key="u.deploy_unit_id + u.reason" class="rex-unresolved-row">
            <code>{{ u.deploy_unit_id }}</code>
            <span class="muted">{{ u.reason }}</span>
            <strong>{{ u.instance_count }} 个实例</strong>
          </div>
        </div>
      </template>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  report: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  includeInstances: { type: Boolean, default: false },
})
const emit = defineEmits(['refresh', 'toggle-instances'])
const expandedId = ref('')

function confidenceLabel(value) {
  return { exact: '精确', suspected: '疑似', desired_only: '仅期望' }[value] || value || '-'
}
function confidenceColor(value) {
  return { exact: 'green', suspected: 'orange', desired_only: 'gray' }[value] || 'gray'
}
function formatTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? String(value) : d.toLocaleString()
}
async function expandDeployment(dep) {
  if (!props.includeInstances) {
    expandedId.value = dep.deploy_unit_id
    emit('toggle-instances')
    return
  }
  expandedId.value = expandedId.value === dep.deploy_unit_id ? '' : dep.deploy_unit_id
}
watch(
  () => props.includeInstances,
  (v) => {
    if (!v) expandedId.value = ''
  },
)
</script>

<style scoped>
.runtime-exposure-panel { width: 100%; }
.rex-toolbar { display: flex; justify-content: space-between; gap: 12px; align-items: center; margin-bottom: 12px; }
.rex-hint { color: var(--color-text-3); font-size: 12px; }
.rex-actions { display: flex; gap: 8px; }
.rex-summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(110px, 1fr)); gap: 8px; margin-bottom: 12px; }
.rex-stat { display: flex; flex-direction: column; padding: 8px 10px; border: 1px solid var(--color-border-2); border-radius: 4px; }
.rex-stat span { color: var(--color-text-3); font-size: 12px; }
.rex-stat strong { font-size: 20px; line-height: 1.5; }
.rex-alert { margin-bottom: 12px; }
.rex-deployment { border: 1px solid var(--color-border-2); border-radius: 4px; padding: 10px 12px; margin-bottom: 8px; }
.rex-deployment-head { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.rex-deployment-title { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.rex-deployment-meta { display: flex; flex-wrap: wrap; gap: 12px; color: var(--color-text-3); font-size: 12px; margin: 6px 0; }
.rex-entrypoints { display: flex; flex-wrap: wrap; align-items: baseline; gap: 8px; font-size: 12px; margin-top: 6px; }
.rex-entry-label { color: var(--color-text-3); }
.rex-entry { display: inline-flex; flex-direction: column; padding: 2px 6px; border: 1px dashed var(--color-border-2); border-radius: 3px; }
.rex-entry small { color: var(--color-text-3); }
.rex-instances { margin-top: 8px; border-top: 1px solid var(--color-border-2); padding-top: 8px; }
.rex-instance { padding: 4px 0; }
.rex-instance-line { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; font-size: 12px; }
.rex-image-line { display: flex; gap: 8px; align-items: center; margin: 2px 0 2px 8px; font-size: 12px; overflow-wrap: anywhere; }
.rex-container { font-weight: 600; }
.rex-unresolved { margin-top: 12px; }
.rex-unresolved h4 { margin-bottom: 6px; }
.rex-unresolved-row { display: flex; gap: 10px; align-items: center; font-size: 12px; padding: 2px 0; }
</style>

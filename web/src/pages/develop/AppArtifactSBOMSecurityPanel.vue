<template>
  <div class="sbom-security-panel page-panel">
    <div class="sbom-toolbar">
      <span class="muted">
        基于现有 SBOM 组件索引；安全结论来自最新 SCA / image_scan finding snapshot。
      </span>
      <a-button size="small" :loading="loading" @click="$emit('refresh')">刷新</a-button>
    </div>

    <a-spin :loading="loading">
      <a-empty
        v-if="!loading && !view"
        description="暂无 SBOM 组件索引，请先运行 shipdeck-sbom-components Job"
      />
      <template v-else-if="view">
        <div class="sbom-integrity">
          <div class="sbom-integrity-row">
            <span>制品 digest</span>
            <code>{{ view.digest || '-' }}</code>
          </div>
          <div class="sbom-integrity-row">
            <span>SBOM 内容 SHA-256</span>
            <code v-if="view.sbom_sha256">{{ view.sbom_sha256 }}</code>
            <span v-else class="sbom-missing">未绑定</span>
          </div>
          <div class="sbom-integrity-row">
            <span>组件索引 SHA-256</span>
            <code>{{ view.components_sha256 || '-' }}</code>
          </div>
        </div>

        <a-alert v-for="(w, i) in view.warnings || []" :key="i" type="warning" class="sbom-warning">
          {{ w }}
        </a-alert>

        <div class="sbom-summary">
          <span class="muted">共 {{ view.summary?.total || 0 }} 个组件</span>
          <a-tag color="red" size="small">高危/严重 {{ view.summary?.vulnerable || 0 }}</a-tag>
          <a-tag color="orange" size="small">中低危 {{ view.summary?.attention || 0 }}</a-tag>
          <a-tag color="arcoblue" size="small">当前未发现 {{ view.summary?.no_known_finding || 0 }}</a-tag>
          <a-tag color="gray" size="small">未评估 {{ view.summary?.unassessed || 0 }}</a-tag>
        </div>

        <a-empty v-if="!view.components?.length" description="当前制品没有已索引的 SBOM 组件" />
        <div v-else class="sbom-component-list">
          <div v-for="c in view.components" :key="`${c.purl || c.name}:${c.version || ''}`" class="sbom-component">
            <div class="sbom-component-head">
              <strong>{{ c.name }}</strong>
              <span class="muted">{{ c.version || '-' }} · {{ c.type || '-' }}</span>
              <a-tag :color="verdictColor(c.verdict)" size="small">{{ verdictLabel(c.verdict) }}</a-tag>
              <a-tag v-if="c.highest_severity" color="red" size="small">{{ c.highest_severity }}</a-tag>
            </div>
            <div v-if="c.purl || c.supplier" class="sbom-component-meta">
              {{ c.purl || c.supplier }}
            </div>
            <div v-if="c.findings?.length" class="sbom-finding-list">
              <div v-for="(f, i) in c.findings" :key="`${f.fingerprint || f.rule_id || i}`" class="sbom-finding">
                <a-tag color="red" size="small">{{ f.severity || 'UNKNOWN' }}</a-tag>
                <strong>{{ (f.cve_ids || []).join(', ') || f.rule_id || f.title || '-' }}</strong>
                <span class="muted">{{ f.package || f.module }} @ {{ f.installed_version }}</span>
                <span v-if="f.fixed_version" class="muted">修复版本 {{ f.fixed_version }}</span>
              </div>
            </div>
            <div v-else class="muted sbom-no-finding">
              {{ c.verdict === 'unassessed' ? '没有成功的 SCA/image_scan finding snapshot' : '当前 finding snapshot 未匹配到该组件' }}
            </div>
          </div>
        </div>
      </template>
    </a-spin>
  </div>
</template>

<script setup>
const props = defineProps({
  view: { type: Object, default: null },
  loading: { type: Boolean, default: false },
})
defineEmits(['refresh'])

function verdictLabel(value) {
  return {
    vulnerable: '有高危漏洞',
    attention: '有中低危漏洞',
    no_known_finding: '当前未发现',
    unassessed: '未评估',
  }[value] || value || '-'
}
function verdictColor(value) {
  return { vulnerable: 'red', attention: 'orange', no_known_finding: 'arcoblue', unassessed: 'gray' }[value] || 'gray'
}
</script>

<style scoped>
.sbom-security-panel { width: 100%; }
.sbom-toolbar { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 12px; }
.sbom-integrity { display: flex; flex-direction: column; gap: 4px; padding: 8px 10px; border: 1px solid var(--color-border-2); border-radius: 4px; margin-bottom: 10px; }
.sbom-integrity-row { display: flex; gap: 10px; align-items: baseline; font-size: 12px; overflow-wrap: anywhere; }
.sbom-integrity-row > span:first-child { min-width: 132px; color: var(--color-text-3); }
.sbom-missing { color: var(--color-warning-6); }
.sbom-warning { margin-bottom: 8px; }
.sbom-summary { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin: 10px 0; }
.sbom-component { border-top: 1px solid var(--color-border-2); padding: 8px 0; }
.sbom-component-head { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; font-size: 13px; }
.sbom-component-meta { color: var(--color-text-3); font-size: 12px; margin: 2px 0; overflow-wrap: anywhere; }
.sbom-finding-list { margin-top: 4px; }
.sbom-finding { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; font-size: 12px; padding: 2px 0; }
.sbom-no-finding { font-size: 12px; margin-top: 2px; }
</style>

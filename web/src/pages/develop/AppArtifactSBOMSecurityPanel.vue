<template>
  <div class="sbom-security-panel page-panel">
    <div class="sbom-toolbar">
      <span class="muted">
        基于现有 SBOM 组件索引；安全结论来自最新 SCA / image_scan finding snapshot。
      </span>
      <a-button size="small" :loading="loading" @click="emit('refresh')">刷新</a-button>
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
          <span class="muted">共 {{ view.summary?.total || 0 }} 个组件 · 原始检测</span>
          <a-tag color="red" size="small">高危/严重 {{ view.summary?.vulnerable || 0 }}</a-tag>
          <a-tag color="orange" size="small">中低危 {{ view.summary?.attention || 0 }}</a-tag>
          <a-tag color="arcoblue" size="small">当前未发现 {{ view.summary?.no_known_finding || 0 }}</a-tag>
          <a-tag color="gray" size="small">未评估 {{ view.summary?.unassessed || 0 }}</a-tag>
        </div>
        <div v-if="hasDisposition" class="sbom-summary">
          <span class="muted">安全团队评估后（仅已审批生效）</span>
          <a-tag color="red" size="small">未缓解高危 {{ effectiveSummary.vulnerable }}</a-tag>
          <a-tag color="orange" size="small">中低危 {{ effectiveSummary.attention }}</a-tag>
          <a-tag color="orange" size="small">warn {{ effectiveSummary.warn }}</a-tag>
          <a-tag color="green" size="small">评估无影响 {{ effectiveSummary.not_affected }}</a-tag>
          <a-tag color="arcoblue" size="small">当前未发现 {{ effectiveSummary.no_known_finding }}</a-tag>
          <a-tag color="gray" size="small">未评估 {{ effectiveSummary.unassessed }}</a-tag>
        </div>

        <a-empty v-if="!view.components?.length" description="当前制品没有已索引的 SBOM 组件" />
        <div v-else class="sbom-component-list">
          <div v-for="c in view.components" :key="`${c.purl || c.name}:${c.version || ''}`" class="sbom-component">
            <div class="sbom-component-head">
              <strong>{{ c.name }}</strong>
              <span class="muted">{{ c.version || '-' }} · {{ c.type || '-' }}</span>
              <a-tag :color="verdictColor(c.effective_verdict || c.verdict)" size="small">
                {{ verdictLabel(c.effective_verdict || c.verdict) }}
              </a-tag>
              <a-tag
                v-if="(c.effective_verdict || c.verdict) !== c.verdict"
                color="gray"
                size="small"
              >
                原始 {{ verdictLabel(c.verdict) }}
              </a-tag>
              <a-tag v-if="c.highest_severity" color="red" size="small">{{ c.highest_severity }}</a-tag>
            </div>
            <div v-if="c.purl || c.supplier" class="sbom-component-meta">
              {{ c.purl || c.supplier }}
            </div>
            <div v-if="c.findings?.length" class="sbom-finding-list">
              <div v-for="(f, i) in c.findings" :key="`${f.fingerprint || f.rule_id || i}`" class="sbom-finding-wrap">
                <div class="sbom-finding">
                  <a-tag color="red" size="small">{{ f.severity || 'UNKNOWN' }}</a-tag>
                  <strong>{{ (f.cve_ids || []).join(', ') || f.rule_id || f.title || '-' }}</strong>
                  <span class="muted">{{ f.package || f.module }} @ {{ f.installed_version }}</span>
                  <span v-if="f.fixed_version" class="muted">修复版本 {{ f.fixed_version }}</span>
                  <a-tag
                    v-if="f.disposition"
                    :color="dispositionColor(f.disposition)"
                    size="small"
                  >
                    {{ dispositionDecisionLabel(f.disposition.decision) }} · {{ dispositionStatusLabel(f.disposition.status) }}
                  </a-tag>
                  <a-button
                    v-if="!hasCurrentDisposition(f)"
                    type="text"
                    size="mini"
                    @click="openDisposition(c, f)"
                  >
                    人工安全评估
                  </a-button>
                  <template v-else-if="f.disposition?.status === 'pending'">
                    <a-button type="text" size="mini" @click="approveDisposition(f.disposition)">审批通过</a-button>
                    <a-button type="text" size="mini" @click="revokeDisposition(f.disposition)">撤销</a-button>
                  </template>
                  <a-button
                    v-else-if="f.disposition?.status === 'active'"
                    type="text"
                    size="mini"
                    @click="revokeDisposition(f.disposition)"
                  >
                    撤销
                  </a-button>
                </div>
                <div v-if="f.disposition" class="sbom-disposition-meta">
                  <span v-if="f.disposition.owner">owner {{ f.disposition.owner }}</span>
                  <span>到期 {{ formatTime(f.disposition.expires_at) }}</span>
                  <span v-if="f.disposition.created_by">申请 {{ f.disposition.created_by }}</span>
                  <span v-if="f.disposition.approved_by">审批 {{ f.disposition.approved_by }}</span>
                  <span v-if="f.disposition.ticket">· {{ f.disposition.ticket }}</span>
                  <span class="sbom-disposition-reason">{{ f.disposition.reason }}</span>
                </div>
              </div>
            </div>
            <div v-else class="muted sbom-no-finding">
              {{ c.verdict === 'unassessed' ? '没有成功的 SCA/image_scan finding snapshot' : '当前 finding snapshot 未匹配到该组件' }}
            </div>
          </div>
        </div>
      </template>
    </a-spin>

    <a-modal
      v-model:visible="dispositionDialogVisible"
      title="SBOM 组件 finding 人工安全评估"
      :ok-loading="dispositionSubmitting"
      :on-before-ok="submitDisposition"
    >
      <a-form layout="vertical">
        <a-alert type="info" class="sbom-warning">
          该人工评估只针对当前 artifact × 组件 × 当前 finding fingerprint，不是对组件全局免疫；
          需另一名空间管理员审批后生效，默认最长 90 天。原始 finding 与严重级始终保留。
        </a-alert>
        <a-form-item label="组件">
          <code>{{ dispositionTarget.component?.name }}@{{ dispositionTarget.component?.version || '?' }}</code>
        </a-form-item>
        <a-form-item label="finding">
          <span>{{ dispositionTarget.finding?.severity }} · {{ (dispositionTarget.finding?.cve_ids || []).join(', ') || dispositionTarget.finding?.rule_id }}</span>
        </a-form-item>
        <a-form-item label="评估结论" required>
          <a-radio-group v-model="dispositionForm.decision" direction="vertical">
            <a-radio value="warn">warn：保留告警，但不按 block 级风险处理</a-radio>
            <a-radio value="not_affected">无影响：评估确认当前制品不受该 finding 影响</a-radio>
          </a-radio-group>
        </a-form-item>
        <a-form-item label="负责人" required>
          <a-input v-model="dispositionForm.owner" placeholder="谁对该评估结论负责" />
        </a-form-item>
        <a-form-item label="到期时间" required>
          <a-date-picker
            v-model="dispositionForm.expiresAt"
            show-time
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            placeholder="最长 90 天"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item label="评估原因" required>
          <a-textarea
            v-model="dispositionForm.reason"
            placeholder="例如：仅构建期使用、运行时不可达；或已确认受影响组件不在最终镜像内"
            :auto-size="{ minRows: 3, maxRows: 6 }"
          />
        </a-form-item>
        <a-form-item label="工单 / 审批链接">
          <a-input v-model="dispositionForm.ticket" placeholder="可选，例如 SEC-123" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'

const props = defineProps({
  view: { type: Object, default: null },
  loading: { type: Boolean, default: false },
})
const emit = defineEmits(['refresh'])

const dispositionDialogVisible = ref(false)
const dispositionSubmitting = ref(false)
const dispositionTarget = reactive({ component: null, finding: null })
const dispositionForm = reactive({
  decision: 'warn',
  owner: '',
  reason: '',
  ticket: '',
  expiresAt: '',
})

const effectiveSummary = computed(() => {
  const out = { vulnerable: 0, attention: 0, warn: 0, not_affected: 0, no_known_finding: 0, unassessed: 0 }
  for (const c of props.view?.components || []) {
    const v = c.effective_verdict || c.verdict
    if (out[v] !== undefined) out[v] += 1
  }
  return out
})
const hasDisposition = computed(() =>
  (props.view?.components || []).some((c) => (c.findings || []).some((f) => !!f.disposition)),
)

function verdictLabel(value) {
  return {
    vulnerable: '有高危漏洞',
    attention: '有中低危漏洞',
    warn: '已评估 warn',
    not_affected: '已评估无影响',
    no_known_finding: '当前未发现',
    unassessed: '未评估',
  }[value] || value || '-'
}
function verdictColor(value) {
  return {
    vulnerable: 'red',
    attention: 'orange',
    warn: 'orange',
    not_affected: 'green',
    no_known_finding: 'arcoblue',
    unassessed: 'gray',
  }[value] || 'gray'
}
function dispositionDecisionLabel(value) {
  return { warn: 'warn', not_affected: '无影响' }[value] || value || '-'
}
function dispositionStatusLabel(value) {
  return { pending: '待审批', active: '已生效', expired: '已过期', revoked: '已撤销' }[value] || value || '-'
}
function dispositionColor(d) {
  if (!d) return 'gray'
  if (d.status === 'active') return d.decision === 'not_affected' ? 'green' : 'orange'
  if (d.status === 'pending') return 'arcoblue'
  return 'gray'
}
function hasCurrentDisposition(f) {
  const status = f?.disposition?.status
  return status === 'active' || status === 'pending'
}
function formatTime(value) {
  if (!value) return '-'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? String(value) : d.toLocaleString()
}
function defaultDispositionExpiry() {
  const d = new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}
function openDisposition(component, finding) {
  dispositionTarget.component = component
  dispositionTarget.finding = finding
  dispositionForm.decision = 'warn'
  dispositionForm.owner = ''
  dispositionForm.reason = ''
  dispositionForm.ticket = ''
  dispositionForm.expiresAt = defaultDispositionExpiry()
  dispositionDialogVisible.value = true
}

async function submitDisposition() {
  if (!dispositionTarget.finding?.fingerprint) {
    Message.warning('该 finding 缺少 fingerprint，无法绑定人工评估')
    return false
  }
  if (!String(dispositionForm.owner || '').trim()) {
    Message.warning('请填写负责人')
    return false
  }
  if (!dispositionForm.expiresAt) {
    Message.warning('请选择到期时间')
    return false
  }
  if (!String(dispositionForm.reason || '').trim()) {
    Message.warning('请填写评估原因')
    return false
  }
  const expires = new Date(String(dispositionForm.expiresAt).replace(' ', 'T'))
  if (Number.isNaN(expires.getTime())) {
    Message.warning('到期时间格式不正确')
    return false
  }
  dispositionSubmitting.value = true
  try {
    await API.flow.ArtifactSBOMDispositionCreate(props.view.artifact_id, {
      finding_fingerprint: dispositionTarget.finding.fingerprint,
      decision: dispositionForm.decision,
      owner: String(dispositionForm.owner).trim(),
      reason: String(dispositionForm.reason).trim(),
      ticket: String(dispositionForm.ticket || '').trim(),
      expires_at: expires.toISOString(),
    })
    Message.success('已提交组件 finding 人工安全评估，等待另一名空间管理员审批')
    dispositionDialogVisible.value = false
    emit('refresh')
    return true
  } catch (e) {
    Message.error(e?.message || '提交组件 finding 人工安全评估失败')
    return false
  } finally {
    dispositionSubmitting.value = false
  }
}

async function approveDisposition(d) {
  try {
    await API.flow.ArtifactSBOMDispositionApprove(props.view.artifact_id, d.id)
    Message.success('已审批通过，人工评估立即生效')
    emit('refresh')
  } catch (e) {
    Message.error(e?.message || '审批失败')
  }
}

async function revokeDisposition(d) {
  try {
    await API.flow.ArtifactSBOMDispositionRevoke(props.view.artifact_id, d.id)
    Message.success('已撤销，恢复原始安全结论')
    emit('refresh')
  } catch (e) {
    Message.error(e?.message || '撤销失败')
  }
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
.sbom-finding-wrap { padding: 4px 0; }
.sbom-finding { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; font-size: 12px; }
.sbom-disposition-meta { display: flex; flex-wrap: wrap; gap: 8px; margin: 2px 0 0 14px; color: var(--color-text-3); font-size: 12px; }
.sbom-disposition-reason { overflow-wrap: anywhere; }
.sbom-no-finding { font-size: 12px; margin-top: 2px; }
</style>

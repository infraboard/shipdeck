<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">质量门禁</h1>
          <a-tag color="arcoblue" size="medium">系统</a-tag>
        </div>
        <p class="detail-hero-desc">
          平台四档证据阈值基线；同等级服务共用。空间可在「项目 → 交付配置 → 质量门禁」沿用本基线或仅加严覆盖；环境页只配 warn/block。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button type="primary" :loading="saving" @click="handleSave">保存当前档</a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel detail-tabs-card">
        <a-spin :loading="loading">
          <a-tabs v-model:active-key="activeCrit" type="line" @change="onTabChange">
            <a-tab-pane
              v-for="p in profiles"
              :key="p.criticality"
              :title="profileTabTitle(p)"
            >
              <div class="profile-pane">
                <a-form layout="vertical" :model="editForm">
                  <a-row :gutter="16">
                    <a-col :span="12">
                      <a-form-item label="档位名称">
                        <a-input v-model="editForm.name" allow-clear />
                      </a-form-item>
                    </a-col>
                    <a-col :span="12">
                      <a-form-item label="启用">
                        <a-switch v-model="editForm.enabled" />
                      </a-form-item>
                    </a-col>
                  </a-row>

                  <a-divider orientation="left">证据阈值</a-divider>
                  <div
                    v-for="rule in editForm.rules"
                    :key="rule.kind"
                    class="rule-block"
                  >
                    <div class="rule-head">
                      <strong>{{ kindLabel(rule.kind) }}</strong>
                      <code>{{ rule.kind }}</code>
                      <a-checkbox v-model="rule.require">必检</a-checkbox>
                    </div>
                    <a-row :gutter="12">
                      <template v-if="rule.kind === 'unit_test'">
                        <a-col :span="8">
                          <a-form-item label="max_failed">
                            <a-input-number
                              v-model="rule.max_failed"
                              :min="0"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="min_pass_rate">
                            <a-input-number
                              v-model="rule.min_pass_rate"
                              :min="0"
                              :max="1"
                              :step="0.01"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                      </template>
                      <template v-else-if="rule.kind === 'coverage'">
                        <a-col :span="8">
                          <a-form-item label="最低全量行覆盖">
                            <a-input-number
                              v-model="rule.min_line_rate"
                              :min="0"
                              :max="1"
                              :step="0.01"
                              placeholder="如 0.80"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="最低增量覆盖">
                            <a-input-number
                              v-model="rule.min_diff_rate"
                              :min="0"
                              :max="1"
                              :step="0.01"
                              placeholder="如 0.80"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="最低分支覆盖">
                            <a-input-number
                              v-model="rule.min_branch_rate"
                              :min="0"
                              :max="1"
                              :step="0.01"
                              placeholder="可选"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                        <a-col :span="24">
                          <div class="rule-hint">
                            增量覆盖（diff_rate）需流水线配置 base_ref 并由 coverage 插件上报；未配置时勿强开此项，否则门禁易误杀。
                          </div>
                        </a-col>
                      </template>
                      <template v-else-if="rule.kind === 'code_quality'">
                        <a-col :span="8">
                          <a-form-item label="min_rating">
                            <a-input v-model="rule.min_rating" placeholder="A/B/C…" allow-clear />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="require_gate_passed">
                            <a-switch v-model="rule.require_gate_passed" />
                          </a-form-item>
                        </a-col>
                      </template>
                      <template v-else-if="rule.kind === 'sbom' || rule.kind === 'misc'">
                        <a-col :span="24">
                          <div class="rule-hint">存在性必检：勾选「必检」即要求有成功上报的该类型证据</div>
                        </a-col>
                      </template>
                      <template v-else-if="rule.kind === 'plugin'">
                        <a-col :span="8">
                          <a-form-item label="plugin_name">
                            <a-input v-model="rule.plugin_name" placeholder="例如 shipdeck-iac-normalizer" allow-clear />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="plugin_schema">
                            <a-input v-model="rule.plugin_schema" placeholder="devsecops/iac_plan@v1" allow-clear />
                          </a-form-item>
                        </a-col>
                        <a-col :span="24">
                          <div class="rule-hint">插件证据按 metrics 字段比较；不设阈值时只做存在 / 成功检查。</div>
                          <div
                            v-for="(m, mi) in (rule.metric_thresholds || [])"
                            :key="mi"
                            style="display: flex; gap: 8px; margin-bottom: 8px; align-items: center"
                          >
                            <a-input v-model="m.metric" placeholder="metric" style="width: 180px" allow-clear />
                            <a-select v-model="m.op" style="width: 100px">
                              <a-option value="lte">≤</a-option>
                              <a-option value="lt">&lt;</a-option>
                              <a-option value="gte">≥</a-option>
                              <a-option value="gt">&gt;</a-option>
                              <a-option value="eq">=</a-option>
                              <a-option value="ne">≠</a-option>
                            </a-select>
                            <a-input-number v-model="m.value" style="width: 140px" />
                            <a-button size="mini" type="text" status="danger" @click="removeMetricThreshold(rule, mi)">删除</a-button>
                          </div>
                          <a-button size="mini" type="outline" @click="addMetricThreshold(rule)">添加指标阈值</a-button>
                        </a-col>
                      </template>
                      <template v-else-if="rule.kind === 'signature'">
                        <a-col :span="8">
                          <a-form-item label="require_verified">
                            <a-switch v-model="rule.require_gate_passed" />
                          </a-form-item>
                        </a-col>
                        <a-col :span="16">
                          <div class="rule-hint">开启后要求 verified=true</div>
                        </a-col>
                      </template>
                      <template v-else>
                        <a-col :span="8">
                          <a-form-item label="max_critical">
                            <a-input-number
                              v-model="rule.max_critical"
                              :min="0"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                        <a-col :span="8">
                          <a-form-item label="max_high">
                            <a-input-number
                              v-model="rule.max_high"
                              :min="0"
                              style="width: 100%"
                            />
                          </a-form-item>
                        </a-col>
                      </template>
                    </a-row>
                  </div>
                  <template v-if="editForm.deployVerify.length">
                    <a-divider orientation="left">发布验证</a-divider>
                    <p class="rule-hint">
                      只在生产环境生效。认测试或集成环境里、正式阶段公网入口的成功证据。预发和灰度不算，压测数字不当成容量。
                    </p>
                    <p v-if="!verifyCatalogReady" class="rule-hint">当前接口还不能保存这些选项。重新编译服务后再勾选。</p>
                    <div
                      v-for="rule in editForm.deployVerify"
                      :key="rule.kind"
                      class="rule-block"
                    >
                      <a-checkbox v-model="rule.require" :disabled="!verifyCatalogReady">
                        {{ deployVerifyKindLabel(rule.kind) }}
                      </a-checkbox>
                      <code>{{ rule.kind }}</code>
                    </div>
                  </template>
                </a-form>
              </div>
            </a-tab-pane>
          </a-tabs>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import {
  ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS,
  ARTIFACT_EVIDENCE_KIND_OPTIONS,
  deployVerifyKindLabel,
  ensureArtifactCatalog,
  evidenceKindLabel,
  mergeQualityRules,
  splitQualityRules,
} from '@/utils/artifact'
import { criticalityLabel, ensureApplicationCatalog } from '@/utils/application'

const loading = ref(false)
const saving = ref(false)
const verifyCatalogReady = ref(false)
const profiles = ref([])
const activeCrit = ref('medium')
const editForm = ref({
  name: '',
  enabled: true,
  rules: [],
  deployVerify: [],
})

const kindLabel = (k) => evidenceKindLabel(k) || k
const profileTabTitle = (p) => criticalityLabel(p.criticality) || p.criticality

function addMetricThreshold(rule) {
  if (!Array.isArray(rule.metric_thresholds)) rule.metric_thresholds = []
  rule.metric_thresholds.push({ metric: '', op: 'lte', value: 0 })
}

function removeMetricThreshold(rule, index) {
  if (Array.isArray(rule.metric_thresholds)) rule.metric_thresholds.splice(index, 1)
}

const ensureRules = (rules) => {
  const byKind = Object.fromEntries((rules || []).map((r) => [r.kind, { ...r }]))
  const kinds = ARTIFACT_EVIDENCE_KIND_OPTIONS.map((o) => o.value).filter(Boolean)
  const fallback = [
    'unit_test',
    'coverage',
    'code_quality',
    'sast',
    'sca',
    'image_scan',
    'sbom',
    'signature',
    'misc',
  ]
  return (kinds.length ? kinds : fallback).map((kind) => ({
    kind,
    require: false,
    max_failed: undefined,
    min_pass_rate: undefined,
    min_line_rate: undefined,
    min_diff_rate: undefined,
    min_branch_rate: undefined,
    min_rating: '',
    require_gate_passed: false,
    max_critical: undefined,
    max_high: undefined,
    plugin_name: '',
    plugin_schema: '',
    metric_thresholds: [],
    ...(byKind[kind] || {}),
  }))
}

const loadProfileIntoForm = (p) => {
  const split = splitQualityRules(p?.rules)
  editForm.value = {
    name: p?.name || '',
    enabled: p?.enabled !== false,
    rules: ensureRules(split.rules),
    deployVerify: split.deployVerify,
  }
}

const onTabChange = (key) => {
  const p = profiles.value.find((x) => x.criticality === key)
  loadProfileIntoForm(p)
}

const load = async () => {
  try {
    loading.value = true
    await Promise.all([ensureArtifactCatalog(), ensureApplicationCatalog()])
    verifyCatalogReady.value = ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS.length > 0
    const res = await API.flow.ArtifactQualityProfiles()
    profiles.value = res?.items || []
    if (!profiles.value.find((p) => p.criticality === activeCrit.value) && profiles.value[0]) {
      activeCrit.value = profiles.value[0].criticality
    }
    loadProfileIntoForm(profiles.value.find((p) => p.criticality === activeCrit.value))
  } catch {
    Message.error('加载质量档位失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  try {
    saving.value = true
    const payload = {
      name: editForm.value.name,
      enabled: editForm.value.enabled,
      rules: mergeQualityRules(editForm.value.rules, editForm.value.deployVerify).map((r) => {
        const out = { kind: r.kind, require: !!r.require }
        if (r.max_failed != null && r.max_failed !== '') out.max_failed = Number(r.max_failed)
        if (r.min_pass_rate != null && r.min_pass_rate !== '') out.min_pass_rate = Number(r.min_pass_rate)
        if (r.min_line_rate != null && r.min_line_rate !== '') out.min_line_rate = Number(r.min_line_rate)
        if (r.min_diff_rate != null && r.min_diff_rate !== '') out.min_diff_rate = Number(r.min_diff_rate)
        if (r.min_branch_rate != null && r.min_branch_rate !== '') out.min_branch_rate = Number(r.min_branch_rate)
        if (r.min_rating) out.min_rating = r.min_rating
        if (r.require_gate_passed) out.require_gate_passed = true
        if (r.max_critical != null && r.max_critical !== '') out.max_critical = Number(r.max_critical)
        if (r.max_high != null && r.max_high !== '') out.max_high = Number(r.max_high)
        if (r.plugin_name) out.plugin_name = String(r.plugin_name).trim()
        if (r.plugin_schema) out.plugin_schema = String(r.plugin_schema).trim()
        if (Array.isArray(r.metric_thresholds) && r.metric_thresholds.length) {
          out.metric_thresholds = r.metric_thresholds
            .filter((m) => String(m?.metric || '').trim())
            .map((m) => ({
              metric: String(m.metric).trim(),
              op: m.op || 'lte',
              value: Number(m.value ?? 0),
            }))
        }
        return out
      }),
    }
    const updated = await API.flow.ArtifactQualityProfileUpdate(activeCrit.value, payload)
    const idx = profiles.value.findIndex((p) => p.criticality === activeCrit.value)
    if (idx >= 0) profiles.value[idx] = updated
    Message.success('已保存')
  } catch {
    Message.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.profile-pane {
  padding: 8px 4px 24px;
}

.rule-block {
  margin-bottom: 16px;
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.rule-head {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.rule-head code {
  font-size: 12px;
  color: var(--color-text-3);
}

.rule-hint {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 32px;
}
</style>

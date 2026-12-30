<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">质量门禁</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag :color="mode === 'custom' ? 'orangered' : 'green'" size="medium">
              {{ mode === 'custom' ? '空间加严' : '沿用系统' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            默认沿用系统四档阈值。可 clone 后仅加严；不允许比系统更松。环境 warn/block 仍在环境质量门禁页配置。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="mcenter.namespace:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">保存</a-button>
                  </span>
                </a-tooltip>
                <a-button type="primary" :loading="submitting" @click="handleSubmit">
                  保存
                </a-button>
              </template>
            </PermAction>
          </div>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <div class="form-section-head">
            <h3 class="form-section-title">策略模式</h3>
            <p class="form-section-desc">
              「沿用系统」不存空间阈值；「空间加严」会从系统 clone 四档后编辑，保存时校验不得改松。
            </p>
          </div>
          <a-radio-group v-model="mode" direction="vertical" class="mode-group">
            <a-radio value="inherit">
              <div class="mode-opt">
                <span>沿用系统默认</span>
                <span class="muted">与系统设置 · 质量门禁保持一致，系统改基线后本空间自动跟上</span>
              </div>
            </a-radio>
            <a-radio value="custom">
              <div class="mode-opt">
                <span>空间加严（clone 后修改）</span>
                <span class="muted">仅允许加严；可随时切回沿用并清空空间副本</span>
              </div>
            </a-radio>
          </a-radio-group>

          <a-alert v-if="mode === 'inherit'" type="info" show-icon class="mode-alert">
            当前沿用系统基线。可在
            <a class="inline-link" href="javascript:;" @click.prevent="goSystemProfiles">系统设置 · 质量门禁</a>
            查看全站四档数字。
          </a-alert>

          <template v-if="mode === 'custom'">
            <a-divider />
            <div class="custom-toolbar">
              <span class="muted">编辑空间副本；阈值不得低于系统同档。</span>
              <a-button size="small" @click="recloneFromSystem">重新从系统 clone</a-button>
            </div>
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
                                style="width: 100%"
                              />
                            </a-form-item>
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
                            <div class="rule-hint">存在性必检：勾选「必检」即要求有成功上报</div>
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
                        只在生产环境生效。认测试或集成环境里、正式阶段公网入口的成功证据。预发和灰度白名单验证不算，压测数字不当成容量。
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
          </template>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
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

const route = useRoute()
const router = useRouter()
const namespaceId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'delivery' },
})

const loading = ref(false)
const submitting = ref(false)
const verifyCatalogReady = ref(false)
const namespaceSnapshot = ref(null)
const mode = ref('inherit')
const systemBaseline = ref([])
const profiles = ref([])
const activeCrit = ref('medium')
const editForm = ref({ name: '', enabled: true, rules: [], deployVerify: [] })

const nsTag = computed(() => namespaceSnapshot.value?.name || namespaceSnapshot.value?.code || '')
const submitBlockReason = computed(() => {
  if (mode.value === 'custom' && !profiles.value.length) {
    return '请先从系统 clone 四档后再保存'
  }
  return ''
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

const cloneBaselineToProfiles = (baseline) =>
  (baseline || []).map((p) => {
    const split = splitQualityRules(p.rules)
    return {
      criticality: p.criticality,
      name: p.name || '',
      enabled: p.enabled !== false,
      rules: mergeQualityRules(ensureRules(split.rules), split.deployVerify),
    }
  })

const flushActiveToProfiles = () => {
  const idx = profiles.value.findIndex((p) => p.criticality === activeCrit.value)
  if (idx < 0) return
  profiles.value[idx] = {
    ...profiles.value[idx],
    name: editForm.value.name,
    enabled: editForm.value.enabled,
    rules: mergeQualityRules(editForm.value.rules, editForm.value.deployVerify),
  }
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
  flushActiveToProfiles()
  activeCrit.value = key
  loadProfileIntoForm(profiles.value.find((x) => x.criticality === key))
}

watch(mode, (v, prev) => {
  if (v === prev) return
  if (v === 'custom' && !profiles.value.length) {
    profiles.value = cloneBaselineToProfiles(systemBaseline.value)
    if (profiles.value[0]) {
      activeCrit.value = profiles.value[0].criticality
      loadProfileIntoForm(profiles.value[0])
    }
  }
})

const recloneFromSystem = () => {
  flushActiveToProfiles()
  profiles.value = cloneBaselineToProfiles(systemBaseline.value)
  const cur = profiles.value.find((p) => p.criticality === activeCrit.value) || profiles.value[0]
  if (cur) {
    activeCrit.value = cur.criticality
    loadProfileIntoForm(cur)
  }
  Message.success('已从系统重新 clone')
}

const goSystemProfiles = () => {
  router.push({ name: 'ArtifactQualityProfiles' })
}

const serializeRules = (rules) =>
  (rules || []).map((r) => {
    const out = { kind: r.kind, require: !!r.require }
    if (r.max_failed != null && r.max_failed !== '') out.max_failed = Number(r.max_failed)
    if (r.min_pass_rate != null && r.min_pass_rate !== '') out.min_pass_rate = Number(r.min_pass_rate)
    if (r.min_line_rate != null && r.min_line_rate !== '') out.min_line_rate = Number(r.min_line_rate)
    if (r.min_diff_rate != null && r.min_diff_rate !== '') out.min_diff_rate = Number(r.min_diff_rate)
    if (r.min_branch_rate != null && r.min_branch_rate !== '') {
      out.min_branch_rate = Number(r.min_branch_rate)
    }
    if (r.min_rating) out.min_rating = r.min_rating
    if (r.require_gate_passed) out.require_gate_passed = true
    if (r.max_critical != null && r.max_critical !== '') out.max_critical = Number(r.max_critical)
    if (r.max_high != null && r.max_high !== '') out.max_high = Number(r.max_high)
    return out
  })

const loadDetail = async () => {
  loading.value = true
  try {
    await Promise.all([ensureArtifactCatalog(), ensureApplicationCatalog()])
    verifyCatalogReady.value = ARTIFACT_DEPLOY_VERIFY_KIND_OPTIONS.length > 0
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    const policy = await API.flow.SpaceQualityPolicyDescribe({ namespace: ns.code })
    systemBaseline.value = policy?.system_baseline || []
    mode.value = policy?.mode === 'custom' ? 'custom' : 'inherit'
    if (mode.value === 'custom' && (policy?.profiles || []).length) {
      profiles.value = (policy.profiles || []).map((p) => ({
        criticality: p.criticality,
        name: p.name || '',
        enabled: p.enabled !== false,
        rules: p.rules || [],
      }))
    } else {
      profiles.value = []
    }
    const first =
      profiles.value.find((p) => p.criticality === activeCrit.value) || profiles.value[0]
    if (first) {
      activeCrit.value = first.criticality
      loadProfileIntoForm(first)
    }
  } catch (e) {
    Message.error(e?.message || '加载质量门禁失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const ns = namespaceSnapshot.value
  if (!ns?.code) return
  try {
    submitting.value = true
    if (mode.value === 'custom') {
      flushActiveToProfiles()
    }
    await API.flow.SpaceQualityPolicyUpsert({
      namespace: ns.code,
      mode: mode.value,
      profiles:
        mode.value === 'custom'
          ? profiles.value.map((p) => ({
              criticality: p.criticality,
              name: p.name,
              enabled: p.enabled !== false,
              rules: serializeRules(p.rules),
            }))
          : [],
    })
    Message.success('质量门禁已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败（请确认未比系统更松）')
  } finally {
    submitting.value = false
  }
}

onMounted(loadDetail)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
.form-section-head {
  margin: 0 0 12px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.mode-group {
  width: 100%;
}
.mode-opt {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
}
.mode-alert {
  margin-top: 16px;
}
.inline-link {
  color: rgb(var(--primary-6));
}
.custom-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.profile-pane {
  padding: 8px 4px 8px;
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
  line-height: 1.5;
}
.hero-submit-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}
.submit-block-hint {
  margin: 0;
  font-size: 12px;
  color: rgb(var(--danger-6));
}
.disabled-btn-wrap {
  display: inline-block;
}
</style>

<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">安全影响面</h1>
        </div>
        <p class="detail-hero-desc">
          从漏洞标识或 SBOM 组件定位受影响的制品 / digest，再查看当前服务、环境、部署单元和运行实例的暴露面。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="router.push({ name: 'ArtifactSBOMSearch' })">SBOM 组件</a-button>
        <a-button @click="router.back()">返回</a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <a-radio-group v-model="mode" type="button">
          <a-radio value="vulnerability">按漏洞标识</a-radio>
          <a-radio value="component">按 SBOM 组件</a-radio>
        </a-radio-group>

        <div class="impact-form">
          <template v-if="mode === 'vulnerability'">
            <a-input
              v-model="form.vulnerability_id"
              placeholder="CVE-2024-1234 / GHSA-xxxx / OSV-..."
              allow-clear
              style="width: 340px"
              @press-enter="search"
            />
          </template>
          <template v-else>
            <a-input v-model="form.component_name" placeholder="组件名，例如 openssl" allow-clear style="width: 200px" />
            <a-input v-model="form.component_version" placeholder="版本（可选）" allow-clear style="width: 150px" />
            <a-input v-model="form.component_purl" placeholder="purl（可选）" allow-clear style="width: 300px" />
          </template>
          <a-input v-model="form.service_id" placeholder="服务 Id（可选）" allow-clear style="width: 220px" />
          <a-input v-model="form.environment_ids" placeholder="环境 Id（可选，逗号分隔）" allow-clear style="width: 260px" />
          <a-button type="primary" :loading="loading" @click="search">查询影响面</a-button>
        </div>
        <p class="muted impact-hint">
          仅匹配当前已索引的数据：CVE 只查已成功建立的 finding snapshot，组件只查现有 SBOM 组件索引。
          未命中不代表不受影响。
        </p>

        <template v-if="result">
          <a-alert v-for="(w, i) in result.warnings || []" :key="i" type="warning" class="impact-warning">
            {{ w }}
          </a-alert>

          <a-empty v-if="!result.matches?.length" description="当前索引中没有匹配的制品" />
          <template v-else>
            <div class="impact-summary">
              <div class="impact-stat"><span>命中制品</span><strong>{{ result.matches.length }}</strong></div>
              <div class="impact-stat"><span>命中 digest</span><strong>{{ result.exposures?.items?.length || 0 }}</strong></div>
              <div class="impact-stat"><span>exact 部署</span><strong>{{ aggregate.exact_deployments }}</strong></div>
              <div class="impact-stat"><span>exact 实例</span><strong>{{ aggregate.exact_running_instances }}</strong></div>
              <div class="impact-stat"><span>active 入口</span><strong>{{ aggregate.active_entrypoints }}</strong></div>
              <div class="impact-stat"><span>未解析实例</span><strong>{{ aggregate.unresolved_instances }}</strong></div>
            </div>

            <h3 class="impact-title">命中制品</h3>
            <div v-for="m in result.matches" :key="m.artifact_id" class="impact-match">
              <router-link
                class="primary-link"
                :to="{ name: 'AppArtifactDetail', params: { id: m.artifact_id }, query: { tab: 'exposure' } }"
              >
                {{ m.artifact_id }}
              </router-link>
              <code>{{ shortDigest(m.digest) }}</code>
              <span v-if="m.service_id" class="muted">service {{ m.service_id }}</span>
              <span v-if="m.environment_id" class="muted">env {{ m.environment_id }}</span>
              <span v-if="m.component_name" class="muted">· {{ m.component_name }}@{{ m.component_version || '?' }}</span>
              <span v-if="m.purl" class="muted">· {{ m.purl }}</span>
              <span v-if="m.evidence_id" class="muted">· evidence {{ m.evidence_id }}</span>
              <span v-if="m.evidence_kind" class="muted">· {{ m.evidence_kind }}</span>
            </div>

            <h3 class="impact-title">运行时暴露面</h3>
            <div v-for="item in result.exposures?.items || []" :key="item.digest" class="impact-exposure">
              <div class="impact-exposure-head">
                <code>{{ shortDigest(item.digest) }}</code>
                <span>exact 部署 {{ item.summary?.exact_deployments || 0 }}</span>
                <span>exact 实例 {{ item.summary?.exact_running_instances || 0 }}</span>
                <span>active 入口 {{ item.summary?.active_entrypoints || 0 }}</span>
                <router-link
                  v-if="artifactIdForDigest(item.digest)"
                  class="primary-link"
                  :to="{ name: 'AppArtifactDetail', params: { id: artifactIdForDigest(item.digest) }, query: { tab: 'exposure' } }"
                >
                  查看完整暴露面 →
                </router-link>
              </div>
              <div v-for="dep in item.deployments || []" :key="dep.deploy_unit_id" class="impact-deployment">
                <span>{{ dep.service_name || dep.service_id }}</span>
                <span class="muted">/ {{ dep.environment_name || dep.environment_id }}</span>
                <span class="muted">· {{ dep.deploy_unit_name || dep.deploy_unit_id }}</span>
                <a-tag :color="confidenceColor(dep.match?.confidence)" size="small">
                  {{ dep.match?.confidence || '-' }}
                </a-tag>
                <span class="muted">实例 {{ dep.instance_count || 0 }}</span>
              </div>
            </div>
          </template>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import API from '@/api'

const router = useRouter()
const mode = ref('vulnerability')
const loading = ref(false)
const result = ref(null)
const form = reactive({
  vulnerability_id: '',
  component_name: '',
  component_version: '',
  component_purl: '',
  service_id: '',
  environment_ids: '',
})

const aggregate = computed(() => {
  const out = { exact_deployments: 0, exact_running_instances: 0, active_entrypoints: 0, unresolved_instances: 0 }
  for (const item of result.value?.exposures?.items || []) {
    out.exact_deployments += item.summary?.exact_deployments || 0
    out.exact_running_instances += item.summary?.exact_running_instances || 0
    out.active_entrypoints += item.summary?.active_entrypoints || 0
    out.unresolved_instances += item.summary?.unresolved_instances || 0
  }
  return out
})

function shortDigest(value) {
  if (!value) return '-'
  return value.length > 30 ? `${value.slice(0, 22)}…${value.slice(-8)}` : value
}
function confidenceColor(value) {
  return { exact: 'green', suspected: 'orange', desired_only: 'gray' }[value] || 'gray'
}
function artifactIdForDigest(digest) {
  return (result.value?.matches || []).find((m) => m.digest === digest)?.artifact_id || ''
}

async function search() {
  const payload = {
    service_id: form.service_id.trim(),
    environment_ids: form.environment_ids.split(',').map((v) => v.trim()).filter(Boolean),
    include_instances: false,
    page_size: 100,
  }
  if (mode.value === 'vulnerability') {
    if (!form.vulnerability_id.trim()) {
      Message.warning('请输入漏洞标识')
      return
    }
    payload.vulnerability_id = form.vulnerability_id.trim()
  } else {
    if (!form.component_name.trim() && !form.component_purl.trim()) {
      Message.warning('请输入组件名或 purl')
      return
    }
    payload.component_name = form.component_name.trim()
    payload.component_version = form.component_version.trim()
    payload.component_purl = form.component_purl.trim()
  }
  loading.value = true
  try {
    result.value = await API.flow.ArtifactRuntimeExposureSecurityImpact(payload)
  } catch (e) {
    result.value = null
    Message.error(e?.message || '查询安全影响面失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.impact-form { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin: 14px 0 8px; }
.impact-hint { font-size: 12px; margin-bottom: 14px; }
.impact-warning { margin-bottom: 8px; }
.impact-summary { display: grid; grid-template-columns: repeat(auto-fit, minmax(120px, 1fr)); gap: 8px; margin: 12px 0; }
.impact-stat { display: flex; flex-direction: column; gap: 4px; padding: 8px 10px; border: 1px solid var(--color-border-2); border-radius: 4px; }
.impact-stat span { color: var(--color-text-3); font-size: 12px; }
.impact-stat strong { font-size: 20px; }
.impact-title { margin: 18px 0 8px; font-size: 15px; }
.impact-match { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; padding: 6px 0; border-bottom: 1px solid var(--color-border-2); font-size: 12px; }
.impact-exposure { border: 1px solid var(--color-border-2); border-radius: 4px; padding: 8px 10px; margin-bottom: 8px; }
.impact-exposure-head { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; font-size: 12px; }
.impact-deployment { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; padding-top: 4px; font-size: 12px; }
</style>

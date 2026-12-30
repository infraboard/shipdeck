<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">Job 插件契约</h1>
          <a-tag color="arcoblue" size="medium">{{ total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          查看已注册的插件 manifest：schema、metrics 白名单和启用状态。新插件按契约上报 PluginEvidence，不在核心增加工具类型。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="router.back()">返回</a-button>
        <a-button type="primary" :loading="loading" @click="load">刷新</a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <a-form :model="query" layout="inline" @submit.prevent="load" style="margin-bottom: 12px">
          <a-form-item field="plugin_name" label="plugin_name">
            <a-input v-model="query.plugin_name" placeholder="例如 shipdeck-iac-normalizer" allow-clear />
          </a-form-item>
          <a-form-item field="schema" label="schema">
            <a-input v-model="query.schema" placeholder="devsecops/iac_plan@v1" allow-clear />
          </a-form-item>
          <a-button type="primary" html-type="submit" :loading="loading">查询</a-button>
        </a-form>

        <a-spin :loading="loading">
          <a-empty v-if="!items.length" description="暂无已注册插件 manifest" />
          <div v-else>
            <div
              v-for="m in items"
              :key="`${m.plugin_name}:${m.schema}`"
              style="display: flex; gap: 12px; align-items: flex-start; padding: 10px 0; border-bottom: 1px solid var(--color-border-2)"
            >
              <div style="min-width: 220px">
                <strong>{{ m.plugin_name }}</strong>
                <div class="muted">{{ m.plugin_version || '-' }}</div>
              </div>
              <div style="flex: 1; word-break: break-all">
                <div>{{ m.schema }}</div>
                <div class="muted">{{ m.description || '-' }}</div>
                <div class="muted">metrics: {{ (m.metrics || []).join(', ') || '任意' }}</div>
              </div>
              <a-tag :color="m.enabled ? 'green' : 'gray'" size="small">
                {{ m.enabled ? '已启用' : '已停用' }}
              </a-tag>
            </div>
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import API from '@/api'

const router = useRouter()
const loading = ref(false)
const total = ref(0)
const items = ref([])
const query = reactive({ plugin_name: '', schema: '' })

async function load() {
  loading.value = true
  try {
    const resp = await API.flow.ArtifactPluginManifests({
      plugin_name: query.plugin_name.trim(),
      schema: query.schema.trim(),
      limit: 200,
    })
    items.value = resp?.items || []
    total.value = resp?.total || 0
  } catch {
    items.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">SBOM 组件</h1>
          <a-tag color="arcoblue" size="medium">{{ total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          按组件名、版本或 purl 查找当前空间内制品的 SBOM 依赖；索引来自 shipdeck-sbom-components Job。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="router.push({ name: 'ArtifactSecurityImpact' })">漏洞 / 组件影响面</a-button>
        <a-button @click="router.back()">返回</a-button>
        <a-button type="primary" :loading="loading" @click="search">刷新</a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <a-form :model="query" layout="inline" @submit.prevent="search" style="margin-bottom: 12px">
          <a-form-item field="name" label="组件名">
            <a-input v-model="query.name" placeholder="例如 openssl" allow-clear />
          </a-form-item>
          <a-form-item field="version" label="版本">
            <a-input v-model="query.version" placeholder="例如 3.0.7" allow-clear />
          </a-form-item>
          <a-form-item field="purl" label="purl">
            <a-input v-model="query.purl" placeholder="pkg:..." allow-clear style="width: 280px" />
          </a-form-item>
          <a-button type="primary" html-type="submit" :loading="loading">查询</a-button>
        </a-form>

        <p class="muted" style="margin-bottom: 10px">
          当前显示 {{ items.length }} / {{ total }} 条，最多返回 100 条。
        </p>

        <a-spin :loading="loading">
          <a-empty v-if="!items.length" description="暂无匹配的 SBOM 组件" />
          <div v-else>
            <div
              v-for="c in items"
              :key="`${c.artifact_id}:${c.name}:${c.version}:${c.purl}`"
              style="display: flex; gap: 12px; align-items: center; padding: 8px 0; border-bottom: 1px solid var(--color-border-2)"
            >
              <strong style="min-width: 180px">{{ c.name }}</strong>
              <span class="muted" style="min-width: 110px">{{ c.version || '-' }} · {{ c.type || '-' }}</span>
              <span class="muted" style="flex: 1; word-break: break-all">{{ c.purl || c.supplier || '-' }}</span>
              <router-link
                v-if="c.artifact_id"
                class="primary-link"
                :to="{ name: 'AppArtifactDetail', params: { id: c.artifact_id } }"
              >
                {{ c.artifact_name || c.artifact_id }}{{ c.tag ? `@${c.tag}` : '' }}
              </router-link>
              <router-link
                v-if="c.artifact_id"
                class="primary-link"
                :to="{ name: 'AppArtifactDetail', params: { id: c.artifact_id }, query: { tab: 'exposure' } }"
              >
                运行暴露面 →
              </router-link>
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
const query = reactive({ name: '', version: '', purl: '' })

async function search() {
  loading.value = true
  try {
    const resp = await API.flow.ArtifactSBOMComponents({
      name: query.name.trim(),
      version: query.version.trim(),
      purl: query.purl.trim(),
      limit: 100,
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

onMounted(search)
</script>

<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">制品清理策略</h1>
            <a-tag color="arcoblue" size="medium">环境级</a-tag>
          </div>
          <p class="detail-hero-desc">
            按矩阵格（服务 × 变体 × 架构）保留最近 N 条；钉住与当前部署引用不受裁剪。保存后写入本环境操作记录。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button type="primary" :loading="submitting" @click="handleSubmit">保存策略</a-button>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">基本</div>
            <div class="form-grid">
              <a-form-item label="启用自动裁剪" class="is-full">
                <a-switch v-model="form.enabled" />
              </a-form-item>
              <a-form-item label="每矩阵格保留条数 (keep_last)" required>
                <a-input-number v-model="form.keep_last" :min="1" :max="500" style="width: 100%" />
              </a-form-item>
              <a-form-item label="保护近期成功部署次数">
                <a-input-number
                  v-model="form.protect_recent_deploys"
                  :min="0"
                  :max="50"
                  style="width: 100%"
                />
              </a-form-item>
            </div>

            <div class="form-section-title">TTL（天）</div>
            <div class="form-grid">
              <a-form-item label="pending 超期删除">
                <a-input-number v-model="form.pending_ttl_days" :min="0" :max="3650" style="width: 100%" />
              </a-form-item>
              <a-form-item label="deprecated 超期删除">
                <a-input-number
                  v-model="form.deprecated_ttl_days"
                  :min="0"
                  :max="3650"
                  style="width: 100%"
                />
              </a-form-item>
              <a-form-item label="yanked 审计保留">
                <a-input-number v-model="form.yanked_ttl_days" :min="0" :max="3650" style="width: 100%" />
              </a-form-item>
            </div>

            <div class="form-section-title">变体覆盖 keep_last（可选）</div>
            <div class="form-grid">
              <a-form-item label="debug">
                <a-input-number v-model="form.debug_keep" :min="0" :max="500" style="width: 100%" placeholder="留空用默认" />
              </a-form-item>
              <a-form-item label="coverage">
                <a-input-number
                  v-model="form.coverage_keep"
                  :min="0"
                  :max="500"
                  style="width: 100%"
                  placeholder="留空用默认"
                />
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const envId = String(route.params.envId || '')
const loading = ref(false)
const submitting = ref(false)

const form = reactive({
  enabled: true,
  keep_last: 30,
  pending_ttl_days: 7,
  deprecated_ttl_days: 14,
  yanked_ttl_days: 30,
  protect_recent_deploys: 3,
  debug_keep: 15,
  coverage_keep: 10,
})

const { goBack } = useFootprintBack({
  name: 'EnvDetail',
  params: { id: envId },
  query: { tab: 'artifacts' },
})

async function load() {
  loading.value = true
  try {
    const data = await API.flow.ArtifactRetentionGet({ environment_id: envId })
    form.enabled = data?.enabled !== false
    form.keep_last = data?.keep_last ?? 30
    form.pending_ttl_days = data?.pending_ttl_days ?? 7
    form.deprecated_ttl_days = data?.deprecated_ttl_days ?? 14
    form.yanked_ttl_days = data?.yanked_ttl_days ?? 30
    form.protect_recent_deploys = data?.protect_recent_deploys ?? 3
    const vo = data?.variant_overrides || {}
    form.debug_keep = vo.debug ?? 15
    form.coverage_keep = vo.coverage ?? 10
  } catch (e) {
    Message.error(e?.message || '加载策略失败')
  } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  submitting.value = true
  try {
    const variant_overrides = {}
    if (form.debug_keep > 0) variant_overrides.debug = form.debug_keep
    if (form.coverage_keep > 0) variant_overrides.coverage = form.coverage_keep
    await API.flow.ArtifactRetentionUpdate({
      environment_id: envId,
      enabled: form.enabled,
      keep_last: form.keep_last,
      pending_ttl_days: form.pending_ttl_days,
      deprecated_ttl_days: form.deprecated_ttl_days,
      yanked_ttl_days: form.yanked_ttl_days,
      protect_recent_deploys: form.protect_recent_deploys,
      variant_overrides,
    })
    Message.success('已保存清理策略')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.form-section-title {
  margin: 8px 0 12px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-title:first-child {
  margin-top: 0;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.form-grid :deep(.arco-form-item) {
  width: 100%;
}

@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>

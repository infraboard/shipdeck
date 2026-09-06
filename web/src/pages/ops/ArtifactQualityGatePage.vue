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
            <a-tag color="arcoblue" size="medium">环境级</a-tag>
          </div>
          <p class="detail-hero-desc">
            仅配置本环境是否启用门禁及失败策略（warn / block / off）。六项数字阈值在
            <a class="inline-link" href="javascript:;" @click.prevent="goProfiles">系统设置 · 质量门禁</a>
            按服务重要程度统一治理。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button type="primary" :loading="submitting" @click="handleSubmit">保存</a-button>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical">
            <div class="form-section-title">门禁模式</div>
            <div class="form-grid">
              <a-form-item label="启用质量门禁" class="is-full">
                <a-switch v-model="form.gate_enabled" />
              </a-form-item>
              <a-form-item label="失败策略 (on_fail)" class="is-full">
                <a-radio-group v-model="form.on_fail" direction="vertical">
                  <a-radio
                    v-for="opt in ARTIFACT_QUALITY_ON_FAIL_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    <div class="onfail-opt">
                      <span>{{ opt.label }}</span>
                      <span v-if="opt.description" class="muted">{{ opt.description }}</span>
                    </div>
                  </a-radio>
                </a-radio-group>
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
import { useRoute, useRouter } from 'vue-router'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ARTIFACT_QUALITY_ON_FAIL_OPTIONS,
  ensureArtifactCatalog,
} from '@/utils/artifact'

const route = useRoute()
const router = useRouter()
const envId = String(route.params.envId || '')
const { goBack } = useFootprintBack({
  name: 'EnvDetail',
  params: { id: envId },
  query: { tab: 'artifacts' },
})

const loading = ref(false)
const submitting = ref(false)
const form = reactive({
  gate_enabled: true,
  on_fail: 'warn',
})

function goProfiles() {
  router.push({ name: 'ArtifactQualityProfiles' })
}

async function load() {
  loading.value = true
  try {
    await ensureArtifactCatalog()
    const data = await API.flow.ArtifactQualityEnvSettingsGet({
      environment_id: envId,
    })
    form.gate_enabled = data?.gate_enabled !== false
    form.on_fail = data?.on_fail || 'warn'
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  submitting.value = true
  try {
    await API.flow.ArtifactQualityEnvSettingsUpdate({
      environment_id: envId,
      gate_enabled: form.gate_enabled,
      on_fail: form.on_fail,
    })
    Message.success('已保存')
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
  font-size: 14px;
  font-weight: 600;
  margin: 0 0 12px;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 24px;
}
.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}
.onfail-opt {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
}
.inline-link {
  color: rgb(var(--primary-6));
}
</style>

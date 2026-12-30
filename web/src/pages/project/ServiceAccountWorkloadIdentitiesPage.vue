<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="loading" class="page-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="router.back()">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">OIDC 工作负载身份</h1>
            <a-tag color="arcoblue" size="medium">{{ items.length }}</a-tag>
            <a-tag v-if="saName" color="purple" size="medium">{{ saName }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            将 Kubernetes ServiceAccount 等 OIDC subject 绑定到此服务账号；Workload 可用 OIDC JWT 换短期 Runtime Token，
            不需要向 Job 注入长期 API Key。
          </p>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <a-form :model="form" layout="inline" style="margin-bottom: 16px; gap: 8px">
            <a-form-item field="oidc_subject" label="OIDC subject">
              <a-input
                v-model="form.oidc_subject"
                placeholder="system:serviceaccount:shipdeck-system:shipdeck-agent"
                allow-clear
                style="width: 420px"
              />
            </a-form-item>
            <a-form-item field="description" label="说明">
              <a-input v-model="form.description" placeholder="可选" allow-clear style="width: 220px" />
            </a-form-item>
            <a-button type="primary" :loading="creating" @click="create">添加绑定</a-button>
          </a-form>

          <a-spin :loading="loading">
            <a-empty v-if="!items.length" description="暂无 OIDC workload 绑定" />
            <div v-else>
              <div
                v-for="b in items"
                :key="b.id"
                style="display: flex; gap: 12px; align-items: center; padding: 10px 0; border-bottom: 1px solid var(--color-border-2)"
              >
                <div style="flex: 1; word-break: break-all">
                  <div><strong>{{ b.oidc_subject }}</strong></div>
                  <div class="muted">{{ b.description || '-' }} · {{ b.created_by || '-' }}</div>
                </div>
                <a-tag :color="b.enabled ? 'green' : 'gray'" size="small">{{ b.enabled ? '已启用' : '已停用' }}</a-tag>
                <a-button size="small" type="text" status="danger" @click="remove(b)">删除</a-button>
              </div>
            </div>
          </a-spin>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'

const route = useRoute()
const router = useRouter()
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)
const loading = ref(false)
const creating = ref(false)
const items = ref([])
const saName = ref('')
const form = reactive({ oidc_subject: '', description: '' })

async function load() {
  loading.value = true
  try {
    const [saResp, bindResp] = await Promise.all([
      API.mcenter.ServiceAccountDetail(nsId.value, saId.value),
      API.mcenter.ServiceAccountWorkloadIdentities(nsId.value, saId.value),
    ])
    saName.value = saResp?.display_name || saResp?.user_name || ''
    items.value = bindResp?.items || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function create() {
  const subject = String(form.oidc_subject || '').trim()
  if (!subject) {
    Message.warning('请填写 OIDC subject')
    return
  }
  creating.value = true
  try {
    await API.mcenter.CreateServiceAccountWorkloadIdentity(nsId.value, saId.value, {
      oidc_subject: subject,
      description: String(form.description || '').trim(),
    })
    Message.success('已添加 OIDC workload 绑定')
    form.oidc_subject = ''
    form.description = ''
    await load()
  } catch (e) {
    Message.error(e?.message || '添加 OIDC workload 绑定失败')
  } finally {
    creating.value = false
  }
}

function remove(b) {
  Modal.warning({
    title: '删除 OIDC workload 绑定',
    content: `删除后，${b.oidc_subject} 将不能再使用该绑定换取 Runtime Token。`,
    hideCancel: false,
    onOk: async () => {
      try {
        await API.mcenter.DeleteServiceAccountWorkloadIdentity(nsId.value, saId.value, b.id)
        Message.success('已删除 OIDC workload 绑定')
        await load()
      } catch (e) {
        Message.error(e?.message || '删除 OIDC workload 绑定失败')
      }
    },
  })
}

onMounted(load)
</script>

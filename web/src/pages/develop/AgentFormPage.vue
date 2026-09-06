<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
            <a-tag v-if="editMode && form.env" color="arcoblue" size="medium">
              {{ form.env }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="flow.agent:manage">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建 Agent' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="agent-form">
            <a-form-item label="名称" field="name" :rules="[{ required: true, message: '请输入名称' }]">
              <a-input v-model="form.name" placeholder="例如：build-agent-01" allow-clear />
            </a-form-item>

            <a-form-item
              label="描述"
              field="description"
              :rules="[{ required: true, message: '请输入描述' }]"
            >
              <a-textarea
                v-model="form.description"
                placeholder="简要描述 Agent 用途"
                :auto-size="{ minRows: 3, maxRows: 5 }"
                allow-clear
              />
            </a-form-item>

            <a-row :gutter="16">
              <a-col :span="12">
                <a-form-item label="环境标签" field="env">
                  <a-input v-model="form.env" placeholder="例如：local / prod" allow-clear />
                </a-form-item>
              </a-col>
              <a-col :span="12">
                <a-form-item label="最大并发任务" field="max_running_tasks">
                  <a-input-number
                    v-model="form.max_running_tasks"
                    :min="1"
                    :max="100"
                    style="width: 100%"
                  />
                </a-form-item>
              </a-col>
            </a-row>

            <a-form-item label="特性" field="features">
              <a-select
                v-model="form.features"
                placeholder="选择 Agent 支持的特性"
                multiple
                allow-clear
              >
                <a-option value="k8s">k8s</a-option>
                <a-option value="aws_jar">aws_jar</a-option>
                <a-option value="aws_sam">aws_sam</a-option>
                <a-option value="static_web">static_web</a-option>
              </a-select>
            </a-form-item>

            <a-form-item label="启用状态" field="enabled">
              <a-switch v-model="form.enabled" />
            </a-form-item>

            <a-form-item label="应用层加密 API Key Id" field="enc_api_key_id">
              <a-input
                v-model="form.enc_api_key_id"
                placeholder="已启用 MLE 的 API Key 数字 Id，可空"
                allow-clear
              />
              <template #extra>
                绑定后，调度到本 Agent 的 Job 敏感入参（Secret 引用、Runtime Token 等）将以 JWE
                密封下发。Agent 配置文件需设置
                <code>enc_private_key_file</code>
                指向配对私钥。到「服务账号 → API Key 详情」启用加密后复制 Id。
              </template>
            </a-form-item>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'AgentList' })

const loading = ref(false)
const submitting = ref(false)
const agentId = computed(() => route.params.id)
const editMode = computed(() => !!agentId.value)

const form = ref({
  name: '',
  description: '',
  env: '',
  max_running_tasks: 5,
  features: [],
  enabled: true,
  enc_api_key_id: '',
})

const existingMetadata = ref({})

const heroTitle = computed(() => {
  if (editMode.value) {
    return form.value.name.trim() || '编辑 Agent'
  }
  return '新建 Agent'
})

const heroDesc = computed(() => {
  if (editMode.value) {
    return form.value.description.trim() || '更新 Agent 基本信息与运行配置'
  }
  return '配置流水线执行 Agent 的名称、特性与并发能力'
})

const fillForm = (data) => {
  existingMetadata.value = { ...(data.metadata || {}) }
  form.value = {
    name: data.name || '',
    description: data.description || '',
    env: data.label?.env || '',
    max_running_tasks: data.max_running_tasks || 5,
    features: [...(data.feature || data.features || [])],
    enabled: data.enabled !== false,
    enc_api_key_id: data.metadata?.enc_api_key_id || '',
  }
}

const loadDetail = async () => {
  if (!editMode.value) return
  try {
    loading.value = true
    const data = await API.flow.AgentDetail(agentId.value)
    fillForm(data)
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!form.value.name.trim()) {
    Message.error('请输入名称')
    return
  }
  if (!form.value.description.trim()) {
    Message.error('请输入描述')
    return
  }

  const metadata = { ...existingMetadata.value }
  const encId = String(form.value.enc_api_key_id || '').trim()
  if (encId) {
    metadata.enc_api_key_id = encId
  } else {
    delete metadata.enc_api_key_id
    delete metadata.enc_kid
  }

  const payload = {
    name: form.value.name.trim(),
    description: form.value.description.trim(),
    enabled: form.value.enabled,
    max_running_tasks: form.value.max_running_tasks,
    feature: form.value.features,
    label: form.value.env ? { env: form.value.env.trim() } : {},
    metadata,
  }

  try {
    submitting.value = true
    if (editMode.value) {
      await API.flow.UpdateAgent(agentId.value, payload)
      Message.success('Agent 更新成功')
    } else {
      await API.flow.CreateAgent(payload)
      Message.success('Agent 创建成功')
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
</style>

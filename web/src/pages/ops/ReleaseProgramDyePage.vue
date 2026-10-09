<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading || submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">入口白名单</h1>
            <a-tag v-if="status" color="orangered" size="medium">{{ statusLabel }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            {{ heroDesc }}
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button v-if="ruleLink" @click="goRule">规则详情</a-button>
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="mdeploy.release:write"
            :disabled="!!deleteBlockReason"
            :block-reason="deleteBlockReason"
          >
            <template #default="{ disabled }">
              <a-button status="danger" :disabled="disabled" :loading="deleting" @click="handleDelete">
                删除规则
              </a-button>
            </template>
          </PermAction>
          <PermAction
            code="mdeploy.release:write"
            :disabled="!!submitBlockReason"
            :block-reason="submitBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                保存
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form layout="vertical" class="deploy-unit-form">
            <p v-if="submitBlockReason" class="form-block-reason">{{ submitBlockReason }}</p>
            <a-form-item label="key" class="is-full">
              <a-select v-model="selectedKey" placeholder="不选则用网关默认 key" allow-clear>
                <a-option v-for="item in keys" :key="item.name" :value="item.name" :label="item.name" />
              </a-select>
              <template #extra>{{ keyHint }}</template>
            </a-form-item>
            <a-form-item label="这次放行的值" class="is-full" required>
              <a-textarea v-model="valuesText" placeholder="每行一个" :auto-size="{ minRows: 4, maxRows: 10 }" />
              <template #extra>保存即写入入口路由。确认后只在入口盖 x-release-tag。下游只认这个标签选本场版本，不会再跑白名单，也不进灰度白名单验证临时槽。</template>
            </a-form-item>
            <p v-for="item in warnings" :key="item.rule_id" class="form-block-reason">{{ item.message }}</p>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { ensureGatewayCatalog, gatewayAdmitStatusLabel } from '@/utils/gateway'

const route = useRoute()
const router = useRouter()
const programId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({
  name: 'ReleaseProgramDetail',
  params: { id: route.params.id },
})

const loading = ref(false)
const submitting = ref(false)
const deleting = ref(false)
const programName = ref('')
const blockReason = ref('')
const keys = ref([])
const selectedKey = ref('')
const valuesText = ref('')
const status = ref('')
const gatewayId = ref('')
const ruleId = ref('')
const warnings = ref([])

const heroDesc = computed(() => `${programName.value || '这次全链路'}。模式和 key 在网关上，这里只填这次放行的值。`)

const keyHint = computed(() => {
  const hit = keys.value.find((item) => item.name === selectedKey.value)
  if (hit?.description) return hit.description
  const fallback = keys.value.find((item) => item.default)
  return fallback ? `不选则使用 ${fallback.name}。${fallback.description || ''}` : ''
})

function parseValues() {
  return valuesText.value.split(/[\n,]/).map((item) => item.trim()).filter(Boolean)
}

const statusLabel = computed(() => (status.value ? gatewayAdmitStatusLabel(status.value) : ''))

const ruleLink = computed(() => {
  if (!gatewayId.value || !ruleId.value) return null
  return { name: 'GatewayAdmitRule', params: { id: gatewayId.value, ruleId: ruleId.value } }
})

function goRule() {
  if (ruleLink.value) router.push(ruleLink.value)
}

const submitBlockReason = computed(() => {
  if (loading.value) return ''
  if (blockReason.value) return blockReason.value
  const count = parseValues().length
  if (!count) return '请至少填写一个放行值'
  if (count > 200) return '放行值不能超过 200 条'
  return ''
})

const deleteBlockReason = computed(() => {
  if (loading.value) return ''
  if (blockReason.value) return blockReason.value
  if (!status.value) return '还没有规则'
  if (status.value === 'delete_pending' || status.value === 'deleted') return '已经标记删除，等插件确认'
  return ''
})

const loadDetail = async () => {
  loading.value = true
  try {
    const [detail, form] = await Promise.all([
      API.mdeploy.ReleaseProgramDetail(programId.value),
      API.mdeploy.ReleaseProgramAdmit(programId.value),
    ])
    programName.value = detail?.name || ''
    blockReason.value = form?.block_reason || ''
    keys.value = form?.keys || []
    selectedKey.value = form?.rule?.key || ''
    valuesText.value = (form?.rule?.values || []).join('\n')
    status.value = form?.rule?.status || ''
    gatewayId.value = form?.gateway_id || ''
    ruleId.value = form?.rule?.id || ''
  } catch (e) {
    blockReason.value = e?.message || '加载失败'
    Message.error(blockReason.value)
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) return
  submitting.value = true
  try {
    const form = await API.mdeploy.SaveReleaseProgramAdmit(programId.value, {
      key: selectedKey.value || '',
      values: parseValues(),
    })
    warnings.value = form?.warnings || []
    status.value = form?.rule?.status || 'pending'
    gatewayId.value = form?.gateway_id || gatewayId.value
    ruleId.value = form?.rule?.id || ruleId.value
    if (form?.sync_failed) Message.warning(form?.sync_message || '规则已写入，同步没有发起')
    else Message.success(form?.sync_message || warnings.value[0]?.message || '规则已写入网关清单，当前未生效')
    if (!warnings.value.length && !form?.sync_failed) goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleDelete = () => {
  if (deleteBlockReason.value) return
  Modal.confirm({
    title: '删除入口白名单？',
    content: '只标记删除并立刻发起同步，全链路不因此结束。插件确认后不再盖标。',
    onOk: async () => {
      deleting.value = true
      try {
        const form = await API.mdeploy.DeleteReleaseProgramAdmit(programId.value)
        status.value = form?.rule?.status || 'delete_pending'
        gatewayId.value = form?.gateway_id || gatewayId.value
        ruleId.value = form?.rule?.id || ruleId.value
        warnings.value = []
        if (form?.sync_failed) {
          Message.warning(form?.sync_message || '已标记删除，同步没有发起')
          return
        }
        Message.success(form?.sync_message || '已标记删除，等待数据面确认')
        goBack()
      } catch (e) {
        Message.error(e?.message || '删除失败')
      } finally {
        deleting.value = false
      }
    },
  })
}

onMounted(async () => {
  await ensureGatewayCatalog()
  await loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.form-block-reason {
  margin: 0 0 12px;
  color: rgb(var(--orange-6));
  font-size: 13px;
  line-height: 1.5;
}
</style>

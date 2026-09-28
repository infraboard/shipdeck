<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">智能体档位</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag v-if="view?.unrestricted" color="gray" size="medium">不限制</a-tag>
            <a-tag v-else color="green" size="medium">已限制</a-tag>
          </div>
          <p class="detail-hero-desc">
            控制本空间可以开通哪些用途档位。L0 只读必须保留；取消 L3 后不能再新建运维智能体（已有账号不自动吊销）。AI Debug 由系统管理员在智能体上绑定，不在本页开关。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button
            v-if="view && !view.unrestricted"
            status="warning"
            :loading="clearing"
            @click="handleClear"
          >
            恢复全部允许
          </a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="mcenter.service_account:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">保存</a-button>
                  </span>
                </a-tooltip>
                <a-button type="primary" :loading="submitting" @click="handleSubmit">保存</a-button>
              </template>
            </PermAction>
          </div>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <div class="form-section-head">
            <h3 class="form-section-title">允许的用途档位</h3>
            <p class="form-section-desc">
              全选等于不限制。L0 不可关闭。这只限制新建/改绑智能体，不改变作业角色规范（L0 研发仍可安装研发套装）。
            </p>
          </div>
          <div class="purpose-list">
            <label
              v-for="p in purposeOptions"
              :key="p.value"
              class="purpose-row"
              :class="{ 'is-locked': p.value === 'L0' }"
            >
              <a-checkbox
                :model-value="selected.includes(p.value)"
                :disabled="p.value === 'L0'"
                @change="(v) => togglePurpose(p.value, v)"
              />
              <div class="purpose-main">
                <div class="purpose-title-row">
                  <span class="purpose-title">{{ p.label || p.value }}</span>
                  <a-tag size="small">{{ p.value }}</a-tag>
                  <a-tag v-if="p.risk === 'high'" size="small" color="red">高危</a-tag>
                </div>
                <p class="purpose-desc">{{ p.description || p.hint || '' }}</p>
              </div>
            </label>
          </div>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { ensureAiCatalog, AI_AGENT_PURPOSE_OPTIONS } from '@/utils/aiCatalog'

const route = useRoute()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'ai' },
})

const loading = ref(false)
const submitting = ref(false)
const clearing = ref(false)
const namespaceSnapshot = ref(null)
const view = ref(null)
const selected = ref(['L0'])

const purposeOptions = computed(() =>
  (AI_AGENT_PURPOSE_OPTIONS || []).filter((p) => !p.admin_only),
)
const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  if (!selected.value.includes('L0')) return '必须保留 L0 只读智能体'
  if (!selected.value.length) return '请至少保留一个档位'
  return ''
})

const togglePurpose = (value, checked) => {
  if (value === 'L0') return
  const set = new Set(selected.value)
  if (checked) set.add(value)
  else set.delete(value)
  if (!set.has('L0')) set.add('L0')
  selected.value = [...set]
}

const fillSelected = (pol) => {
  if (!pol || pol.unrestricted) {
    selected.value = purposeOptions.value.map((p) => p.value).filter(Boolean)
    return
  }
  const list = [...(pol.allowed_purposes || [])]
  if (!list.includes('L0')) list.unshift('L0')
  selected.value = list
}

const loadDetail = async () => {
  loading.value = true
  try {
    await ensureAiCatalog()
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    const data = await API.ai.GetAgentPolicy(ns.code)
    view.value = data
    fillSelected(data)
  } catch {
    namespaceSnapshot.value = null
    view.value = null
    Message.error('加载智能体档位策略失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const code = namespaceSnapshot.value?.code
  if (!code) return
  try {
    submitting.value = true
    await API.ai.PutAgentPolicy({
      namespace: code,
      allowed_purposes: selected.value,
    })
    Message.success('智能体档位策略已保存')
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

const handleClear = () => {
  const code = namespaceSnapshot.value?.code
  if (!code) return
  Modal.confirm({
    title: '恢复全部允许？',
    content: '之后可以再次开通 L3 等全部档位。已有智能体不受影响。',
    onOk: async () => {
      clearing.value = true
      try {
        await API.ai.DeleteAgentPolicy(code)
        Message.success('已恢复全部允许')
        goBack()
      } finally {
        clearing.value = false
      }
    },
  })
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
  margin: 0 0 16px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
}
.purpose-list {
  display: grid;
  gap: 8px;
}
.purpose-row {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 12px;
  border: 1px solid var(--color-border-2);
  cursor: pointer;
}
.purpose-row.is-locked {
  cursor: default;
}
.purpose-main {
  min-width: 0;
  flex: 1;
}
.purpose-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.purpose-title {
  font-weight: 600;
}
.purpose-desc {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}
.hero-submit-wrap {
  display: inline-flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}
.submit-block-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}
.disabled-btn-wrap {
  display: inline-block;
}
</style>

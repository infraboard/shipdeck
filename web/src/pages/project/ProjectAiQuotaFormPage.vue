<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">LLM 配额</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag v-if="view?.source === 'override'" color="green" size="medium">已覆盖</a-tag>
            <a-tag v-else color="gray" size="medium">平台默认</a-tag>
          </div>
          <p class="detail-hero-desc">
            覆盖本空间页内助手的 rpm / 日 token / 并发。清空字段表示继承平台；0 表示不限额。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button
            v-if="view?.source === 'override'"
            status="warning"
            :loading="clearing"
            @click="handleClear"
          >
            清除覆盖
          </a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="ai.quota:manage">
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

      <div class="detail-body policy-layout">
        <div class="form-card page-panel">
          <a-form :model="form" layout="vertical" class="policy-form">
            <div class="form-section-head">
              <h3 class="form-section-title">空间覆盖</h3>
              <p class="form-section-desc">留空 = 继承平台默认；填写 0 = 该项不限额。</p>
            </div>
            <a-form-item label="每分钟调用上限 (rpm)" field="space_rpm">
              <a-input-number
                v-model="form.space_rpm"
                :min="0"
                :max="100000"
                placeholder="继承平台"
                allow-clear
                style="width: 220px"
              />
              <div class="form-hint">平台默认：{{ platLabel(platform.space_rpm) }}</div>
            </a-form-item>
            <a-form-item label="每日 token 上限" field="space_daily_tokens">
              <a-input-number
                v-model="form.space_daily_tokens"
                :min="0"
                :max="100000000"
                placeholder="继承平台"
                allow-clear
                style="width: 220px"
              />
              <div class="form-hint">平台默认：{{ platLabel(platform.space_daily_tokens) }}</div>
            </a-form-item>
            <a-form-item label="空间并发上限" field="max_inflight_per_space">
              <a-input-number
                v-model="form.max_inflight_per_space"
                :min="0"
                :max="1000"
                placeholder="继承平台"
                allow-clear
                style="width: 220px"
              />
              <div class="form-hint">平台默认：{{ platLabel(platform.max_inflight_per_space) }}</div>
            </a-form-item>
            <a-form-item label="用户并发上限" field="max_inflight_per_user">
              <a-input-number
                v-model="form.max_inflight_per_user"
                :min="0"
                :max="1000"
                placeholder="继承平台"
                allow-clear
                style="width: 220px"
              />
              <div class="form-hint">平台默认：{{ platLabel(platform.max_inflight_per_user) }}</div>
            </a-form-item>
          </a-form>
        </div>

        <aside class="policy-aside page-panel">
          <div class="aside-block">
            <h4 class="aside-title">生效策略</h4>
            <dl class="aside-facts">
              <div><dt>rpm</dt><dd>{{ platLabel(effective.space_rpm) }}</dd></div>
              <div><dt>日 token</dt><dd>{{ platLabel(effective.space_daily_tokens) }}</dd></div>
              <div><dt>空间并发</dt><dd>{{ platLabel(effective.max_inflight_per_space) }}</dd></div>
              <div><dt>用户并发</dt><dd>{{ platLabel(effective.max_inflight_per_user) }}</dd></div>
              <div><dt>计数后端</dt><dd>{{ effective.backend || platform.backend || 'memory' }}</dd></div>
            </dl>
          </div>
          <div class="aside-block">
            <h4 class="aside-title">说明</h4>
            <p class="aside-text">
              仅影响页内 `/assistant/chat`。超限回落规则引擎并提示，不 5xx。项目智能体（MCP / OpenAPI）不走此配额。
            </p>
          </div>
        </aside>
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

const form = ref({
  space_rpm: undefined,
  space_daily_tokens: undefined,
  max_inflight_per_space: undefined,
  max_inflight_per_user: undefined,
})

const platform = computed(() => view.value?.platform || {})
const effective = computed(() => view.value?.effective || {})

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  return ''
})

const platLabel = (v) => {
  if (v == null || v === '') return '不限'
  if (Number(v) === 0) return '不限'
  return String(v)
}

const fillForm = (ov) => {
  form.value = {
    space_rpm: ov?.space_rpm ?? undefined,
    space_daily_tokens: ov?.space_daily_tokens ?? undefined,
    max_inflight_per_space: ov?.max_inflight_per_space ?? undefined,
    max_inflight_per_user: ov?.max_inflight_per_user ?? undefined,
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    const data = await API.ai.GetSpaceQuota(ns.code)
    view.value = data
    fillForm(data?.override)
  } catch {
    namespaceSnapshot.value = null
    view.value = null
    Message.error('加载 LLM 配额失败')
  } finally {
    loading.value = false
  }
}

const toNullableInt = (v) => {
  if (v === undefined || v === null || v === '') return null
  const n = Number(v)
  return Number.isFinite(n) ? n : null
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
    await API.ai.PutSpaceQuota({
      namespace: code,
      space_rpm: toNullableInt(form.value.space_rpm),
      space_daily_tokens: toNullableInt(form.value.space_daily_tokens),
      max_inflight_per_space: toNullableInt(form.value.max_inflight_per_space),
      max_inflight_per_user: toNullableInt(form.value.max_inflight_per_user),
    })
    Message.success('LLM 配额已保存')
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
    title: '清除配额覆盖？',
    content: '将恢复平台默认配额策略。',
    onOk: async () => {
      clearing.value = true
      try {
        await API.ai.DeleteSpaceQuota(code)
        Message.success('已清除覆盖')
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
.policy-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 16px;
  align-items: start;
}
.form-section-head {
  margin: 0 0 12px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc,
.form-hint {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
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
.policy-aside {
  padding: 16px;
}
.aside-block + .aside-block {
  margin-top: 20px;
}
.aside-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
}
.aside-text {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.aside-facts {
  margin: 0;
  display: grid;
  gap: 8px;
}
.aside-facts div {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
}
.aside-facts dt {
  color: var(--color-text-3);
}
.aside-facts dd {
  margin: 0;
  font-variant-numeric: tabular-nums;
}
@media (max-width: 900px) {
  .policy-layout {
    grid-template-columns: 1fr;
  }
}
</style>

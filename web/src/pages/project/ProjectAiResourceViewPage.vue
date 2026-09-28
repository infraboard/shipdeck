<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ hit?.title || '角色基线' }}</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
            <a-tag v-if="hit?.platform_edited" size="small" color="arcoblue">平台已改</a-tag>
            <a-tag v-else size="small">继承自角色</a-tag>
            <a-tag v-if="hit?.enabled === false" size="small" color="orangered">已停用</a-tag>
          </div>
          <p class="detail-hero-desc">
            只读查看角色基线。要改本空间内容请点「覆盖」；改全平台工种通用文请到作业规范页。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">返回</a-button>
          <PermAction code="ai.resource:manage">
            <template #default="{ disabled, reason }">
              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                <span class="disabled-btn-wrap">
                  <a-button type="primary" :disabled="true">覆盖</a-button>
                </span>
              </a-tooltip>
              <a-button v-else type="primary" @click="goOverlay">覆盖</a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div v-if="hit" class="detail-body">
        <div class="detail-blocks">
          <section class="detail-block">
            <h3 class="detail-block-title">基本信息</h3>
            <div class="detail-fields">
              <div class="detail-field">
                <div class="detail-field-label">作业角色</div>
                <div class="detail-field-value">{{ audienceLabel(hit.audience) }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">类型</div>
                <div class="detail-field-value">{{ kindLabel(hit.kind) }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">逻辑名</div>
                <div class="detail-field-value">{{ hit.logical_name || 'default' }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">消费</div>
                <div class="detail-field-value">{{ consumeLabel(hit.consume) }}</div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">升档提示</div>
                <div class="detail-field-value">
                  {{ hit.grant_hint ? grantHintLabel(hit.grant_hint) : '—' }}
                </div>
              </div>
              <div class="detail-field">
                <div class="detail-field-label">revision</div>
                <div class="detail-field-value">{{ hit.revision || 0 }}</div>
              </div>
              <div class="detail-field is-full">
                <div class="detail-field-label">Id</div>
                <div class="detail-field-value is-muted">{{ hit.id }}</div>
              </div>
              <div v-if="pinHint" class="detail-field is-full">
                <div class="detail-field-label">钉盘落点（Cursor）</div>
                <div class="detail-field-value">
                  <code>{{ pinHint }}</code>
                </div>
              </div>
            </div>
          </section>

          <section class="detail-block">
            <h3 class="detail-block-title">正文</h3>
            <MarkdownView v-if="hit.kind !== 'mcp_snippet'" :content="hit.body || ''" />
            <pre v-else class="body-json">{{ hit.body || '' }}</pre>
          </section>
        </div>
      </div>
      <a-empty v-else-if="!loading" description="未找到该资源" />
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ensureAiCatalog,
  AI_AUDIENCE_OPTIONS,
  AI_RESOURCE_KIND_OPTIONS,
  AI_CONSUME_OPTIONS,
  AI_GRANT_HINT_OPTIONS,
  pinPathHintFor,
} from '@/utils/aiCatalog'

const route = useRoute()
const router = useRouter()
const namespaceId = computed(() => route.params.id)
const resourceId = computed(() => route.params.rid)
const { goBack } = useFootprintBack({
  name: 'ProjectAiResourceList',
  params: { id: namespaceId.value },
})

const loading = ref(true)
const namespaceSnapshot = ref(null)
const hit = ref(null)

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)
const audienceLabel = (v) =>
  (AI_AUDIENCE_OPTIONS || []).find((o) => o.value === v)?.label || v || '—'
const kindLabel = (v) =>
  (AI_RESOURCE_KIND_OPTIONS || []).find((o) => o.value === v)?.label || v || '—'
const consumeLabel = (v) =>
  (AI_CONSUME_OPTIONS || []).find((o) => o.value === v)?.label || v || '—'
const grantHintLabel = (v) =>
  (AI_GRANT_HINT_OPTIONS || []).find((o) => o.value === v)?.label || v || ''

const pinHint = computed(() => {
  if (!hit.value) return ''
  const consume = hit.value.consume || ''
  if (consume === 'live') return ''
  return pinPathHintFor('cursor', {
    kind: hit.value.kind,
    audience: hit.value.audience,
    logicalName: hit.value.logical_name,
  })
})

const goOverlay = () => {
  if (!hit.value) return
  router.push({
    name: 'ProjectAiResourceCreate',
    params: { id: namespaceId.value },
    query: {
      from: hit.value.baseline_id || hit.value.id,
      kind: hit.value.kind,
      audience: hit.value.audience,
      logical_name: hit.value.logical_name,
      title: hit.value.title,
    },
  })
}

onMounted(async () => {
  loading.value = true
  try {
    namespaceSnapshot.value = await API.mcenter.NamespaceDetail(namespaceId.value)
    await ensureAiCatalog()
    const code = namespaceSnapshot.value?.code
    hit.value = await API.ai.GetAIResource(resourceId.value, code)
  } catch (e) {
    hit.value = null
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
.disabled-btn-wrap {
  display: inline-block;
}
.body-json {
  margin: 0;
  padding: 12px;
  background: var(--color-fill-2);
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>

<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ isEdit ? '编辑 Runbook' : '新建 Runbook' }}</h1>
            <a-tag v-if="nsTag" color="arcoblue" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            inline 正文与 URI 至少填一项；正文上限约 4000 字，注入 Pack 前脱敏。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <div class="hero-submit-wrap">
            <p v-if="submitBlockReason" class="submit-block-hint">{{ submitBlockReason }}</p>
            <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">保存</a-button>
              </span>
            </a-tooltip>
            <PermAction v-else code="ai.knowledge:manage">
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
          <a-form :model="form" layout="vertical">
            <div class="form-section-head">
              <h3 class="form-section-title">基本信息</h3>
            </div>
            <a-form-item label="标题" field="title" required>
              <a-input v-model="form.title" placeholder="如：Agent 离线排障" allow-clear />
            </a-form-item>
            <a-form-item
              label="适用 Surface"
              field="surfaces"
              tooltip="空=按 tags 与 surface 默认标签匹配；选 * 匹配全部"
            >
              <a-select
                v-model="form.surfaces"
                multiple
                allow-clear
                allow-search
                placeholder="可选"
              >
                <a-option value="*" label="*（全部 surface）" />
                <a-option
                  v-for="opt in surfaceOptions"
                  :key="opt.value"
                  :value="opt.value"
                  :label="opt.label || opt.value"
                />
              </a-select>
            </a-form-item>
            <a-form-item label="Tags" field="tags_text" tooltip="逗号或换行分隔">
              <a-textarea
                v-model="form.tags_text"
                placeholder="例如：agent, pipeline"
                :auto-size="{ minRows: 2, maxRows: 4 }"
                allow-clear
              />
            </a-form-item>
            <a-form-item label="启用" field="enabled">
              <a-switch v-model="form.enabled" />
            </a-form-item>

            <div class="form-section-head">
              <h3 class="form-section-title">内容</h3>
              <p class="form-section-desc">正文与链接至少一项；有正文时优先注入 Pack。</p>
            </div>
            <a-form-item label="Markdown 正文" field="inline_markdown">
              <a-textarea
                v-model="form.inline_markdown"
                placeholder="排障步骤…"
                :auto-size="{ minRows: 8, maxRows: 20 }"
                allow-clear
              />
              <div class="form-hint">{{ inlineLen }} / 4000 字符</div>
            </a-form-item>
            <a-form-item label="外部 URI" field="uri">
              <a-input
                v-model="form.uri"
                placeholder="可选：Wiki / 文档链接"
                allow-clear
              />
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
const namespaceId = computed(() => route.params.id)
const entryId = computed(() => route.params.entryId)
const isEdit = computed(() => !!entryId.value)

const { goBack } = useFootprintBack({
  name: 'ProjectAiKnowledgeList',
  params: { id: namespaceId.value },
})

const loading = ref(false)
const submitting = ref(false)
const namespaceSnapshot = ref(null)
const surfaceOptions = ref([])

const form = ref({
  id: '',
  title: '',
  surfaces: [],
  tags_text: '',
  inline_markdown: '',
  uri: '',
  enabled: true,
})

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)
const inlineLen = computed(() => Array.from(String(form.value.inline_markdown || '')).length)

const submitBlockReason = computed(() => {
  if (!namespaceSnapshot.value?.code) return '空间信息加载中'
  if (!String(form.value.title || '').trim()) return '请填写标题'
  const body = String(form.value.inline_markdown || '').trim()
  const uri = String(form.value.uri || '').trim()
  if (!body && !uri) return '正文与 URI 至少填一项'
  if (inlineLen.value > 4000) return '正文超过 4000 字符上限'
  return ''
})

const parseTags = (raw) =>
  String(raw || '')
    .split(/[,\n]/)
    .map((s) => s.trim())
    .filter(Boolean)

const fillForm = (e) => {
  form.value = {
    id: e?.id || '',
    title: e?.title || '',
    surfaces: Array.isArray(e?.surfaces) ? [...e.surfaces] : [],
    tags_text: Array.isArray(e?.tags) ? e.tags.join(', ') : '',
    inline_markdown: e?.inline_markdown || '',
    uri: e?.uri || '',
    enabled: e?.enabled !== false,
  }
}

const load = async () => {
  loading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    try {
      const cat = await API.ai.Catalog()
      surfaceOptions.value = (cat?.surfaces || []).map((s) => ({
        value: s.value,
        label: s.label || s.value,
      }))
    } catch {
      surfaceOptions.value = []
    }
    if (isEdit.value) {
      const resp = await API.ai.ListKnowledge({ namespace: ns.code })
      const found = (resp?.items || []).find((it) => it.id === entryId.value)
      if (!found) {
        Message.error('条目不存在')
        goBack()
        return
      }
      fillForm(found)
    }
  } catch {
    Message.error('加载失败')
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
    await API.ai.UpsertKnowledge({
      id: form.value.id || undefined,
      namespace: code,
      title: String(form.value.title || '').trim(),
      surfaces: form.value.surfaces || [],
      tags: parseTags(form.value.tags_text),
      inline_markdown: String(form.value.inline_markdown || '').trim(),
      uri: String(form.value.uri || '').trim(),
      enabled: !!form.value.enabled,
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
  min-height: 320px;
}
.form-section-head {
  margin: 0 0 12px;
}
.form-section-head + .arco-form-item,
.arco-form-item + .form-section-head {
  margin-top: 8px;
}
.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc,
.form-hint {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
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

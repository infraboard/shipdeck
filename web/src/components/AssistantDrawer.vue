<template>
  <a-drawer
    :visible="visible"
    :width="440"
    unmount-on-close
    :footer="false"
    class="assistant-drawer"
    @cancel="close"
  >
    <template #title>
      <div class="drawer-title">
        <span>ShipDeck 助手</span>
        <a-tag v-if="engineTag" size="small" color="arcoblue">{{ engineTag }}</a-tag>
      </div>
    </template>

    <div class="assistant-body">
      <p v-if="surfaceLabel" class="context-hint">{{ surfaceLabel }}</p>

      <div class="audience-row">
        <span class="audience-label">作业角色</span>
        <div class="audience-chips">
          <a-tag
            v-for="opt in audienceChipOptions"
            :key="opt.value"
            checkable
            :checked="audienceOverride === opt.value"
            @change="(checked) => onAudienceChip(opt.value, checked)"
          >
            {{ opt.label || opt.value }}
          </a-tag>
        </div>
        <span class="audience-hint">只影响页内手册，不钉盘</span>
      </div>

      <a-spin :loading="loading" class="answer-spin">
        <div v-if="error" class="error-box">{{ error }}</div>
        <template v-else-if="answer">
          <MarkdownView class="answer-md" :content="answer" />

          <div v-if="citations.length" class="section">
            <h4 class="section-title">引用来源</h4>
            <ul class="cite-list">
              <li v-for="(c, idx) in citations" :key="`${c.kind}-${c.id}-${idx}`">
                <a
                  v-if="c.ui_path"
                  href="#"
                  @click.prevent="goPath(c.ui_path)"
                >{{ c.label || c.id || c.kind }}</a>
                <span v-else>{{ c.label || c.id || c.kind }}</span>
                <span class="cite-kind">{{ c.kind }}</span>
              </li>
            </ul>
          </div>

          <div v-if="actions.length" class="section">
            <h4 class="section-title">建议下一步</h4>
            <div class="action-row">
              <a-button
                v-for="a in actions"
                :key="a.id"
                size="small"
                :type="a.requires_confirm ? 'outline' : 'secondary'"
                :status="a.requires_confirm ? 'warning' : undefined"
                @click="onSuggestedAction(a)"
              >
                {{ a.label }}{{ a.requires_confirm ? '（需确认）' : '' }}
              </a-button>
            </div>
          </div>
        </template>
        <a-empty
          v-else-if="!loading && isGeneric && !answer"
          description="描述你的问题后点「开始提问」；失败/门禁场景也可从对应详情页进入"
        />
        <a-empty v-else-if="!loading" description="打开助手后将基于当前页上下文解释" />
      </a-spin>

      <div class="follow-up">
        <a-textarea
          v-model="followUp"
          :auto-size="{ minRows: 2, maxRows: 4 }"
          :placeholder="followUpPlaceholder"
          :disabled="loading || !contextRef"
        />
        <a-tooltip :content="askBlockReason || '基于当前上下文提问'" :disabled="!askBlockReason">
          <span class="ask-btn-wrap">
            <a-button
              type="primary"
              long
              class="ask-btn"
              :loading="loading"
              :disabled="!!askBlockReason"
              @click="runChat(true)"
            >
              {{ askButtonLabel }}
            </a-button>
          </span>
        </a-tooltip>
      </div>
    </div>
  </a-drawer>
</template>

<script setup>
import { computed, ref, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import API from '@/api'
import MarkdownView from '@/components/MarkdownView.vue'
import { useAssistant } from '@/composables/useAssistant'
import { ensureAiCatalog, AI_AUDIENCE_OPTIONS } from '@/utils/aiCatalog'

const router = useRouter()
const { visible, contextRef, close } = useAssistant()

const loading = ref(false)
const error = ref('')
const answer = ref('')
const engine = ref('')
const citations = ref([])
const actions = ref([])
const followUp = ref('')
const messages = ref([])
const audienceOverride = ref('')

const audienceChipOptions = computed(() =>
  (AI_AUDIENCE_OPTIONS || []).filter((o) => o?.value && o.value !== 'all' && !o.disabled),
)

const isGeneric = computed(() => contextRef.value?.surface === 'generic')

const engineTag = computed(() => {
  if (engine.value === 'llm') return '大模型'
  if (engine.value === 'rules') return '规则引擎'
  return ''
})

const surfaceLabel = computed(() => {
  const s = contextRef.value?.surface
  if (s === 'pipeline_task_failed') return '场景：流水线失败解释'
  if (s === 'release_session') return '场景：发布会话'
  if (s === 'artifact_quality') return '场景：制品门禁'
  if (s === 'verify_report') return '场景：验证报告'
  if (s === 'alert_change') return '场景：告警变更关联'
  if (s === 'generic') return '场景：全局助手'
  if (s) return `场景：${s}`
  return ''
})

const followUpPlaceholder = computed(() => {
  if (isGeneric.value) {
    return '例如：流水线失败怎么查？制品门禁挂了怎么办？'
  }
  return '补充问题（可选），例如：Agent 标签该怎么改？'
})

const askButtonLabel = computed(() => {
  if (answer.value) return '继续提问'
  if (isGeneric.value) return '开始提问'
  return '开始解释'
})

const askBlockReason = computed(() => {
  if (!contextRef.value) return '缺少助手上下文'
  if (loading.value) return '正在请求…'
  if (isGeneric.value && !answer.value && !String(followUp.value || '').trim()) {
    return '请先输入问题'
  }
  if (answer.value && !String(followUp.value || '').trim()) {
    return '请先输入补充问题'
  }
  return ''
})

const onAudienceChip = (value, checked) => {
  audienceOverride.value = checked ? value : ''
}

const resetResult = () => {
  error.value = ''
  answer.value = ''
  engine.value = ''
  citations.value = []
  actions.value = []
  messages.value = []
  followUp.value = ''
}

const goPath = (path) => {
  const p = String(path || '').trim()
  if (!p) return
  close()
  if (p.startsWith('http://') || p.startsWith('https://')) {
    window.open(p, '_blank', 'noopener')
    return
  }
  router.push(p)
}

/** P3：写操作深链先二次确认，再导航到业务页（页面仍会人在环确认；本助手不代执行）。 */
const onSuggestedAction = (action) => {
  const path = String(action?.ui_path || '').trim()
  if (!path) return
  if (!action?.requires_confirm) {
    goPath(path)
    return
  }
  const msg =
    String(action.confirm_message || '').trim() ||
    `将打开「${action.label || '操作'}」页面。助手不会在服务端代执行写操作。`
  Modal.confirm({
    title: '确认建议的写操作深链',
    content: msg,
    okText: '打开页面',
    cancelText: '取消',
    onOk: () => {
      goPath(path)
    },
  })
}

const runChat = async (fromFollowUp = false) => {
  const refPayload = contextRef.value
  if (!refPayload?.surface) {
    Message.warning('缺少助手上下文')
    return
  }
  const extra = String(followUp.value || '').trim()
  if (fromFollowUp && askBlockReason.value) {
    Message.info(askBlockReason.value)
    return
  }
  try {
    loading.value = true
    error.value = ''
    const defaultPrompt = isGeneric.value
      ? ''
      : '解释这次失败，并给出可执行的下一步'
    const baseHints = { ...(refPayload.hints || {}) }
    if (audienceOverride.value) {
      baseHints.audience = audienceOverride.value
    } else {
      delete baseHints.audience
    }
    const body = {
      context_ref: {
        ...refPayload,
        hints: baseHints,
        preset_prompt: extra || refPayload.preset_prompt || defaultPrompt,
      },
      messages: [],
    }
    if (extra) {
      messages.value = [
        ...messages.value,
        { role: 'user', content: extra },
      ]
      body.messages = messages.value
    }
    const resp = await API.ai.Chat(body)
    answer.value = resp?.answer_markdown || ''
    engine.value = resp?.engine || ''
    citations.value = resp?.citations || []
    actions.value = resp?.suggested_actions || []
    if (extra) {
      messages.value.push({ role: 'assistant', content: answer.value })
      followUp.value = ''
    }
    if (!answer.value) {
      error.value = '助手未返回内容'
    }
  } catch (e) {
    error.value = e?.message || '助手请求失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => [visible.value, contextRef.value],
  ([vis]) => {
    if (!vis) return
    resetResult()
    const hintAud = String(contextRef.value?.hints?.audience || '').trim()
    audienceOverride.value = hintAud
    // 全局入口：等用户输入；带 preset 的页面入口仍自动解释
    const refPayload = contextRef.value
    if (refPayload?.surface === 'generic' && !String(refPayload.preset_prompt || '').trim()) {
      return
    }
    runChat(false)
  },
)

onMounted(() => {
  ensureAiCatalog().catch(() => {})
})
</script>

<style scoped>
.drawer-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.assistant-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-height: 100%;
}

.context-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.audience-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.audience-label {
  font-size: 12px;
  color: var(--color-text-3);
  flex-shrink: 0;
}

.audience-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.audience-hint {
  font-size: 12px;
  color: var(--color-text-3);
}

.answer-spin {
  width: 100%;
  min-height: 160px;
}

.error-box {
  padding: 12px;
  background: rgb(var(--danger-1));
  color: rgb(var(--danger-6));
  font-size: 13px;
}

.answer-md {
  font-size: 13px;
}

.section {
  margin-top: 16px;
}

.section-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.cite-list {
  margin: 0;
  padding-left: 1.2em;
  font-size: 13px;
}

.cite-list li {
  margin: 4px 0;
}

.cite-kind {
  margin-left: 8px;
  font-size: 11px;
  color: var(--color-text-3);
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.follow-up {
  margin-top: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border-2);
}

.ask-btn-wrap {
  display: block;
  width: 100%;
}

.ask-btn {
  border-radius: 0;
}
</style>

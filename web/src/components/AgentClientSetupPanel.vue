<template>
  <div class="agent-client-setup" :class="{ 'is-compact': compact }">
    <p v-if="showIntro" class="acs-lead">{{ introText }}</p>

    <ol class="acs-flow" aria-label="本机接入与使用">
      <!-- Step 1 -->
      <li v-if="showInstall" class="acs-step">
        <div class="acs-step-rail" aria-hidden="true">
          <span class="acs-step-no">1</span>
          <span class="acs-step-line" />
        </div>
        <div class="acs-step-body">
          <div class="acs-step-head">
            <h4 class="acs-step-title">下载 {{ mcpBinary }}</h4>
            <a-tooltip :content="downloadBlockReason" :disabled="!downloadBlockReason">
              <span class="acs-dl-wrap">
                <a-button
                  type="primary"
                  :loading="downloadLoading"
                  :disabled="!!downloadBlockReason"
                  @click="downloadBinary"
                >
                  下载本机二进制（{{ platformLabel }}）
                </a-button>
              </span>
            </a-tooltip>
          </div>
          <p class="acs-note">
            下载后执行 <code>chmod +x</code>，放到固定目录（如
            <code>~/bin/{{ mcpBinary }}</code>）。下一步填该文件的<strong>绝对路径</strong>。
          </p>
          <a-alert
            v-if="downloadBlockReason"
            type="warning"
            show-icon
            class="acs-alert"
          >
            {{ downloadBlockReason }}
          </a-alert>
        </div>
      </li>

      <!-- Step 2 -->
      <li class="acs-step">
        <div class="acs-step-rail" aria-hidden="true">
          <span class="acs-step-no">{{ showInstall ? 2 : 1 }}</span>
          <span class="acs-step-line" />
        </div>
        <div class="acs-step-body">
          <div class="acs-step-head">
            <h4 class="acs-step-title">写入 {{ clientLabel }} 配置</h4>
            <div class="acs-step-actions">
              <a-button type="outline" @click="downloadSnippet">下载 {{ snippetFileName }}</a-button>
              <a-button type="primary" @click="copySnippet">复制 JSON</a-button>
            </div>
          </div>

          <dl class="acs-meta">
            <div class="acs-meta-row">
              <dt>配置位置</dt>
              <dd>{{ guide?.config_hint || '见客户端文档' }}</dd>
            </div>
          </dl>

          <div class="acs-field">
            <label class="acs-field-label" for="acs-cmd-path">command 绝对路径</label>
            <a-input
              id="acs-cmd-path"
              v-model="commandPath"
              allow-clear
              :placeholder="`例如 /Users/你/bin/${mcpBinary}`"
              @change="persistCommandPath"
            />
            <p class="acs-note">
              填第 1 步下载文件的完整路径（勿只写 <code>{{ mcpBinary }}</code>）。下方 JSON 会同步更新。
            </p>
          </div>

          <pre class="acs-snippet" tabindex="0">{{ snippet }}</pre>
          <p class="acs-note">{{ snippetPlaceHint }}</p>
          <p v-if="guide?.note" class="acs-note">{{ guide.note }}</p>
        </div>
      </li>

      <!-- Step 3 -->
      <li class="acs-step">
        <div class="acs-step-rail" aria-hidden="true">
          <span class="acs-step-no">{{ showInstall ? 3 : 2 }}</span>
          <span class="acs-step-line" />
        </div>
        <div class="acs-step-body">
          <div class="acs-step-head">
            <h4 class="acs-step-title">测通与客户端启用</h4>
            <a-button type="outline" @click="copyProbeCurl">复制 catalog curl</a-button>
          </div>
          <p class="acs-note">
            期望 HTTP 200，且 <code>bound_namespace</code> =
            <code>{{ namespace || '空间 code' }}</code>。粘贴签发时的明文 Key。
            本页测通只证明 Key；{{ clientLabel }} 成功标志是 Configure 里 Local=<strong>Connected</strong> 且能看到 Tools。
          </p>

          <div class="acs-probe">
            <a-input-password
              v-model="probeKey"
              allow-clear
              placeholder="粘贴签发时的明文 Key（勿填列表里的脱敏令牌）"
              @press-enter="runProbe"
            />
            <a-button type="outline" :loading="probeLoading" @click="runProbe">
              测连通
            </a-button>
          </div>

          <div
            v-if="probeOk"
            class="acs-success"
            role="status"
          >
            <div class="acs-success-title">Key 有效 · {{ probeSummary }}</div>
            <p class="acs-success-lead">平台侧已通。请按下面完成 {{ clientLabel }} 本机接入：</p>
            <ol class="acs-success-steps">
              <li v-for="(s, idx) in successNextSteps" :key="idx">{{ s }}</li>
            </ol>
          </div>
          <p
            v-else-if="probeText"
            class="acs-probe-result"
            :class="{ 'is-bad': probeOk === false }"
            role="status"
          >
            {{ probeText }}
          </p>

          <div v-if="!probeOk" class="acs-faq">
            <h5 class="acs-faq-title">常见问题</h5>
            <ul class="acs-faq-list">
              <li v-for="(item, idx) in troubleItems" :key="idx">
                <strong>{{ item.title }}</strong>
                <p>{{ item.detail }}</p>
              </li>
            </ul>
          </div>
        </div>
      </li>

      <!-- Step 4：用户故事 / 日常使用 -->
      <li class="acs-step is-last">
        <div class="acs-step-rail" aria-hidden="true">
          <span class="acs-step-no">{{ showInstall ? 4 : 3 }}</span>
        </div>
        <div class="acs-step-body">
          <div class="acs-step-head">
            <h4 class="acs-step-title">日常怎么用（自然语言）</h4>
          </div>
          <p v-if="usageStory" class="acs-story">{{ usageStory }}</p>
          <p class="acs-note">
            Connected 之后：在 {{ clientLabel }} 开 <strong>Agent</strong> 对话，直接用中文提问即可，不必记 Tool 名。
          </p>

          <div v-if="usagePrompts.length" class="acs-prompts">
            <div class="acs-prompts-label">可复制到对话里试</div>
            <ul class="acs-prompt-list">
              <li v-for="(p, idx) in usagePrompts" :key="idx" class="acs-prompt-item">
                <code class="acs-prompt-text">{{ p }}</code>
                <a-button size="mini" type="text" @click="copyPrompt(p)">复制</a-button>
              </li>
            </ul>
          </div>

          <ul v-if="usageBoundaries.length" class="acs-bound-list">
            <li v-for="(b, idx) in usageBoundaries" :key="idx">{{ b }}</li>
          </ul>

          <div v-if="probeOk" class="acs-faq acs-faq-inline">
            <h5 class="acs-faq-title">常见问题</h5>
            <ul class="acs-faq-list">
              <li v-for="(item, idx) in troubleItems" :key="idx">
                <strong>{{ item.title }}</strong>
                <p>{{ item.detail }}</p>
              </li>
            </ul>
          </div>
        </div>
      </li>
    </ol>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import {
  MCP_TROUBLESHOOT_ITEMS,
  buildCatalogProbeCurl,
  buildMcpSnippet,
  detectLocalGoPlatform,
  probeAssistantCatalog,
  resolveShipdeckBaseUrl,
} from '@/utils/agentClientGuides'
import {
  AI_MCP_INSTALL,
  agentClientGuideOf,
  agentClientLabel,
  ensureAiCatalog,
} from '@/utils/aiCatalog'
import { downloadBlob } from '@/utils/tableFileIO'

const CMD_LS_KEY = 'shipdeck.mcp.command_path'

const props = defineProps({
  namespace: { type: String, default: '' },
  baseUrl: { type: String, default: '' },
  apiKey: { type: String, default: '' },
  compact: { type: Boolean, default: false },
  showIntro: { type: Boolean, default: true },
  showInstall: { type: Boolean, default: true },
  defaultClient: { type: String, default: 'cursor' },
})

const downloadLoading = ref(false)
const probeLoading = ref(false)
const probeKey = ref('')
const probeResult = ref(null)
const localPlatform = detectLocalGoPlatform()
const commandPath = ref(
  (typeof localStorage !== 'undefined' && localStorage.getItem(CMD_LS_KEY)) || 'shipdeck-mcp',
)

onMounted(async () => {
  await ensureAiCatalog(true).catch(() => {})
  if (props.apiKey && !probeKey.value) {
    probeKey.value = props.apiKey
  }
})

watch(
  () => props.apiKey,
  (v) => {
    if (v) probeKey.value = v
  },
)

const clientId = computed(() => String(props.defaultClient || '').trim() || 'cursor')
const guide = computed(() => agentClientGuideOf(clientId.value))
const clientLabel = computed(
  () => guide.value?.label || agentClientLabel(clientId.value) || clientId.value,
)

const mcpBinary = computed(() => AI_MCP_INSTALL.binary_name || 'shipdeck-mcp')
const mcpDownloadAvailable = computed(() => !!AI_MCP_INSTALL.available)
const platformLabel = computed(() => `${localPlatform.os}/${localPlatform.arch}`)
const downloadBlockReason = computed(() => {
  if (mcpDownloadAvailable.value) return ''
  return '平台尚未提供可下载二进制，请联系空间管理员在服务端放置预编译包后再试'
})
const troubleItems = MCP_TROUBLESHOOT_ITEMS

const resolvedBase = computed(() => props.baseUrl || resolveShipdeckBaseUrl())

const introText = computed(
  () =>
    `完整故事：签发 Key → 下载 MCP → 写入配置 → 测通并启用 → 用自然语言问空间数据。模型在 ${clientLabel.value}；Key 只写本机。`,
)

const usageStory = computed(() => String(guide.value?.story || '').trim())
const usagePrompts = computed(() =>
  Array.isArray(guide.value?.usage_prompts) ? guide.value.usage_prompts.filter(Boolean) : [],
)
const usageBoundaries = computed(() =>
  Array.isArray(guide.value?.boundaries) ? guide.value.boundaries.filter(Boolean) : [],
)

const snippet = computed(() =>
  buildMcpSnippet({
    baseUrl: resolvedBase.value,
    namespace: props.namespace,
    apiKey: props.apiKey || '<API_KEY>',
    command: commandPath.value || 'shipdeck-mcp',
    client: clientId.value || 'cursor',
  }),
)

const snippetFileName = computed(() => {
  switch (clientId.value) {
    case 'claude':
      return 'claude_desktop_config.shipdeck.json'
    case 'codex':
      return 'codex-mcp.shipdeck.json'
    default:
      return 'mcp.json'
  }
})

const snippetPlaceHint = computed(() => {
  switch (clientId.value) {
    case 'cursor':
      return `放到项目 .cursor/${snippetFileName.value}（已 gitignore）。BASE_URL=${resolvedBase.value}。写入后 Reload Window；成功标志是 Configure 里 Local=Connected 且能看到 Tools。`
    case 'claude':
      return '合并进 Claude Desktop 配置的 mcpServers。'
    case 'copilot':
      return '写入 Copilot / VS Code MCP 配置（字段名以客户端为准）。'
    case 'codex':
      return '按 Codex 文档登记 MCP server。'
    default:
      return '按所用客户端文档粘贴；含 Key 时勿提交仓库。'
  }
})

const probeOk = computed(() => {
  if (!probeResult.value) return null
  return !!probeResult.value.ok && !probeResult.value.namespace_mismatch
})

const probeSummary = computed(() => {
  const r = probeResult.value
  if (!r?.ok) return ''
  const ns = r.bound_namespace || '—'
  const who = r.credential?.subject_name || r.credential?.name || ''
  return who ? `${who} · 空间 ${ns}` : `空间 ${ns}`
})

const probeText = computed(() => {
  const r = probeResult.value
  if (!r) return ''
  if (!r.ok) return `失败：${r.error || r.status}`
  if (r.namespace_mismatch && r.warning) return `空间不一致：${r.warning}`
  return `成功 · ${probeSummary.value}`
})

const successNextSteps = computed(() => {
  const file = snippetFileName.value
  switch (clientId.value) {
    case 'claude':
      return [
        '确认第 2 步 command 为下载文件的绝对路径，并复制/合并配置到 Claude Desktop',
        '完全退出并重启 Claude Desktop',
        '对话里确认 Tools 出现 shipdeck，再试 get_context_pack',
      ]
    case 'copilot':
      return [
        '确认 command 绝对路径后，将 JSON 写入 Copilot / VS Code MCP 配置',
        '重启 Chat / Agent 会话',
        '用只读问题验证能否拉到空间语境',
      ]
    case 'codex':
      return [
        '确认 command 绝对路径与 NAMESPACE 后写入 Codex MCP',
        '新开一轮任务',
        '先调用 search_openapi 或 get_context_pack 做连通检查',
      ]
    default:
      return [
        `确认 command 为绝对路径，把 ${file} 放到项目 .cursor/（已 gitignore）`,
        '本页测通 Key 通过后：Cmd+Shift+P → Reload Window',
        'Settings → Tools & MCP：启用 shipdeck；点开应见 Local=Connected 与 Tools',
        '若 Error：Show Output → 重新下载二进制 → Configure 点 Reload',
        '然后看下方第 4 步：用自然语言在 Agent 对话里提问',
      ]
  }
})

const copyPrompt = async (text) => {
  try {
    await navigator.clipboard.writeText(String(text || ''))
    Message.success('已复制，粘贴到 Agent 对话即可')
  } catch {
    Message.error('复制失败')
  }
}

const persistCommandPath = () => {
  try {
    localStorage.setItem(CMD_LS_KEY, String(commandPath.value || '').trim())
  } catch {
    /* ignore */
  }
}

const copySnippet = async () => {
  try {
    await navigator.clipboard.writeText(snippet.value)
    Message.success(props.apiKey ? '已复制（含 Key），只写入本机' : '已复制，请替换 <API_KEY>')
  } catch {
    Message.error('复制失败')
  }
}

const downloadSnippet = () => {
  downloadBlob(
    new Blob([snippet.value], { type: 'application/json;charset=utf-8' }),
    snippetFileName.value,
  )
  Message.success(`已下载 ${snippetFileName.value}`)
}

const copyProbeCurl = async () => {
  const curl = buildCatalogProbeCurl({
    baseUrl: resolvedBase.value,
    apiKey: probeKey.value || props.apiKey || '<API_KEY>',
  })
  try {
    await navigator.clipboard.writeText(curl)
    Message.success('已复制 curl（本机终端执行）')
  } catch {
    Message.error('复制失败')
  }
}

const runProbe = async () => {
  const key = String(probeKey.value || props.apiKey || '').trim()
  if (!key || key === '<API_KEY>') {
    Message.warning('请先签发 Key，或在上方粘贴本机 Key 再测')
    return
  }
  probeLoading.value = true
  probeResult.value = null
  try {
    const r = await probeAssistantCatalog(key, resolvedBase.value, {
      expectedNamespace: props.namespace,
    })
    probeResult.value = r
    if (r.ok && !r.namespace_mismatch) {
      Message.success(`Key 有效（${probeSummary.value || 'catalog 已通'}），请按下方完成客户端接入`)
    } else if (r.ok) Message.warning(r.warning || '空间不一致')
    else Message.error(r.error || '连通失败')
  } finally {
    probeLoading.value = false
  }
}

const downloadBinary = async () => {
  if (downloadBlockReason.value) {
    Message.warning(downloadBlockReason.value)
    return
  }
  downloadLoading.value = true
  try {
    const blob = await API.ai.DownloadMcpBinary({
      os: localPlatform.os,
      arch: localPlatform.arch,
    })
    if (!(blob instanceof Blob)) {
      Message.error('下载失败：响应不是文件')
      return
    }
    if (blob.type && /json/i.test(blob.type) && blob.size < 4096) {
      const text = await blob.text()
      let msg = '下载失败'
      try {
        const j = JSON.parse(text)
        msg = j?.message || j?.error || msg
      } catch {
        msg = text || msg
      }
      Message.error(msg)
      return
    }
    const name =
      localPlatform.os === 'windows'
        ? `${mcpBinary.value}-${localPlatform.os}-${localPlatform.arch}.exe`
        : `${mcpBinary.value}-${localPlatform.os}-${localPlatform.arch}`
    downloadBlob(blob, name)
    Message.success(`已下载 ${name}：请 chmod +x，并把绝对路径填入第 2 步`)
  } catch (e) {
    const data = e?.response?.data
    if (data instanceof Blob) {
      try {
        const j = JSON.parse(await data.text())
        Message.error(j?.message || j?.error || '下载失败')
        return
      } catch {
        /* fallthrough */
      }
    }
    Message.error(e?.message || '下载失败')
  } finally {
    downloadLoading.value = false
  }
}
</script>

<style scoped>
.agent-client-setup {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.acs-lead {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  text-wrap: pretty;
  color: var(--color-text-3);
}

.acs-flow {
  margin: 0;
  padding: 0;
  list-style: none;
}

.acs-step {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr);
  gap: 0 14px;
  min-width: 0;
}

.acs-step-rail {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.acs-step-no {
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: rgb(var(--primary-6));
  background: rgb(var(--primary-1));
  border: 1px solid rgb(var(--primary-3));
}

.acs-step-line {
  flex: 1 1 auto;
  width: 1px;
  min-height: 16px;
  margin: 6px 0;
  background: var(--color-border-2);
}

.acs-step-body {
  min-width: 0;
  padding-bottom: 20px;
}

.acs-step.is-last .acs-step-body {
  padding-bottom: 0;
}

.acs-step-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}

.acs-step-title {
  margin: 0;
  padding-top: 4px;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  text-wrap: balance;
  color: var(--color-text-1);
}

.acs-step-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.acs-dl-wrap {
  display: inline-block;
}

.acs-alert {
  margin-top: 10px;
}

.acs-meta {
  margin: 0 0 12px;
}

.acs-meta-row {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr);
  gap: 8px;
  font-size: 12px;
  line-height: 1.5;
}

.acs-meta-row dt {
  margin: 0;
  font-weight: 600;
  color: var(--color-text-1);
}

.acs-meta-row dd {
  margin: 0;
  min-width: 0;
  color: var(--color-text-2);
}

.acs-field {
  margin-bottom: 12px;
}

.acs-field-label {
  display: block;
  margin-bottom: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-1);
}

.acs-note {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.55;
  text-wrap: pretty;
  color: var(--color-text-3);
}

.acs-note code {
  font-size: 11px;
  padding: 0 4px;
  background: var(--color-fill-2);
}

.acs-snippet {
  margin: 0;
  padding: 12px 14px;
  max-height: 240px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-all;
  color: var(--color-text-1);
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  font-family: var(--font-code, ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace);
}

.acs-probe {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-top: 12px;
}

.acs-probe .arco-input-wrapper,
.acs-probe :deep(.arco-input-wrapper) {
  flex: 1;
  min-width: 0;
}

.acs-probe-result {
  margin: 8px 0 0;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-2);
}

.acs-probe-result.is-bad {
  color: rgb(var(--danger-6));
}

.acs-success {
  margin-top: 12px;
  padding: 12px 14px;
  border: 1px solid rgb(var(--success-3));
  background: var(--color-success-light-1, rgb(var(--success-1)));
}

.acs-success-title {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: rgb(var(--success-6));
}

.acs-success-lead {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.acs-success-steps {
  margin: 8px 0 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.acs-success-steps li + li {
  margin-top: 4px;
}

.acs-story {
  margin: 0 0 8px;
  font-size: 12px;
  line-height: 1.6;
  text-wrap: pretty;
  color: var(--color-text-2);
}

.acs-prompts {
  margin-top: 12px;
  padding: 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.acs-prompts-label {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-1);
}

.acs-prompt-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.acs-prompt-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  min-width: 0;
}

.acs-prompt-item + .acs-prompt-item {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--color-border-2);
}

.acs-prompt-text {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--color-text-2);
  background: transparent;
}

.acs-bound-list {
  margin: 12px 0 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.acs-bound-list li + li {
  margin-top: 4px;
}

.acs-faq-inline {
  margin-top: 16px;
}

.acs-faq {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid var(--color-border-2);
}

.acs-faq-title {
  margin: 0 0 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-1);
}

.acs-faq-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.acs-faq-list li + li {
  margin-top: 10px;
}

.acs-faq-list strong {
  display: block;
  font-size: 12px;
  font-weight: 600;
  color: var(--color-text-2);
}

.acs-faq-list p {
  margin: 2px 0 0;
  font-size: 12px;
  line-height: 1.5;
  text-wrap: pretty;
  color: var(--color-text-3);
}

.is-compact .acs-lead {
  display: none;
}

.is-compact .acs-snippet {
  max-height: 160px;
}

.is-compact .acs-faq {
  margin-top: 12px;
  padding-top: 12px;
}

.is-compact .acs-step-body {
  padding-bottom: 14px;
}

.is-compact .acs-step.is-last .acs-step-body {
  padding-bottom: 0;
}
</style>

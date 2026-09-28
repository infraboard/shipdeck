/**
 * Agent 客户端（Cursor / Copilot / Codex / Claude Desktop）接入指引。
 * 配置 JSON 与 MCP.md 对齐；各客户端粘贴位置以官方文档为准，此处给小白最短路径。
 */

const AI_ROLE_NAMES = new Set([
  'ai_reader',
  'ai_knowledge_writer',
  'ai_dev_definer',
  'ai_dev_runner',
  'ai_tester',
  'ai_ops',
  'ai_debug',
])

/** 是否为项目智能体服务账号（角色或命名启发式） */
export function isAiAgentAccount(record) {
  if (!record) return false
  const roles = record.roles || []
  if (roles.some((r) => AI_ROLE_NAMES.has(r?.name || r))) return true
  const blob = `${record.user_name || ''} ${record.display_name || ''} ${record.description || ''} ${record.name || ''}`.toLowerCase()
  return (
    blob.includes('ai-reader') ||
    blob.includes('ai_reader') ||
    blob.includes('cursor-ai') ||
    blob.includes('ide agent') ||
    blob.includes('项目智能体') ||
    blob.includes('ai-knowledge') ||
    blob.includes('ai-dev')
  )
}

export function resolveShipdeckBaseUrl(fallback = 'https://your-shipdeck.example.com') {
  if (typeof window !== 'undefined' && window.location?.origin) {
    try {
      const u = new URL(window.location.origin)
      // Vite 开发态：MCP 是独立进程，不经前端 proxy，须直连后端（默认 8080）
      if (u.port === '5173' || u.port === '5174') {
        u.port = '8080'
        return u.origin
      }
    } catch {
      /* ignore */
    }
    return window.location.origin
  }
  return fallback
}

/**
 * 粗判本机 OS/Arch（供 MCP 二进制下载 query；Apple Silicon 可能仍报 amd64，可再选）。
 */
export function detectLocalGoPlatform() {
  const ua = typeof navigator !== 'undefined' ? navigator.userAgent || '' : ''
  const plat = typeof navigator !== 'undefined' ? navigator.platform || '' : ''
  let os = 'darwin'
  if (/Win/i.test(plat) || /Windows/i.test(ua)) os = 'windows'
  else if (/Linux/i.test(plat) || /Linux/i.test(ua)) os = 'linux'
  else if (/Mac/i.test(plat) || /Mac/i.test(ua)) os = 'darwin'
  let arch = 'amd64'
  const archHint =
    (typeof navigator !== 'undefined' && navigator.userAgentData?.architecture) || ''
  if (/arm|aarch64/i.test(String(archHint)) || /arm64|aarch64/i.test(ua)) {
    arch = 'arm64'
  }
  return { os, arch }
}

/**
 * 用 API Key 探测 GET /assistant/catalog（不走用户会话 axios，避免串 token）。
 * 控制台内默认走当前页同源（Vite 会 proxy /api），避免直连 :8080 触发 CORS「Failed to fetch」。
 * MCP 配置里的 BASE_URL 仍须用 resolveShipdeckBaseUrl()（进程直连后端）。
 * @param {string} apiKey
 * @param {string} [baseUrl] 仅 opts.direct=true 时使用
 * @param {{ expectedNamespace?: string, direct?: boolean }} [opts]
 * @returns {Promise<{bound_namespace?:string,credential?:object,ok:boolean,status:number,error?:string,warning?:string,namespace_mismatch?:boolean,raw?:object}>}
 */
export async function probeAssistantCatalog(apiKey, baseUrl, opts = {}) {
  const key = String(apiKey || '').trim()
  if (!key) {
    return { ok: false, status: 0, error: '缺少 API Key' }
  }
  const expected = String(opts?.expectedNamespace || '').trim()
  let base
  if (!opts?.direct && typeof window !== 'undefined' && window.location?.origin) {
    base = window.location.origin.replace(/\/$/, '')
  } else {
    base = (baseUrl || resolveShipdeckBaseUrl()).replace(/\/$/, '')
  }
  const url = `${base}/api/devops-server/v1/assistant/catalog`
  try {
    const res = await fetch(url, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${key}`,
        Accept: 'application/json',
      },
    })
    let raw = null
    try {
      raw = await res.json()
    } catch {
      raw = null
    }
    // 兼容 { data: {...} } 或直接 catalog 体
    const body = raw?.data && typeof raw.data === 'object' ? raw.data : raw
    if (!res.ok) {
      return {
        ok: false,
        status: res.status,
        error: formatCatalogAuthError(body?.message || body?.error || '', res.status),
        raw: body,
      }
    }
    const bound = body?.bound_namespace || ''
    let namespace_mismatch = false
    let warning
    if (expected && bound && expected !== bound) {
      namespace_mismatch = true
      warning = `Key 绑定空间为「${bound}」，与期望「${expected}」不一致；MCP 的 SHIPDECK_NAMESPACE 须与绑定空间一致`
    }
    return {
      ok: true,
      status: res.status,
      bound_namespace: bound,
      credential: body?.credential || null,
      namespace_mismatch,
      warning,
      raw: body,
    }
  } catch (e) {
    const msg = e?.message || '网络错误'
    if (/failed to fetch/i.test(msg)) {
      return {
        ok: false,
        status: 0,
        error:
          '网络失败（Failed to fetch）。请确认后端已启动；若仍失败可点「复制 catalog curl」在终端测',
      }
    }
    return { ok: false, status: 0, error: formatCatalogAuthError(msg, 0) }
  }
}

/** 把鉴权失败文案转成用户可行动的说明（避免裸 record not found） */
export function formatCatalogAuthError(message, status = 0) {
  const msg = String(message || '').trim()
  const lower = msg.toLowerCase()
  if (
    /record not found/i.test(msg) ||
    status === 401 ||
    status === 403 ||
    /unauthorized|令牌无效|已吊销|已轮换|请先登录/i.test(msg)
  ) {
    if (/已过期|expired/i.test(msg)) {
      return 'API Key 已过期。请回到上方重新签发，并把新 Key 写入 mcp.json 后再测。'
    }
    if (/已吊销|revok/i.test(msg)) {
      return 'API Key 已吊销。请重新签发一把，更新本机配置后再测。'
    }
    if (/主体已禁用|不允许接口/i.test(msg)) {
      return '服务账号已禁用或不允许接口调用。请到智能体账号页检查状态。'
    }
    return 'API Key 无效、已吊销或已轮换（明文只在签发时展示一次）。请重新签发并粘贴新 Key 后再测。'
  }
  if (/permission|无权限|scopes/i.test(lower) || status === 403) {
    return msg || '当前 Key 权限不足（需含 ai.assistant:read 等 scopes）'
  }
  if (msg) return msg
  if (status) return `HTTP ${status}`
  return '探测失败'
}

/** 生成本机 curl 自检命令（Key 占位，勿在网页粘贴明文） */
export function buildCatalogProbeCurl({ baseUrl, apiKey = '<API_KEY>' } = {}) {
  const base = (baseUrl || resolveShipdeckBaseUrl()).replace(/\/$/, '')
  const key = apiKey || '<API_KEY>'
  return `curl -sS -H "Authorization: Bearer ${key}" \\\n  "${base}/api/devops-server/v1/assistant/catalog"`
}

/** 生成可复制的 MCP 配置 JSON（全客户端同一套 env；含 SHIPDECK_CLIENT） */
export function buildMcpSnippet({
  baseUrl,
  namespace,
  apiKey = '<API_KEY>',
  command = 'shipdeck-mcp',
  client = 'cursor',
} = {}) {
  const base = baseUrl || resolveShipdeckBaseUrl()
  const ns = namespace || '<空间 code>'
  const key = apiKey || '<API_KEY>'
  const cmd = String(command || 'shipdeck-mcp').trim() || 'shipdeck-mcp'
  const clientId = String(client || 'cursor').trim() || 'other'
  const env = {
    SHIPDECK_BASE_URL: base,
    SHIPDECK_API_KEY: key,
    SHIPDECK_NAMESPACE: ns,
    SHIPDECK_CLIENT: clientId,
  }
  return JSON.stringify(
    {
      mcpServers: {
        shipdeck: {
          command: cmd,
          env,
        },
      },
    },
    null,
    2,
  )
}

/**
 * Catalog 未下发时的最小兜底（避免工作台空文档）；正式文案以 catalog.agent_client_guides 为准。
 * @returns {{value:string,label:string,config_hint:string,steps:string[],note:string}|null}
 */
const SPACE_AI_USAGE_PROMPTS = [
  '这个空间有哪些共享资源',
  '我是研发，列出我的规范',
  '我是研发，安装研发套装',
  '我是测试，安装测试套装',
  '切换到运维作业',
]

function withSpaceAIUsagePrompts(...rest) {
  return [...SPACE_AI_USAGE_PROMPTS, ...rest]
}

export function fallbackAgentClientGuide(clientId) {
  const id = String(clientId || '').trim() || 'cursor'
  const table = {
    cursor: {
      value: 'cursor',
      label: 'Cursor',
      config_hint:
        'Cursor Settings → Tools & MCP；点开 shipdeck 看 Connected / Tools；项目配置在 `.cursor/mcp.json`',
      steps: [
        '本页：下载二进制 → chmod +x → command 填绝对路径 → 写入/下载 mcp.json（含签发 Key）',
        '本页「测连通」先确认 Key 有效（与 Cursor 是否 Connected 无关）',
        'Cmd+Shift+P → Reload Window',
        'Settings → Tools & MCP：启用 shipdeck；Configure 里 Local=Connected 且能看到 Tools',
        '若 Error：Show Output → 重新下载二进制覆盖 → Configure 点 Reload',
        '新开 Agent 对话，用自然语言提问（不必记 Tool 名）',
      ],
      note: '成功标志：Configure 里 Local=Connected 且 Tools 有内容。本地 BASE_URL 用后端 :8080。',
      story:
        '研发在工作台签发只读 Key → 下载 shipdeck-mcp 并写入项目 .cursor/mcp.json → 本页测通 Key → Cursor Reload 并启用 MCP → Configure 显示 Connected → 之后在 Agent 对话里用中文问空间里的模板、事件、任务失败原因；模型在 Cursor，ShipDeck 只提供工具与数据。',
      usage_prompts: withSpaceAIUsagePrompts(
        '用 shipdeck 的 get_my_capabilities 看我这把 Key 有哪些中文能力',
        '用 shipdeck 查一下当前空间有哪些 Job（流水线插件）',
        '用 shipdeck 查一下当前空间有哪些流水线模板，并说明每个模板用了哪些 Job',
        '用 shipdeck 的 search_openapi 搜索关键词 job，看 granted 是否为 true',
        '用 shipdeck 查最近 5 条审计事件，有没有 api_key 相关记录',
        '任务 Id <填真实 Id> 失败了，用 get_context_pack（surface=pipeline_task_failed）总结原因',
      ),
      boundaries: [
        '直接自然语言即可，开 Agent 模式；不必手写 Tool 名',
        '默认只读：能查 Job/模板/任务/事件/开放 API，不能随便改删',
        '问「我有哪些能力」先调 get_my_capabilities；查具体接口用 search_openapi 看 granted',
        '插件市场 MCPs 空态 ≠ 本机 .cursor/mcp.json；看 Settings → Tools & MCP',
        '本页测通成功 ≠ Cursor 已 Connected；两边都要绿才算完整接入',
      ],
    },
    copilot: {
      value: 'copilot',
      label: 'GitHub Copilot',
      config_hint: 'VS Code / JetBrains Copilot Chat 的 MCP 配置',
      steps: [
        '下载本机 shipdeck-mcp 二进制并 chmod +x',
        'command 填绝对路径，将 JSON 写入 Copilot MCP 配置',
        '填入 API Key 后重启 Chat',
        '用自然语言只读问题验证',
      ],
      note: '模型在客户端；平台不代付模型费。',
      story: '签发 Key → 配置 MCP → 重启 Chat → 用自然语言问空间流水线/任务/事件。',
      usage_prompts: withSpaceAIUsagePrompts(
        '用 get_my_capabilities 看我有哪些能力',
        '查一下当前空间有哪些 Job（流水线插件）',
        '查一下当前空间有哪些流水线模板',
        '最近有哪些审计事件',
      ),
      boundaries: [
        '默认只读；模型在 Copilot，不占页内助手额度',
        '问能力用 get_my_capabilities；查接口用 search_openapi',
      ],
    },
    codex: {
      value: 'codex',
      label: 'Codex',
      config_hint: 'Codex CLI / Desktop MCP 配置',
      steps: [
        '下载本机 shipdeck-mcp 二进制',
        'command/env 与下方 JSON 一致（绝对路径）',
        '确认 NAMESPACE 与 Key 绑定空间一致',
        '新开任务用自然语言或 get_my_capabilities',
      ],
      note: 'NAMESPACE 不一致时 MCP 会拒绝启动。',
      story: '签发 Key → 配置 Codex MCP → 新开任务用自然语言查询空间资源。',
      usage_prompts: withSpaceAIUsagePrompts(
        'get_my_capabilities 看本 Key 能力',
        '列出当前空间 Job（流水线插件）',
        '列出当前空间流水线模板',
        'search_openapi 查 job 相关开放接口',
      ),
      boundaries: ['NAMESPACE 不一致会拒绝启动；默认只读'],
    },
    claude: {
      value: 'claude',
      label: 'Claude Desktop',
      config_hint: 'macOS：~/Library/Application Support/Claude/claude_desktop_config.json',
      steps: [
        '下载本机 shipdeck-mcp 二进制',
        '合并下方 mcpServers 到桌面配置（command 用绝对路径）',
        '完全退出并重启 Claude Desktop',
        '对话中用自然语言提问',
      ],
      note: '勿把含 Key 的配置同步到公开云盘。',
      story: '签发 Key → 写入 Claude Desktop MCP 配置 → 重启 → 用自然语言问空间交付数据。',
      usage_prompts: withSpaceAIUsagePrompts(
        '我这把 Key 有哪些能力（get_my_capabilities）',
        '当前空间有哪些 Job（流水线插件）',
        '当前空间有哪些流水线模板',
        '最近审计事件里有没有创建 Key',
      ),
      boundaries: ['勿把含 Key 的配置同步到公开云盘；默认只读'],
    },
    other: {
      value: 'other',
      label: '其他 / 多端',
      config_hint: '任意 MCP 客户端或直调 OpenAPI',
      steps: [
        '下载本机 shipdeck-mcp，或仅用 Bearer 调 HTTP',
        'MCP 用下方 JSON；HTTP 用 Authorization: Bearer <API_KEY>',
        '先测通 catalog / get_my_capabilities 确认空间与 scopes',
        '再调用业务 OpenAPI / Tool',
      ],
      note: '多端共用注意 Key 轮换与最小 scopes。',
      story: '同一 Key 可给 MCP 或脚本共用；先 catalog 测通，再按最小 scopes 调用。',
      usage_prompts: withSpaceAIUsagePrompts(
        'get_my_capabilities 或 GET /assistant/catalog 确认 bound_namespace 与 scopes',
      ),
      boundaries: ['多端共用注意轮换；勿提交 Key'],
    },
  }
  return table[id] || table.cursor
}

/** 常见排错条目（标准化接入失败排查） */
export const MCP_TROUBLESHOOT_ITEMS = [
  {
    title: '能直接用自然语言问吗？',
    detail:
      '可以。Cursor 开 Agent 对话，像问同事一样问（如「当前空间有哪些 Job」「我有哪些能力」）；不必记 Tool 名。能力自查用 get_my_capabilities；Job 列表需 Key 勾选「查看 Job」。',
  },
  {
    title: '怎样才算接入成功？',
    detail:
      'Configure shipdeck：Source 开关 On，Local 显示 Connected，下方 Tools 能看到 get_my_capabilities / get_context_pack / search_openapi 等。然后新开 Agent 对话试调即可。',
  },
  {
    title: 'Needs Attention / Error · Connection closed',
    detail:
      '点 Show Output。若日志有 panic（如 jsonschema / tag），说明本机二进制过旧：工作台重新「下载本机二进制」覆盖 command 路径文件后，在 Configure shipdeck 点 Reload（不必退出 Cursor）。',
  },
  {
    title: '列表有 shipdeck 但是 Disabled',
    detail:
      '配置已加载，尚未启用。Settings → Tools & MCP 打开开关；或点进卡片把 Source 拨到 On。',
  },
  {
    title: '插件市场 MCPs 是空的',
    detail:
      '那是公开插件市场，不是项目 MCP。请看 Settings → Tools & MCP；确认项目有 .cursor/mcp.json 后 Reload Window。',
  },
  {
    title: '本页测连通成功，但 Cursor 仍 Error',
    detail:
      '本页只验 Key；Cursor 还要能拉起二进制。检查 command 绝对路径、chmod +x，再在 Configure shipdeck 点 Reload。',
  },
  {
    title: '本页测连通 Failed to fetch',
    detail:
      '多为开发态跨域：刷新后再测；仍失败用「复制 catalog curl」在终端验证 Key。',
  },
  {
    title: 'Failed to start / command 找不到',
    detail:
      '第 1 步下载后 chmod +x，command 必须是绝对路径（勿只写 shipdeck-mcp），再 Reload。',
  },
  {
    title: '无法下载二进制',
    detail: '平台未放置预编译包。请联系空间管理员；终端用户无需自行编译。',
  },
  {
    title: 'catalog / 鉴权失败（无效、吊销、轮换）',
    detail:
      '明文 Key 只在签发时展示一次。请重新签发，更新 mcp.json 中 SHIPDECK_API_KEY 后 Reload。',
  },
  {
    title: 'NAMESPACE 不匹配',
    detail:
      'SHIPDECK_NAMESPACE 必须等于 Key 的 bound_namespace（本页测连通可核对）。日志若已打印 bound namespace ok 则空间正确。',
  },
  {
    title: 'Connected 了但对话里没有 Tool',
    detail:
      '确认 Configure 里 Tools 开关已开；新开一轮 Agent 对话，显式要求调用 get_context_pack。',
  },
  {
    title: 'BASE_URL 填了前端 :5173',
    detail:
      'MCP 是独立进程。本地请用后端地址，如 http://127.0.0.1:8080。',
  },
]

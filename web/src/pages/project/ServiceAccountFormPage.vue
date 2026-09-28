<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ pageTitle }}</h1>
            <a-tag color="arcoblue" size="medium">Service Account</a-tag>
            <a-tag v-if="isEdit" color="orangered" size="medium">调整</a-tag>
            <a-tag v-if="isAgentPurpose" color="purple" size="medium">项目智能体</a-tag>
            <a-tag v-if="nsCode" color="purple" size="medium">{{ nsCode }}</a-tag>
          </div>
          <p class="detail-hero-desc">{{ pageDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-tooltip v-if="submitBlockReason" :content="submitBlockReason">
            <span class="disabled-btn-wrap">
              <a-button type="primary" :disabled="true">{{ submitLabel }}</a-button>
            </span>
          </a-tooltip>
          <a-button
            v-else
            type="primary"
            :loading="submitting"
            @click="handleSubmit"
          >
            {{ submitLabel }}
          </a-button>
        </div>
      </section>

      <div class="detail-body sa-form-layout">
        <div class="form-card page-panel">
          <a-alert
            v-if="isAgentPurpose"
            type="info"
            show-icon
            class="sa-alert"
          >
            {{ agentAlertText }}
          </a-alert>
          <a-alert v-else type="info" show-icon class="sa-alert">
            标识名将生成机器用户名 <code>sa.&lt;空间&gt;.&lt;标识&gt;</code>。绑定角色决定 API Key
            可选 scopes 上限；通常绑定「空间成员」只读即可，需要触发流水线再选研发角色。
          </a-alert>

          <a-form :model="form" layout="vertical" class="sa-form">
            <template v-if="isAgentPurpose">
              <h3 class="section-title">目标客户端</h3>
              <p class="section-lead">
                先选主要使用的平台，便于列表识别；也可选「其他 / 多端共用」。后续可改。
              </p>
              <div class="client-grid">
                <button
                  v-for="c in agentClientOptions"
                  :key="c.value"
                  type="button"
                  class="client-card"
                  :class="{ 'is-active': form.agent_client === c.value }"
                  @click="selectAgentClient(c.value)"
                >
                  <div class="client-card-head">
                    <span class="client-card-title">{{ c.label }}</span>
                    <a-tag v-if="c.hint" size="small" color="arcoblue">{{ c.hint }}</a-tag>
                  </div>
                  <p class="client-card-desc">{{ c.description || '' }}</p>
                </button>
              </div>
            </template>

            <h3 class="section-title">基本信息</h3>
            <div class="form-grid">
              <a-form-item label="标识名" required>
                <a-input
                  v-model="form.name"
                  placeholder="如 agent-cursor / ci-deploy"
                  allow-clear
                  :max-length="48"
                  :disabled="isEdit"
                  @change="nameTouched = true"
                />
                <template #extra>
                  <template v-if="isEdit">标识创建后不可改。机器用户：</template>
                  <template v-else>小写字母、数字、连字符；创建后不可改。预览：</template>
                  <code>{{ usernamePreview }}</code>
                </template>
              </a-form-item>
              <a-form-item label="显示名">
                <a-input
                  v-model="form.display_name"
                  placeholder="如 Cursor 智能体（只读）"
                  allow-clear
                  @change="displayTouched = true"
                />
              </a-form-item>
              <a-form-item label="描述" class="is-full">
                <a-textarea
                  v-model="form.description"
                  placeholder="用途说明，便于同事识别"
                  :max-length="200"
                  allow-clear
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                />
              </a-form-item>
            </div>

            <h3 class="section-title">绑定角色</h3>
            <p class="section-lead">
              <template v-if="isAgentPurpose">
                多选 AI 用途角色决定能力上限。人类业务角色（member / biz_* 等）含 chat / Secret /
                自管 SA，平台硬禁，不在此列出。同权主备请创建后多发 Key。
              </template>
              <template v-else>
                决定该账号在本空间的能力上限；API Key 只能再缩小，不能放大。
              </template>
            </p>
            <p v-if="roleHint" class="submit-block-hint">{{ roleHint }}</p>
            <a-spin :loading="rolesLoading">
              <template v-if="isAgentPurpose">
                <div v-if="agentSelectableRoles.length" class="role-grid">
                  <a-tooltip
                    v-for="r in agentSelectableRoles"
                    :key="r.id"
                    :content="roleLockReason(r)"
                    :disabled="!roleLockReason(r)"
                  >
                    <span class="role-card-wrap">
                    <button
                      type="button"
                      class="role-card"
                      :class="{
                        'is-active': form.role_ids.includes(r.id),
                        'is-denied': isRoleLocked(r),
                      }"
                      :disabled="isRoleLocked(r)"
                      @click="toggleRole(r)"
                    >
                    <div class="role-card-head">
                      <a-checkbox
                        :model-value="form.role_ids.includes(r.id)"
                        :disabled="isRoleLocked(r)"
                        @click.stop
                        @change="() => toggleRole(r)"
                      />
                      <span class="role-card-title">{{ r.display_name || r.name }}</span>
                      <a-tag v-if="aiRoleMeta(r).tier" size="small" color="purple">
                        {{ aiRoleMeta(r).tier }}
                      </a-tag>
                      <a-tag v-if="aiRoleMeta(r).recommended" size="small" color="arcoblue">推荐</a-tag>
                      <a-tag v-if="aiRoleMeta(r).admin_only" size="small" color="orangered">
                        仅超管
                      </a-tag>
                      <a-tag
                        v-if="aiRoleMeta(r).risk === 'high'"
                        size="small"
                        color="red"
                      >
                        高危
                      </a-tag>
                      <a-tag
                        v-else-if="aiRoleMeta(r).risk === 'medium'"
                        size="small"
                        color="orangered"
                      >
                        危险
                      </a-tag>
                    </div>
                    <code class="role-card-code">{{ r.name }}</code>
                    <p class="role-card-desc">
                      {{ r.description || '空间角色，能力由角色矩阵决定。' }}
                    </p>
                    </button>
                    </span>
                  </a-tooltip>
                </div>
                <a-empty v-else description="暂无可用 AI 角色，请确认服务已同步内置角色" />

                <a-collapse
                  v-if="agentBannedRoles.length"
                  :bordered="false"
                  expand-icon-position="right"
                  class="sa-banned-collapse"
                >
                  <a-collapse-item key="banned" :header="`不可用于智能体（硬禁 ${agentBannedRoles.length}）`">
                    <p class="section-lead">
                      含 Secret / 自管 SA / 页内 chat 等平台硬禁能力；请改用上方 AI curated 角色。
                    </p>
                    <ul class="sa-banned-list">
                      <li v-for="r in agentBannedRoles" :key="r.id">
                        <span>{{ r.display_name || r.name }}</span>
                        <code>{{ r.name }}</code>
                        <span class="is-muted">{{ hardBanReason(r) }}</span>
                      </li>
                    </ul>
                  </a-collapse-item>
                </a-collapse>
              </template>
              <template v-else>
                <div v-if="displayRoleOptions.length" class="role-grid">
                  <button
                    v-for="r in displayRoleOptions"
                    :key="r.id"
                    type="button"
                    class="role-card"
                    :class="{ 'is-active': form.role_ids.includes(r.id) }"
                    @click="toggleRole(r)"
                  >
                    <div class="role-card-head">
                      <a-checkbox
                        :model-value="form.role_ids.includes(r.id)"
                        @click.stop
                        @change="() => toggleRole(r)"
                      />
                      <span class="role-card-title">{{ r.display_name || r.name }}</span>
                      <a-tag v-if="r.name === 'member'" size="small" color="arcoblue">推荐起步</a-tag>
                    </div>
                    <code class="role-card-code">{{ r.name }}</code>
                    <p class="role-card-desc">
                      {{ r.description || '空间角色，能力由角色矩阵决定。' }}
                    </p>
                  </button>
                </div>
                <a-empty v-else description="暂无可用空间角色" />
              </template>
            </a-spin>

            <template v-if="isAgentPurpose">
              <h3 class="section-title">权限 Diff</h3>
              <p class="section-lead">
                相对空账号将新增以下能力。风险级优先取 Permission.agent_risk（catalog）；缺失时再按敏感度/写动作兜底。
              </p>
              <a-spin :loading="diffLoading">
                <div v-if="diffItems.length" class="diff-list">
                  <div
                    v-for="item in diffItems"
                    :key="item.code"
                    class="diff-row"
                    :class="`is-${item.risk}`"
                  >
                    <a-tag size="small" :color="riskColor(item.risk)">{{ item.risk }}</a-tag>
                    <code>{{ item.code }}</code>
                    <span class="diff-label">{{ item.label }}</span>
                    <a-tag v-if="item.is_run" size="small" color="orangered">run</a-tag>
                    <a-tag v-if="item.needs_approval" size="small" color="purple">调用时需审批</a-tag>
                  </div>
                </div>
                <a-empty v-else description="尚未解析到能力（请先选角色）" />
              </a-spin>

              <div
                v-if="needsTypeConfirm"
                class="confirm-box"
                :class="{ 'is-high': hasHighRisk }"
              >
                <h4 class="confirm-title">
                  {{ hasHighRisk ? '高危确认' : '风险确认' }}
                </h4>
                <p class="confirm-lead">
                  Agent 将获得上表写/跑能力；操作将审计，责任在本空间。请输入空间 code
                  <code>{{ nsCode }}</code> 确认。
                </p>
                <a-input
                  v-model="form.confirm_code"
                  :placeholder="`输入 ${nsCode}`"
                  allow-clear
                />
              </div>
            </template>
          </a-form>
        </div>

        <aside class="form-card page-panel sa-side">
          <h3 class="section-title">创建后怎么做</h3>
          <ol v-if="isAgentPurpose" class="usage-steps">
            <li>勾选角色、核对 Diff 后保存</li>
            <li>进入智能体工作台签发 API Key</li>
            <li>在工作台展开「本机客户端接入」按客户端写入配置</li>
            <li>勿把 Key 提交仓库或贴进网页</li>
          </ol>
          <ol v-else class="usage-steps">
            <li>保存服务账号</li>
            <li>进入 API Key 页签发密钥并勾选 scopes</li>
            <li>把明文 Key 写入 CI Secret，勿提交仓库</li>
            <li>用 <code>Authorization: Bearer</code> 调用开放接口</li>
          </ol>
          <div v-if="isAgentPurpose" class="usage-block">
            <div class="usage-label">目标客户端</div>
            <p class="usage-risk">
              {{ agentClientLabel(form.agent_client) || '尚未选择' }}
            </p>
          </div>
          <div class="usage-block">
            <div class="usage-label">本次将绑定</div>
            <div v-if="selectedRoles.length" class="usage-tags">
              <a-tag
                v-for="r in selectedRoles"
                :key="r.id"
                size="small"
                color="arcoblue"
              >
                {{ r.display_name || r.name }}
              </a-tag>
            </div>
            <p v-else class="is-muted">尚未选择角色</p>
          </div>
          <div v-if="isAgentPurpose" class="usage-block">
            <div class="usage-label">风险摘要</div>
            <p class="usage-risk">
              高 {{ riskCounts.high }} · 中 {{ riskCounts.medium }} · 低 {{ riskCounts.low }}
              <template v-if="runPermCount"> · run {{ runPermCount }}</template>
            </p>
          </div>
        </aside>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import { useAuthzStore } from '@/stores/authz'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  AI_AGENT_CLIENT_OPTIONS,
  AI_AGENT_DEBUG_ENABLED,
  AI_AGENT_HARD_BAN_PERMS,
  agentClientLabel,
  agentRoleMeta,
  ensureAiCatalog,
  purposeAllowed,
} from '@/utils/aiCatalog'
import { ensurePermissionCatalog, permLabel } from '@/utils/perm'

const route = useRoute()
const router = useRouter()
const authzStore = useAuthzStore()
const isAdmin = computed(() => !!authzStore.isAdmin)
const nsId = computed(() => route.params.id)
const saId = computed(() => route.params.saId)
const isEdit = computed(() => !!saId.value)

const purposeQuery = computed(() => String(route.query.purpose || ''))
const isAgentPurpose = computed(() =>
  ['ai_reader', 'ai_agent'].includes(purposeQuery.value),
)

const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: route.params.id },
  query: { tab: isAgentPurpose.value ? 'ai' : 'credentials' },
})

const loading = ref(false)
const submitting = ref(false)
const rolesLoading = ref(false)
const diffLoading = ref(false)
const nsCode = ref('')
const roleOptions = ref([])
const defaultRoleId = ref(0)
/** roleId -> perm codes */
const rolePermMap = ref({})
/** perm code -> { access_mode, sensitive, display_name, action, agent_risk } */
const permMetaMap = ref({})
const approvalPermSet = ref(new Set())
const agentPolicy = ref(null)

const form = ref({
  name: '',
  display_name: '',
  description: '',
  role_ids: [],
  confirm_code: '',
  agent_client: '',
})

const agentClientOptions = computed(() => AI_AGENT_CLIENT_OPTIONS || [])

/** 用户是否已手动改过标识 / 显示名（避免切客户端时强行覆盖） */
const nameTouched = ref(false)
const displayTouched = ref(false)

const aiRoleMeta = (role) => agentRoleMeta(role?.name)

const clientSuggestedName = (client) => {
  if (!client || client === 'other') return 'project-agent'
  return `agent-${client}`
}

const clientSuggestedDisplay = (client) => {
  const label = agentClientLabel(client)
  if (!client || client === 'other') return '项目智能体（只读）'
  return `${label} 智能体（只读）`
}

const selectAgentClient = (value) => {
  form.value.agent_client = value
  if (!isEdit.value) {
    if (!nameTouched.value) form.value.name = clientSuggestedName(value)
    if (!displayTouched.value) form.value.display_name = clientSuggestedDisplay(value)
  }
}

const displayRoleOptions = computed(() => {
  const list = [...(roleOptions.value || [])]
  if (!isAgentPurpose.value) return list
  return list.sort((a, b) => {
    const sa = aiRoleMeta(a).sort
    const sb = aiRoleMeta(b).sort
    if (sa !== sb) return sa - sb
    return String(a.display_name || a.name).localeCompare(String(b.display_name || b.name))
  })
})

const agentSelectableRoles = computed(() => {
  if (!isAgentPurpose.value) return []
  return displayRoleOptions.value.filter((r) => {
    if (isRoleHardBanned(r)) return false
    if (isDebugRole(r) && !AI_AGENT_DEBUG_ENABLED.value && !form.value.role_ids.includes(r.id)) {
      return false
    }
    return true
  })
})

const agentBannedRoles = computed(() => {
  if (!isAgentPurpose.value) return []
  return displayRoleOptions.value.filter((r) => isRoleHardBanned(r))
})

const pageTitle = computed(() => {
  if (isEdit.value && isAgentPurpose.value) return '调整智能体能力'
  if (isEdit.value) return '编辑服务账号'
  if (!isAgentPurpose.value) return '新建服务账号'
  return '开通项目智能体'
})

const submitLabel = computed(() => (isEdit.value ? '保存' : '创建'))

const pageDesc = computed(() => {
  if (isEdit.value && isAgentPurpose.value) {
    return '增删角色即可升档 / 降档，核对 Diff 后确认。Key 不必重签，能力随 SA 天花板变化。'
  }
  if (!isAgentPurpose.value) {
    return '非人身份，供 CI / 脚本调用本空间开放接口。创建后请立刻签发 API Key，并按最小权限勾选 scopes。'
  }
  return '供 Cursor / Copilot / Codex 等 Agent 客户端：选客户端 → 多选角色 → 看 Diff → 签发 API Key → 本机 MCP / OpenAPI。模型在客户端，不走页内助手额度。'
})

const agentAlertText = computed(() => {
  return '建议从「AI 只读」起步；研发 / 测试 / 运维请勾选对应 AI 角色，勿整包绑 biz_*（含 chat / Secret / 自管 SA）。AI Debug 仅系统管理员可开。目标客户端便于列表识别，可后改。'
})

const usernamePreview = computed(() => {
  const name = form.value.name?.trim() || '<标识>'
  const code = nsCode.value || '<空间>'
  return `sa.${code}.${name}`
})

const selectedRoles = computed(() => {
  const set = new Set(form.value.role_ids || [])
  return (roleOptions.value || []).filter((r) => set.has(r.id))
})

const hardBanSet = computed(() => new Set(AI_AGENT_HARD_BAN_PERMS || []))

const isRunCode = (code) => {
  const c = String(code || '')
  return c.endsWith(':run') || c.includes(':run') || c.endsWith(':execute')
}

const classifyRisk = (code, meta) => {
  if (!code) return 'low'
  if (meta?.agent_risk) return meta.agent_risk
  if (hardBanSet.value.has(code) || code === '*') return 'high'
  if (meta?.sensitive) return 'high'
  if (
    String(code).includes('traffic') ||
    String(code).includes('gateway') ||
    String(code).includes('release:write') ||
    String(code).includes('instance_ops:execute')
  ) {
    return 'high'
  }
  const mode = meta?.access_mode || ''
  const action = meta?.action || ''
  if (mode === 'write' || ['manage', 'run', 'write', 'execute'].includes(action) || isRunCode(code)) {
    return 'medium'
  }
  return 'low'
}

const diffItems = computed(() => {
  const codes = new Set()
  for (const id of form.value.role_ids || []) {
    for (const c of rolePermMap.value[id] || []) {
      if (c) codes.add(c)
    }
  }
  const items = [...codes].map((code) => {
    const meta = permMetaMap.value[code] || {}
    const risk = classifyRisk(code, meta)
    return {
      code,
      label: meta.display_name || permLabel(code) || code,
      risk,
      is_run: isRunCode(code),
      needs_approval: approvalPermSet.value.has(code),
      banned: hardBanSet.value.has(code),
    }
  })
  const order = { high: 0, medium: 1, low: 2 }
  items.sort((a, b) => (order[a.risk] ?? 9) - (order[b.risk] ?? 9) || a.code.localeCompare(b.code))
  return items
})

const riskCounts = computed(() => {
  const c = { high: 0, medium: 0, low: 0 }
  for (const i of diffItems.value) c[i.risk] = (c[i.risk] || 0) + 1
  return c
})

const runPermCount = computed(() => diffItems.value.filter((i) => i.is_run).length)
const hasHighRisk = computed(() => riskCounts.value.high > 0)
const hasMediumRisk = computed(() => riskCounts.value.medium > 0)
const hasBannedInDiff = computed(() => diffItems.value.some((i) => i.banned))

const needsTypeConfirm = computed(() => {
  if (!isAgentPurpose.value) return false
  return hasHighRisk.value || hasMediumRisk.value
})

const roleHint = computed(() => {
  if (!isAgentPurpose.value) return ''
  if (hasBannedInDiff.value) {
    return '所选角色含平台硬禁能力，无法创建。请更换角色。'
  }
  return ''
})

const submitBlockReason = computed(() => {
  if (isAgentPurpose.value && !form.value.agent_client) {
    return '请选择目标客户端（Cursor / Copilot 等）'
  }
  if (!isEdit.value) {
    if (!form.value.name?.trim()) return '请填写标识名'
    if (!/^[a-z0-9]([a-z0-9-]*[a-z0-9])?$/.test(form.value.name.trim())) {
      return '标识名仅允许小写字母、数字与中间连字符'
    }
  }
  if (!form.value.role_ids?.length) return '请至少绑定一个角色'
  if (isAgentPurpose.value) {
    if (selectedRoles.value.some((r) => isRoleHardBanned(r))) {
      return '含硬禁角色，请去掉后再保存'
    }
    if (selectedRoles.value.some((r) => isPurposeDenied(r))) {
      return '含空间策略禁止的档位，请去掉后再保存'
    }
    if (selectedRoles.value.some((r) => isAdminOnlyLocked(r))) {
      return 'AI Debug 仅系统管理员可绑定'
    }
    if (hasBannedInDiff.value) return '能力 Diff 含平台硬禁项'
    if (needsTypeConfirm.value) {
      if (!form.value.confirm_code?.trim()) return '请输入空间 code 完成确认'
      if (form.value.confirm_code.trim() !== nsCode.value) {
        return '确认文案须与空间 code 完全一致'
      }
    }
  }
  return ''
})

const riskColor = (risk) => {
  if (risk === 'high') return 'red'
  if (risk === 'medium') return 'orangered'
  return 'gray'
}

const roleHardBanCodes = (role) => {
  if (!role?.id) return []
  const codes = rolePermMap.value[role.id] || []
  return codes.filter((c) => hardBanSet.value.has(c))
}

const isRoleHardBanned = (role) => {
  if (!isAgentPurpose.value) return false
  return roleHardBanCodes(role).length > 0
}

const isDebugRole = (role) =>
  role?.name === 'ai_debug' || !!aiRoleMeta(role).admin_only

const isPurposeDenied = (role) => {
  if (!isAgentPurpose.value) return false
  const tier = aiRoleMeta(role).tier
  if (!tier) return false
  return !purposeAllowed(tier, agentPolicy.value)
}

const isDebugConfigOff = () => !AI_AGENT_DEBUG_ENABLED.value

const isAdminOnlyLocked = (role) => {
  if (!isAgentPurpose.value) return false
  if (!isDebugRole(role)) return false
  if (isDebugConfigOff()) return false
  if (isAdmin.value) return false
  return !form.value.role_ids.includes(role.id)
}

const isRoleLocked = (role) => isPurposeDenied(role) || isAdminOnlyLocked(role)

const roleLockReason = (role) => {
  if (isDebugRole(role) && isDebugConfigOff()) {
    return '平台未开启 AI Debug（application.toml [ai_agent] debug）'
  }
  if (isAdminOnlyLocked(role)) return '仅系统管理员可绑定 AI Debug'
  if (isPurposeDenied(role)) return purposeDenyReason(role)
  return ''
}

const purposeDenyReason = (role) => {
  const tier = aiRoleMeta(role).tier
  if (!tier) return '空间策略不允许该档位'
  return `空间策略不允许 ${tier} 档位`
}

const hardBanReason = (role) => roleHardBanCodes(role).slice(0, 3).join(', ')

const toggleRole = (role) => {
  if (!role?.id) return
  if (isRoleHardBanned(role)) {
    Message.warning('该角色含平台硬禁能力，不能绑给项目智能体')
    return
  }
  if (isAdminOnlyLocked(role)) {
    Message.warning('仅系统管理员可绑定 AI Debug')
    return
  }
  if (isDebugRole(role) && isDebugConfigOff() && !form.value.role_ids.includes(role.id)) {
    Message.warning('平台未开启 AI Debug')
    return
  }
  if (isPurposeDenied(role)) {
    Message.warning(purposeDenyReason(role))
    return
  }
  const set = new Set(form.value.role_ids || [])
  if (set.has(role.id)) set.delete(role.id)
  else set.add(role.id)
  form.value.role_ids = [...set]
}

const applyAgentDefaults = () => {
  const aiReader = (roleOptions.value || []).find((x) => x.name === 'ai_reader')
  const client = form.value.agent_client || 'cursor'
  form.value.agent_client = client
  if (!nameTouched.value) form.value.name = clientSuggestedName(client)
  if (!displayTouched.value) form.value.display_name = clientSuggestedDisplay(client)
  form.value.description =
    form.value.description ||
    '项目智能体：按所选角色授权；模型在目标客户端，不走页内助手额度。'
  form.value.confirm_code = ''
  if (aiReader?.id && !isRoleHardBanned(aiReader)) {
    form.value.role_ids = [aiReader.id]
  } else if (defaultRoleId.value) {
    form.value.role_ids = [defaultRoleId.value]
  }
}

const loadRolePermissions = async () => {
  const roles = roleOptions.value || []
  if (!roles.length) {
    rolePermMap.value = {}
    return
  }
  diffLoading.value = true
  try {
    const entries = await Promise.all(
      roles.map(async (r) => {
        try {
          const data = await API.mcenter.RolePermissions(r.id)
          const codes = (data?.perm_codes || data?.items || [])
            .map((x) => (typeof x === 'string' ? x : x?.code || x?.perm_code || ''))
            .filter(Boolean)
          return [r.id, codes]
        } catch {
          return [r.id, []]
        }
      }),
    )
    rolePermMap.value = Object.fromEntries(entries)
  } finally {
    diffLoading.value = false
  }
}

const loadPermMeta = async () => {
  try {
    await ensurePermissionCatalog()
    const data = await API.mcenter.PermissionList({ page_size: 500, page_number: 1 })
    const map = {}
    for (const p of data?.items || []) {
      if (!p?.code) continue
      map[p.code] = {
        access_mode: p.access_mode,
        sensitive: !!p.sensitive,
        display_name: p.display_name,
        action: p.action,
        agent_risk: p.agent_risk || '',
      }
    }
    permMetaMap.value = map
    try {
      const eps = await API.mcenter.EndpointList({ page_size: 500, page_number: 1 })
      const set = new Set()
      for (const e of eps?.items || []) {
        if (e?.required_approval && e?.perm) set.add(e.perm)
      }
      approvalPermSet.value = set
    } catch {
      approvalPermSet.value = new Set()
    }
  } catch {
    permMetaMap.value = {}
    approvalPermSet.value = new Set()
  }
}

const load = async () => {
  try {
    loading.value = true
    rolesLoading.value = true
    if (isAgentPurpose.value) {
      await ensureAiCatalog()
    }
    const [ns, opts] = await Promise.all([
      API.mcenter.NamespaceDetail(nsId.value),
      API.mcenter.NamespaceMemberOptions(nsId.value),
      isAgentPurpose.value ? loadPermMeta() : Promise.resolve(),
    ])
    nsCode.value = ns?.code || ''
    roleOptions.value = opts?.roles || []
    defaultRoleId.value = opts?.default_role_id || 0

    if (isAgentPurpose.value && nsCode.value) {
      try {
        agentPolicy.value = await API.ai.GetAgentPolicy(nsCode.value)
      } catch {
        agentPolicy.value = { unrestricted: true, allowed_purposes: [] }
      }
    }

    if (isAgentPurpose.value) {
      await loadRolePermissions()
    }

    if (isEdit.value) {
      const sa = await API.mcenter.ServiceAccountDetail(nsId.value, saId.value)
      form.value.name = (sa?.user_name || '').replace(/^sa\.[^.]+\./, '') || sa?.user_name || ''
      form.value.display_name = sa?.display_name || ''
      form.value.description = sa?.description || ''
      form.value.role_ids = [...(sa?.role_ids || [])]
      form.value.agent_client = sa?.agent_client || ''
      nameTouched.value = true
      displayTouched.value = true
    } else if (isAgentPurpose.value) {
      applyAgentDefaults()
    } else if (defaultRoleId.value) {
      form.value.role_ids = [defaultRoleId.value]
    }
  } catch {
    roleOptions.value = []
  } finally {
    rolesLoading.value = false
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  try {
    submitting.value = true
    if (isEdit.value) {
      await API.mcenter.UpdateServiceAccount(nsId.value, saId.value, {
        display_name: form.value.display_name?.trim() || undefined,
        description: form.value.description?.trim() || '',
        role_ids: form.value.role_ids,
        ...(isAgentPurpose.value ? { agent_client: form.value.agent_client || '' } : {}),
      })
      Message.success('已更新智能体能力')
      goBack()
      return
    }
    const created = await API.mcenter.CreateServiceAccount(nsId.value, {
      name: form.value.name.trim(),
      display_name: form.value.display_name?.trim() || undefined,
      description: form.value.description?.trim() || '',
      role_ids: form.value.role_ids,
      ...(isAgentPurpose.value && form.value.agent_client
        ? { agent_client: form.value.agent_client }
        : {}),
    })
    Message.success('服务账号已创建，请继续签发 API Key')
    const createdId = created?.id
    if (createdId) {
      router.replace({
        name: 'ServiceAccountApiKeyList',
        params: { id: nsId.value, saId: createdId },
        query: isAgentPurpose.value ? { purpose: 'ai_agent' } : {},
      })
      return
    }
    goBack()
  } finally {
    submitting.value = false
  }
}

watch(
  () => form.value.role_ids,
  () => {
    form.value.confirm_code = ''
  },
)

onMounted(load)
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

.sa-form-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 16px;
  align-items: start;
}

.sa-alert {
  margin-bottom: 16px;
}

.section-title {
  margin: 0 0 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.section-lead {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.sa-form .section-title {
  margin-top: 20px;
}

.sa-form .section-title:first-of-type {
  margin-top: 0;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid .is-full {
  grid-column: 1 / -1;
}

.client-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 10px;
  margin-bottom: 8px;
}

.client-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px;
  text-align: left;
  cursor: pointer;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  color: inherit;
}

.client-card:hover {
  border-color: rgb(var(--primary-6));
}

.client-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.client-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.client-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.client-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.submit-block-hint {
  margin: 0 0 10px;
  font-size: 12px;
  color: rgb(var(--warning-6));
}

.role-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 10px;
}
.role-card-wrap {
  display: block;
  min-width: 0;
}
.role-card-wrap .role-card {
  width: 100%;
}

.sa-banned-collapse {
  margin-top: 14px;
}

.sa-banned-collapse :deep(.arco-collapse-item-header) {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-3);
}

.sa-banned-collapse :deep(.arco-collapse-item-content) {
  padding-left: 0;
  padding-right: 0;
}

.sa-banned-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sa-banned-list li {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 8px;
  font-size: 12px;
  color: var(--color-text-2);
}

.sa-banned-list code {
  font-size: 11px;
  color: var(--color-text-3);
}

.role-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 110px;
}

.role-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.role-card.is-banned {
  opacity: 0.72;
  cursor: not-allowed;
  border-style: dashed;
}

.role-card:disabled,
.role-card.is-denied {
  opacity: 0.55;
  cursor: not-allowed;
}

.role-card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.role-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.role-card-code {
  font-size: 11px;
  color: var(--color-text-3);
}

.role-card-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.45;
  flex: 1;
}

.diff-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 280px;
  overflow: auto;
  padding: 4px 0;
}

.diff-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 6px 8px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  font-size: 12px;
}

.diff-row.is-high {
  border-color: rgba(var(--danger-6), 0.45);
}

.diff-row.is-medium {
  border-color: rgba(var(--warning-6), 0.4);
}

.diff-row code {
  font-size: 11px;
}

.diff-label {
  color: var(--color-text-2);
}

.confirm-box {
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid rgba(var(--warning-6), 0.45);
  background: rgba(var(--warning-6), 0.06);
}

.confirm-box.is-high {
  border-color: rgba(var(--danger-6), 0.5);
  background: rgba(var(--danger-6), 0.06);
}

.confirm-title {
  margin: 0 0 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.confirm-lead {
  margin: 0 0 10px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.sa-side {
  position: sticky;
  top: 16px;
}

.usage-steps {
  margin: 0 0 16px;
  padding-left: 18px;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.65;
}

.usage-block {
  margin-top: 8px;
}

.usage-label {
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-3);
}

.usage-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.usage-risk {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-2);
  font-variant-numeric: tabular-nums;
}

.is-muted {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

@media (max-width: 1100px) {
  .sa-form-layout {
    grid-template-columns: 1fr;
  }

  .sa-side {
    position: static;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>

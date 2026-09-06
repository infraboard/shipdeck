<template>
  <div class="detail-hero-page page-container handbook-page">
    <section class="detail-hero">
      <a-button type="text" class="detail-hero-back" @click="goBack">
        <template #icon><icon-left /></template>
      </a-button>
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">插件开发手册</h1>
          <a-tag color="arcoblue" size="medium">Developer Guide</a-tag>
        </div>
        <p class="detail-hero-desc">
          退出码约定、Input / Output 与 Callback API，指导你编写可被流水线复用的插件
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button type="primary" @click="goCreate">
          <template #icon><icon-plus /></template>
          上架插件
        </a-button>
      </div>
    </section>

    <div class="handbook-body">
      <div class="handbook-panel page-panel">
        <a-tabs v-model:active-key="activeTab" type="line">
          <a-tab-pane key="overview" title="概述">
            <div class="handbook-section">
              <h2>定位</h2>
              <p>
                插件（Job）是流水线中的可复用执行单元：声明参数、执行镜像/脚本，通过
                <strong>退出码</strong>告诉平台本轮结论。平台负责调度、状态持久化与 DAG
                推进——插件不需要自己长驻 poll。
              </p>
              <a-alert type="info" :show-icon="true" class="handbook-alert">
                <template #title>分层原则（务必遵守）</template>
                <ul class="handbook-list compact">
                  <li><strong>退出码</strong> = 插件开发者 API（你怎么表达本轮结果）</li>
                  <li>
                    <strong>等待中 / 待审核</strong> = 平台语义（释放 Agent、冻结 DAG、人审入口）
                  </li>
                </ul>
              </a-alert>

              <h2>推荐开发路径</h2>
              <ol class="handbook-steps">
                <li>在插件市场「上架插件」，填写分类、参数、执行器与失败策略</li>
                <li>编写脚本：写业务 output → 按约定 <code>exit</code></li>
                <li>在「调试运行」验证单步；再挂到流水线模板联调</li>
                <li>有状态场景可参考示范插件 <code>stateful_demo</code>（ticket / batch / gate）</li>
              </ol>

              <h2>行业对照</h2>
              <a-table
                :columns="industryColumns"
                :data="industryRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />
            </div>
          </a-tab-pane>

          <a-tab-pane key="exit-codes" title="退出码速查">
            <div class="handbook-section">
              <h2>插件退出码速查（有状态步骤）</h2>
              <p class="section-lead">
                Agent 根据进程退出码填充执行结果；插件<strong>不必</strong>写 JSON
                <code>completion</code> 字段。
              </p>

              <div class="exit-code-cheatsheet handbook-cheatsheet">
                <ul class="exit-code-cheatsheet__list">
                  <li>
                    <code>0</code> 成功 · <code>1</code> 失败（受失败策略 / max_retry）
                  </li>
                  <li><code>2</code> 立即同 phase 再跑（保留 state）</li>
                  <li><code>42</code> 等待中 · 到期或手动唤醒后再调度</li>
                  <li><code>43</code> 跳过 · <code>44</code> 待审核（人工门禁）</li>
                </ul>
                <p class="exit-code-cheatsheet__hint">
                  退出码是插件 API；「等待中 / 待审核」由平台承接。轮询请用 42 + Job
                  有状态轮询间隔，勿在容器内长驻 poll。
                </p>
              </div>

              <h3>完整码表</h3>
              <a-table
                :columns="exitColumns"
                :data="exitRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />

              <h3>扩展规则</h3>
              <ul class="handbook-list">
                <li><code>45</code>–<code>127</code>：预留给平台未来语义</li>
                <li>
                  <code>128+</code>：留给插件私有含义（平台按失败处理并记录
                  <code>exit_code</code>）
                </li>
              </ul>

              <h3>最小示例（Shell）</h3>
              <pre class="code-block" v-pre># 工单未完成 → 等待中
echo "ticket_id=WO-123" >> "${DEVOPS_OUTPUT_FILE}"
echo "_progress=43/100" >> "${DEVOPS_OUTPUT_FILE}"
echo "_wake_after_sec=60" >> "${DEVOPS_OUTPUT_FILE}"
exit 42

# 完成
echo "ticket_status=approved" >> "${DEVOPS_OUTPUT_FILE}"
exit 0</pre>
            </div>
          </a-tab-pane>

          <a-tab-pane key="io-api" title="Input / Output">
            <div class="handbook-section">
              <h2>Output（写回平台）</h2>
              <p>
                将 <code>key=value</code> 追加到环境变量
                <code>DEVOPS_OUTPUT_FILE</code> 指向的文件。业务键可供下游
                <code>${node.param}</code> 引用；以下以下划线开头的键为平台增强约定。
              </p>
              <a-table
                :columns="outputColumns"
                :data="outputRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />

              <h2>Resume 时平台注入（Input）</h2>
              <p>有状态步骤被唤醒再跑时，平台会注入下列键（可在脚本中读取）：</p>
              <a-table
                :columns="injectColumns"
                :data="injectRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />

              <h3>模板引用示例</h3>
              <pre class="code-block" v-pre>input:
  ticket_id: ${create_ticket.ticket_id}   # 上游步骤 output
  state_json: ${_state}                   # 本步骤持久化 state
  cursor: ${batch_step.cursor}            # 自引用上一轮 output</pre>

              <h2>日志模式</h2>
              <a-table
                :columns="logColumns"
                :data="logRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />
            </div>
          </a-tab-pane>

          <a-tab-pane key="callback" title="Callback API">
            <div class="handbook-section">
              <h2>Task Token（对齐 AWS Step Functions）</h2>
              <p>
                步骤进入<strong>等待中</strong>时，平台签发
                <code>_callback_token</code>。外部系统可凭 token 回调，无需轮询占满容器。
              </p>

              <h3>接口</h3>
              <pre class="code-block" v-pre>POST /api/devops-server/v1/pipeline_task/callback
Content-Type: application/json

{
  "token": "&lt;callback_token&gt;",
  "action": "resume",
  "state": { "ticket_status": "approved" },
  "message": "optional",
  "wake_after_sec": 300
}</pre>

              <a-table
                :columns="callbackColumns"
                :data="callbackRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />

              <a-alert type="warning" :show-icon="true" class="handbook-alert">
                <template #title>Token 消费</template>
                <code>resume</code> / <code>success</code> /
                <code>failure</code> 成功后会消费 token，防止重放；
                <code>heartbeat</code> 保留 token 并延长等待。
              </a-alert>
            </div>
          </a-tab-pane>

          <a-tab-pane key="failure" title="失败策略">
            <div class="handbook-section">
              <h2>on_failure_policy</h2>
              <p>
                插件用 <code>exit 1</code> 表达「本轮失败」；失败后怎么办由 Job / 节点上的
                <code>on_failure_policy</code> 决定，不要用退出码扩展多种失败语义。
              </p>
              <a-table
                :columns="policyColumns"
                :data="policyRows"
                :pagination="false"
                size="small"
                :bordered="{ cell: true }"
              />
              <ul class="handbook-list">
                <li>
                  <code>exit 42</code> 与失败策略无关：始终进入等待中，不计入 max_retry
                </li>
                <li>
                  <code>exit 2</code> 为显式立即重试，保留 state，与
                  <code>continue</code> 策略无关
                </li>
                <li>
                  兼容：历史 <code>ignore_error=true</code> ≈
                  <code>on_failure_policy=continue</code>
                </li>
              </ul>

              <h2>人审角色（audit_roles）</h2>
              <p>
                流水线模板可配置 <strong>人审角色</strong>，与「可运行角色」分离（类比 GitLab
                Maintainer vs Developer）。留空则人审回退可运行角色；手动唤醒等待中仍只用可运行角色。
              </p>

              <h2>超时前告警（escalation）</h2>
              <p>
                等待中 / 待审核接近超时（默认已用掉上限的 80%，
                <code>FLOW_STATEFUL_ESCALATION_RATIO</code>）时，平台写
                <code>[ESCALATION]</code> 日志与
                <code>status_extras.escalation_*</code>，列表 / DAG / 详情高亮「即将超时」。
              </p>
              <p>
                <strong>推送地址优先级</strong>：流水线模板「告警 Webhook」（运行快照
                <code>notify_webhook_url</code>）→ 平台环境变量
                <code>FLOW_ESCALATION_WEBHOOK_URL</code>。兼容飞书自定义机器人。
              </p>
            </div>
          </a-tab-pane>

          <a-tab-pane key="checklist" title="上架清单">
            <div class="handbook-section">
              <h2>上架前检查</h2>
              <ul class="handbook-checklist">
                <li>能力分类 / 细分 / 适用场景已填，描述能让编排者看懂用途</li>
                <li>入参声明完整；敏感项走密钥引用，勿明文写死</li>
                <li>退出码仅使用保留表；轮询场景用 42 + <code>_wake_after_sec</code></li>
                <li>需要人工门禁时用 44 或失败策略 <code>pause</code>，勿自建审批旁路</li>
                <li>调试运行通过后再 Publish；流水线引用已发布版本</li>
                <li>大 state 控制体积；超限会 spill 到平台 blob（可透明恢复）</li>
              </ul>

              <div class="handbook-cta-row">
                <a-button type="primary" @click="goCreate">
                  <template #icon><icon-plus /></template>
                  去上架插件
                </a-button>
                <a-button @click="goMarket">返回插件市场</a-button>
              </div>
            </div>
          </a-tab-pane>
        </a-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { IconLeft, IconPlus } from '@arco-design/web-vue/es/icon'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'

const router = useRouter()
const { goBack } = useFootprintBack({ name: 'JobList' })
const { activeTab } = useTabAnchor(
  ['overview', 'exit-codes', 'io-api', 'callback', 'failure', 'checklist'],
  { defaultTab: 'overview' },
)

const goCreate = () => router.push({ name: 'JobCreate' })
const goMarket = () => router.push({ name: 'JobList' })

const industryColumns = [
  { title: '能力', dataIndex: 'cap' },
  { title: '行业参考', dataIndex: 'ref' },
  { title: '本平台', dataIndex: 'ours' },
]
const industryRows = [
  { cap: '延期等待', ref: 'Airflow Sensor / Temporal timer', ours: 'exit 42 → 等待中' },
  { cap: '外部回调', ref: 'Step Functions Task Token', ours: 'Callback API + token' },
  { cap: '人工门禁', ref: 'Jenkins input / GitLab manual', ours: 'exit 44 / pause' },
  { cap: '失败继续', ref: 'GHA continue-on-error', ours: 'on_failure_policy=continue' },
]

const exitColumns = [
  { title: '码', dataIndex: 'code', width: 72 },
  { title: '常量', dataIndex: 'name', width: 160 },
  { title: '插件语义', dataIndex: 'meaning' },
  { title: '平台承接', dataIndex: 'platform', width: 120 },
]
const exitRows = [
  { code: '0', name: 'EXIT_SUCCESS', meaning: '本步骤逻辑完成', platform: '成功' },
  { code: '1', name: 'EXIT_FAILURE', meaning: '不可恢复失败', platform: '失败（可 max_retry）' },
  { code: '2', name: 'EXIT_RETRY', meaning: '瞬时失败，立即同 phase 再跑', platform: '重调度（保留 state）' },
  { code: '42', name: 'EXIT_DEFERRED', meaning: '本段完成，整体未完成', platform: '等待中' },
  { code: '43', name: 'EXIT_SKIP', meaning: '跳过本步', platform: '忽略执行' },
  { code: '44', name: 'EXIT_MANUAL_GATE', meaning: '主动请求人工审核', platform: '待审核' },
]

const outputColumns = [
  { title: '键', dataIndex: 'key', width: 180 },
  { title: '含义', dataIndex: 'meaning' },
  { title: '缺省', dataIndex: 'fallback', width: 220 },
]
const outputRows = [
  {
    key: '_wake_after_sec',
    meaning: '下次调度间隔（秒）',
    fallback: 'Job default_poll_interval → 平台默认 300s',
  },
  { key: '_progress', meaning: '进度文案，如 43/1000', fallback: 'UI 可不展示进度条' },
  { key: '_phase', meaning: '当前阶段名，如 poll / batch_loop', fallback: '仅记录，不强制' },
  {
    key: '_log_mode',
    meaning: 'append | rotate_progress',
    fallback: 'append',
  },
  {
    key: '_on_wait_timeout',
    meaning: '等待超时策略：fail（默认）| wake',
    fallback: 'fail',
  },
]

const injectColumns = [
  { title: '键', dataIndex: 'key', width: 180 },
  { title: '来源', dataIndex: 'source', width: 160 },
  { title: '用途', dataIndex: 'usage' },
]
const injectRows = [
  { key: '_state', source: 'task_state', usage: '阶段机完整状态（JSON）' },
  { key: '_phase', source: 'state.phase', usage: '脚本分支' },
  { key: '_attempt', source: '平台', usage: '观测与日志' },
  {
    key: '_wake_reason',
    source: 'schedule / manual / callback / timeout',
    usage: '为何被唤醒',
  },
  { key: '_callback_token', source: '平台签发', usage: '登记外部 webhook' },
]

const logColumns = [
  { title: '_log_mode', dataIndex: 'mode', width: 160 },
  { title: '行为', dataIndex: 'behavior' },
  { title: 'UI', dataIndex: 'ui', width: 200 },
]
const logRows = [
  { mode: 'append', behavior: 'stdout 追加（默认）', ui: '完整日志' },
  {
    mode: 'rotate_progress',
    behavior: '同一 progress slice 覆盖，唤醒前写 [PROGRESS] 摘要',
    ui: '最新一轮 + _progress',
  },
]

const callbackColumns = [
  { title: 'action', dataIndex: 'action', width: 120 },
  { title: '行为', dataIndex: 'behavior' },
  { title: 'Token', dataIndex: 'token', width: 100 },
]
const callbackRows = [
  { action: 'resume', behavior: '再调度跑一轮（默认）', token: '消费' },
  { action: 'heartbeat', behavior: '延长 wake_at，刷新超时锚点', token: '保留' },
  { action: 'success', behavior: '外部直接结案为成功，推进 DAG', token: '消费' },
  { action: 'failure', behavior: '外部结案为失败，走失败策略', token: '消费' },
]

const policyColumns = [
  { title: '策略', dataIndex: 'policy', width: 100 },
  { title: '含义', dataIndex: 'meaning' },
  { title: '步骤态', dataIndex: 'task', width: 100 },
]
const policyRows = [
  { policy: 'block', meaning: '阻断主路径（默认）；on_failure 分支仍可跑', task: '失败' },
  { policy: 'continue', meaning: '记为忽略执行，下游 on_success 仍推进', task: '忽略执行' },
  { policy: 'pause', meaning: '进入待审核，等人放行 / 重试 / 终止', task: '待审核' },
]
</script>

<style scoped>
.handbook-body {
  margin-top: 16px;
}

.handbook-panel {
  padding: 8px 24px 28px;
}

.handbook-section {
  width: 100%;
  max-width: none;
  padding: 8px 0 16px;
  box-sizing: border-box;
}

.handbook-section h2 {
  margin: 20px 0 10px;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.handbook-section h2:first-child {
  margin-top: 4px;
}

.handbook-section h3 {
  margin: 18px 0 8px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.handbook-section p,
.section-lead {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--color-text-2);
}

.handbook-alert {
  margin: 12px 0 16px;
}

.handbook-list,
.handbook-checklist {
  margin: 0 0 12px;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.8;
  color: var(--color-text-2);
}

.handbook-list.compact {
  margin: 0;
}

.handbook-steps {
  margin: 0 0 16px;
  padding-left: 20px;
  font-size: 13px;
  line-height: 1.9;
  color: var(--color-text-2);
}

.handbook-checklist li {
  margin-bottom: 4px;
}

.handbook-cheatsheet {
  margin: 0 0 20px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-2);
}

.exit-code-cheatsheet__list {
  margin: 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.8;
}

.exit-code-cheatsheet__list code {
  font-size: 12px;
  padding: 0 4px;
  background: var(--color-fill-2);
  color: rgb(var(--purple-6));
}

.exit-code-cheatsheet__hint {
  margin: 10px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.code-block {
  margin: 0 0 16px;
  padding: 12px 14px;
  font-size: 12px;
  line-height: 1.6;
  overflow-x: auto;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  color: var(--color-text-1);
  white-space: pre;
}

.handbook-cta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 20px;
}

.handbook-section :deep(.arco-table) {
  margin-bottom: 8px;
}
</style>

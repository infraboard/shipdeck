<template>
  <div v-if="show" class="du-access">
    <div class="du-access-line">
      <a
        v-if="accessUrl && !slotProbe && !entryUnreachable"
        class="du-access-url"
        :href="accessUrl"
        target="_blank"
        rel="noopener noreferrer"
        :title="urlOpenHint"
      >
        {{ accessUrl }}
      </a>
      <a-button
        v-if="accessUrl && !entryUnreachable"
        size="mini"
        type="text"
        title="复制入口地址"
        @click="copyAccessUrl"
      >
        <template #icon><icon-copy /></template>
      </a-button>
      <!-- 入口不可用（被接入环境 + 环境内地址）：**不**把打不开的地址渲染成入口 ✗，
           而是说清原因并给出改法 ✓（见 CLUSTER_AGENT_ARCHITECTURE §10.0 / A43）。 -->
      <template v-else-if="entryUnreachable">
        <span class="du-access-problem">{{ entryUnreachable }}</span>
        <a
          class="du-access-url"
          href="javascript:;"
          @click.prevent="goFixGateway"
        >
          去看网关
        </a>
      </template>
      <span v-else-if="accessNotApplicable || slotProbe" class="is-muted">{{ slotProbe ? '还没有独立入口' : '无公网入口' }}</span>
      <a
        v-else-if="accessNeedsGateway"
        class="du-access-url"
        href="javascript:;"
        @click.prevent="goAddGateway"
      >
        去添加网关
      </a>
      <span v-else class="is-muted">还没有可打开的地址</span>
      <PermAction
        code="mdeploy.deploy:read"
        :disabled="!!gatewayCheckBlock"
        :block-reason="gatewayCheckBlock"
      >
        <template #default="{ disabled }">
          <a-button
            size="small"
            type="outline"
            :disabled="disabled"
            :loading="gatewayChecking"
            @click="openGatewayCheck"
          >
            {{ checkButtonLabel }}
          </a-button>
        </template>
      </PermAction>
      <PermAction
        v-if="allowSlotProbe && !slotProbe"
        code="mdeploy.deploy:read"
      >
        <template #default="{ disabled }">
          <a-button
            size="small"
            type="text"
            :disabled="disabled"
            :loading="gatewayChecking"
            title="网关未通时的兜底：控制面直打预发 Pod"
            @click="runSlotProbe"
          >
            打 Pod
          </a-button>
        </template>
      </PermAction>
    </div>
    <p v-if="trafficScopeHint" class="du-access-note" role="note">
      {{ trafficScopeHint }}
    </p>
    <p v-if="entryUnreachable" class="du-access-note" role="note">
      这条地址是环境集群内的地址，浏览器打不开。「连通测试」仍可点：它由该环境的集群 agent 代发（通道 ≠ 对外入口）。
    </p>
    <p
      v-if="gatewayCheckResult && !checkVisible"
      class="du-access-check"
      :class="gatewayCheckResult.ok ? 'is-ok' : 'is-bad'"
      role="status"
    >
      {{ resultSummary }}
      <span v-if="gatewayCheckResult.status_code"> · HTTP {{ gatewayCheckResult.status_code }}</span>
      <a-button type="text" size="small" @click="checkVisible = true">查看报文</a-button>
    </p>
    <p v-if="probeHint" class="du-access-note">
      {{ probeHint }}
      <a
        v-if="probeURL && !slotProbe"
        class="du-access-url"
        :href="probeURL"
        target="_blank"
        rel="noopener noreferrer"
      >
        打开探测
      </a>
    </p>
    <a-modal
      :visible="checkVisible"
      :title="modalTitle"
      :footer="false"
      unmount-on-close
      width="720px"
      @cancel="checkVisible = false"
      @update:visible="(v) => { checkVisible = v }"
    >
      <a-form v-if="!slotProbe" layout="vertical" class="du-gray-form">
        <a-form-item label="入口">
          <a-input v-model="checkURL" placeholder="http://127.0.0.1:9080/payments/version" />
          <template #extra>{{ urlExtra }}</template>
        </a-form-item>
        <a-form-item label="方法">
          <a-radio-group v-model="grayMethod" type="button">
            <a-radio value="GET">GET</a-radio>
            <a-radio value="POST">POST</a-radio>
          </a-radio-group>
          <template #extra>默认 GET /&lt;service&gt;/version。只有改去测业务接口时才需要 POST 与报文。</template>
        </a-form-item>
        <a-form-item v-if="grayMethod === 'POST'" label="请求报文">
          <a-textarea
            v-model="grayBody"
            placeholder='例如 {"order_id":"gray","amount":1}'
            :auto-size="{ minRows: 2, maxRows: 6 }"
          />
        </a-form-item>
      </a-form>
      <p
        class="du-access-check"
        :class="gatewayChecking ? '' : gatewayCheckResult?.ok ? 'is-ok' : gatewayCheckResult ? 'is-bad' : ''"
        role="status"
      >
        <template v-if="gatewayChecking">{{ checkingText }}</template>
        <template v-else-if="gatewayCheckResult">
          {{ resultSummary }}
          <span v-if="gatewayCheckResult.status_code"> · HTTP {{ gatewayCheckResult.status_code }}</span>
          <span v-if="gatewayCheckResult.request_text && gatewayCheckResult.latency_ms != null">
            · {{ gatewayCheckResult.latency_ms }}ms
          </span>
        </template>
      </p>
      <p v-if="modalScopeNote" class="du-access-note">
        {{ modalScopeNote }}
      </p>
      <div v-if="isGrayHeaderCheck" class="du-gray-check">
        <p class="du-access-note">
          临时槽不接主流量。先在会话「配置白名单」里保存放行值，等规则已生效。这里带上同一个头再测；不带头会落到当前线上。响应报文由业务决定，平台不解读字段。
        </p>
        <p v-if="grayStatusNote" class="du-access-note">{{ grayStatusNote }}</p>
        <a-form layout="vertical" class="du-gray-form">
          <a-form-item label="灰度头">
            <a-input :model-value="grayHeaderName" readonly />
            <template #extra>{{ grayHeaderExtra }}</template>
          </a-form-item>
          <a-form-item label="值">
            <a-input v-model="grayHeaderValue" placeholder="与白名单里保存的值相同" />
          </a-form-item>
        </a-form>
      </div>
      <section class="du-access-packet">
        <div class="du-access-packet-h">
          <span>请求报文</span>
          <a-button
            v-if="gatewayCheckResult?.request_text"
            type="text"
            size="small"
            @click="copyPacket(gatewayCheckResult.request_text)"
          >
            复制
          </a-button>
        </div>
        <pre class="du-access-packet-body">{{ gatewayCheckResult?.request_text || '正在经网关发出请求…' }}</pre>
      </section>
      <section class="du-access-packet">
        <div class="du-access-packet-h">
          <span>响应报文</span>
          <a-button
            v-if="gatewayCheckResult?.response_text"
            type="text"
            size="small"
            @click="copyPacket(gatewayCheckResult.response_text)"
          >
            复制
          </a-button>
        </div>
        <pre class="du-access-packet-body">{{ responsePacketText }}</pre>
      </section>
      <div class="du-check-footer">
        <a-tooltip v-if="retryBlockReason" :content="retryBlockReason">
          <span class="disabled-btn-wrap">
            <a-button type="primary" disabled>{{ isGrayHeaderCheck ? '带头发测试' : '再测一次' }}</a-button>
          </span>
        </a-tooltip>
        <a-button
          v-else
          type="primary"
          :loading="gatewayChecking"
            @click="slotProbe ? runSlotProbe() : runGatewayCheck()"
          >
            {{ isGrayHeaderCheck ? '带头发测试' : '再测一次' }}
        </a-button>
        <a-button :disabled="gatewayChecking" @click="checkVisible = false">关闭</a-button>
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import { useRouter } from 'vue-router'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  ENTRY_TEST_GRAY,
  ENTRY_TEST_PRE,
  entryTestKindFromUnit,
  entryTestLabel,
  entryTestModalTitle,
  entryTestUrlExtra,
  envTypeOf,
} from '@/utils/entryTest'
import { IconCopy } from '@arco-design/web-vue/es/icon'

const props = defineProps({
  unit: { type: Object, default: null },
  /**
   * 本单元当前网关接流比例 0..100。
   * null：不适用（单槽详情等），按全量入口理解。
   */
  trafficPercent: { type: Number, default: null },
  /**
   * 多槽共享同一对外入口（金丝雀/蓝绿等）：连通测的是泳道路由，不是钉死本单元。
   */
  sharedEntry: { type: Boolean, default: false },
  /**
   * 临时灰度槽：不按权重接流。非空时连通测试可带白名单头。
   * { key, values, status }
   */
  grayAdmit: { type: Object, default: null },
  /** 覆盖默认分流说明（预发/灰度槽）。 */
  scopeHint: { type: String, default: '' },
  /** 预发槽：控制面打 Pod 探测路径，不经正式网关。 */
  slotProbe: { type: Boolean, default: false },
  allowSlotProbe: { type: Boolean, default: false },
  /** 正式槽测试名跟环境类型走（开发/测试/生产）。 */
  envType: { type: String, default: '' },
})

const router = useRouter()
const access = computed(() => props.unit?.access || null)
const resolvedEnvType = computed(() => envTypeOf(props.unit, props.envType))
const testKind = computed(() =>
  props.grayAdmit != null && entryTestKindFromUnit(props.unit) !== ENTRY_TEST_PRE
    ? ENTRY_TEST_GRAY
    : entryTestKindFromUnit(props.unit),
)
const checkButtonLabel = computed(() => entryTestLabel(testKind.value, resolvedEnvType.value))
const modalTitle = computed(() =>
  entryTestModalTitle(testKind.value, { slotProbe: props.slotProbe, envType: resolvedEnvType.value }),
)
const urlExtra = computed(() => entryTestUrlExtra(testKind.value))
const checkingText = computed(() => {
  if (props.slotProbe) return '正在打预发 Pod…'
  if (testKind.value === ENTRY_TEST_PRE) return '正在打预发入口…'
  if (testKind.value === ENTRY_TEST_GRAY) return '正在带头发灰度入口…'
  return '正在打正式入口…'
})
const show = computed(() => Boolean(props.unit && (access.value || props.slotProbe)))
const accessUrl = computed(() => access.value?.url || '')
const accessNotApplicable = computed(() => access.value?.blocker === 'not_applicable')
// entry_unreachable：被接入环境的网关登记了环境内地址 ⇒ 用户打不开 ⇒ **不当入口展示** ✗。
const entryUnreachable = computed(() => String(access.value?.entry_unreachable || '').trim())
const accessNeedsGateway = computed(
  () => access.value?.blocker === 'gateway_missing' || access.value?.blocker === 'exposure_off',
)
const gatewayChecking = ref(false)
const gatewayCheckResult = ref(null)
const checkVisible = ref(false)
const grayHeaderValue = ref('')
const grayMethod = ref('GET')
const grayBody = ref('')
const checkURL = ref('')
const isGrayHeaderCheck = computed(() => props.grayAdmit != null)
const grayHeaderName = computed(() => String(props.grayAdmit?.key || '').trim())

// `null` = 读不到（网关漂移/未接入）或本页不适用 ⇒ **保持 null**：
// 早先 `Number(null)` 会把它变成 `0`，于是「未知」被当成「0% 未接流」✗
//（实测：0 副本的正式槽被断言「网关不会把入口请求分到本单元」）。
const trafficPct = computed(() => {
  if (props.trafficPercent == null || props.trafficPercent === '') return null
  const n = Number(props.trafficPercent)
  if (!Number.isFinite(n)) return null
  return Math.min(100, Math.max(0, Math.round(n)))
})

const responsePacketText = computed(() => {
  if (gatewayCheckResult.value?.response_text) return gatewayCheckResult.value.response_text
  if (gatewayChecking.value) return '等待网关返回…'
  if (gatewayCheckResult.value?.message) return gatewayCheckResult.value.message
  return '等待网关返回…'
})

const trafficBlockReason = computed(() => {
  if (props.slotProbe || isGrayHeaderCheck.value) return ''
  if (!props.sharedEntry || trafficPct.value == null) return ''
  if (trafficPct.value <= 0) {
    return `本单元当前未接流（0%），网关不会把入口请求分到本单元，${entryTestLabel('serving', resolvedEnvType.value)}无法验证本单元`
  }
  return ''
})

const gatewayCheckBlock = computed(() => {
  if (!access.value && !props.slotProbe) return '还没有访问信息'
  if (props.slotProbe) return ''
  if (access.value?.check_blocked) return String(access.value.check_blocked)
  if (accessNotApplicable.value) return '该服务没有经网关的入口'
  if (!accessUrl.value) {
    if (access.value?.blocker === 'gateway_missing') return '环境还没有网关数据面，请先添加网关'
    return '还没有可测试的访问地址'
  }
  if (trafficBlockReason.value) return trafficBlockReason.value
  return ''
})

const grayHeaderExtra = computed(() => {
  if (!grayHeaderName.value) return '网关还没有登记识别字段。先到网关的灰度白名单里设置。'
  const saved = (props.grayAdmit?.values || []).filter(Boolean)
  if (!saved.length) return '先在会话「配置白名单」里保存这个头的值，再回到这里填同一个值。'
  return `白名单已保存：${saved.join('、')}`
})

const grayStatusNote = computed(() => {
  const status = String(props.grayAdmit?.status || '').trim()
  if (!status || status === 'effective') return ''
  return '规则还没已生效。在变成已生效之前，带头的请求仍会留在当前线上。'
})

function callableURL(raw) {
  const text = String(raw || '').trim()
  if (!text) return ''
  try {
    const parsed = new URL(text)
    if (parsed.pathname.endsWith('*')) {
      parsed.pathname = parsed.pathname.slice(0, -1) || '/'
    }
    parsed.hash = ''
    return parsed.toString()
  } catch {
    return text.endsWith('*') ? text.slice(0, -1) : text
  }
}

const retryBlockReason = computed(() => {
  if (gatewayCheckBlock.value) return gatewayCheckBlock.value
  if (props.slotProbe) return ''
  if (!String(checkURL.value || '').trim()) return '请填写入口地址'
  if (!isGrayHeaderCheck.value) return ''
  if (!grayHeaderName.value) return '网关还没有登记白名单 key'
  if (!String(grayHeaderValue.value || '').trim()) return '请填写和白名单相同的值'
  return ''
})

const trafficScopeHint = computed(() => {
  if (props.scopeHint) return props.scopeHint
  if (props.slotProbe) {
    return '预发还不经网关。点「预发测试」由控制面打预发 Pod。部署出独立入口后，同一按钮改为经预发 Host 打网关。'
  }
  if (isGrayHeaderCheck.value && accessUrl.value) {
    return '本槽不接主流量。先在会话里保存白名单，再点「灰度白名单测试」带上同一个头。不带头会落到当前线上。'
  }
  if (!props.sharedEntry || !accessUrl.value) return ''
  const w = trafficPct.value
  if (w == null) {
    return '测的是泳道对外入口是否可达；多槽时按网关权重分流，不保证命中本单元。'
  }
  if (w <= 0) {
    return '本单元未接流。打开上方地址会落到当前接流的槽，不是本单元。'
  }
  if (w < 100) {
    return `测的是泳道对外入口；当前约 ${w}% 流量到本单元，请求不一定命中本单元。`
  }
  return '本单元承接全量入口流量；连通结果可代表本入口到达本单元。'
})

const urlOpenHint = computed(() => {
  if (!props.sharedEntry) return ''
  const w = trafficPct.value
  if (w != null && w <= 0) return '打开入口会落到当前接流单元，不是本单元'
  if (w != null && w < 100) return `共享入口，约 ${w}% 可能到本单元`
  return '泳道对外入口'
})

const modalScopeNote = computed(() => {
  if (props.slotProbe) {
    return '这次打的是预发 Pod 自己的探测路径。通过只说明预发进程在应答，不代表公网已经切到预发。'
  }
  if (isGrayHeaderCheck.value) return ''
  if (props.sharedEntry) {
    const w = trafficPct.value
    if (w != null && w > 0 && w < 100) {
      return `只验证泳道对外路由是否可达（状态码 / 时延 / 报文）。当前本单元接流约 ${w}%，平台不保证本次请求命中本单元。响应体由业务决定，平台不做业务字段解读。`
    }
    if (w === 100) {
      return '本单元承接全量。验证经网关入口到达本单元（状态码 / 时延 / 报文）。响应体由业务决定，平台不做业务字段解读。'
    }
    return '只验证泳道对外路由是否可达（状态码 / 时延 / 报文）。多槽按权重分流。响应体由业务决定，平台不做业务字段解读。'
  }
  if (props.unit?.lane_id && accessUrl.value) {
    return '只验证本单元经网关的这一条路由是否可达（状态码 / 时延 / 报文）。响应体内容由业务决定，平台不做业务字段解读。'
  }
  return '验证经网关入口是否可达（状态码 / 时延 / 报文）。响应体由业务决定，平台不做业务字段解读。'
})

const resultSummary = computed(() => {
  const raw = String(gatewayCheckResult.value?.message || '').trim()
  if (!raw) return ''
  if (!props.sharedEntry) return raw
  const w = trafficPct.value
  if (w != null && w > 0 && w < 100) {
    return `${raw}（共享入口 · 约 ${w}% 到本单元）`
  }
  if (w === 100) return `${raw}（本单元全量）`
  return raw
})

const probeURL = computed(() => String(access.value?.probe_url || '').trim())
const probeHint = computed(() => {
  const path = String(access.value?.probe_path || '').trim()
  if (!path) return props.slotProbe ? '探测 /healthz（默认）。控制面打预发 Pod。' : ''
  if (accessNotApplicable.value && !props.slotProbe) return ''
  const source = access.value?.probe_source
  const where = source === 'service' ? '来自服务' : source === 'unit' ? '来自本单元' : '默认'
  if (props.slotProbe) {
    const src = source === 'service' ? '来自服务' : source === 'unit' ? '来自本单元' : '默认'
    return `探测 ${path}（${src}）。控制面打预发 Pod，不经正式网关。`
  }
  const gate = access.value?.probe_enforced
    ? '网关会向节点请求这条路径'
    : '尚未下发到网关，避免没有该接口的节点被摘掉'
  return `探测 ${path}（${where}）。${gate}。`
})

watch(
  () => [props.unit?.id, trafficPct.value],
  () => {
    gatewayCheckResult.value = null
    checkVisible.value = false
    checkURL.value = ''
  },
)

const copyPacket = async (text) => {
  const value = String(text || '').trim()
  if (!value) return
  try {
    await navigator.clipboard.writeText(value)
    Message.success('已复制')
  } catch {
    Message.error('复制失败')
  }
}

const prepareGrayFields = () => {
  if (!String(grayHeaderValue.value || '').trim()) {
    const first = (props.grayAdmit?.values || []).map((item) => String(item || '').trim()).find(Boolean)
    if (first) grayHeaderValue.value = first
  }
}

const openGatewayCheck = () => {
  if (gatewayCheckBlock.value) return
  if (props.slotProbe) {
    runSlotProbe()
    return
  }
  if (!String(checkURL.value || '').trim()) {
    checkURL.value = callableURL(
      props.unit?.access?.gateway_check_url || accessUrl.value,
    )
  }
  if (isGrayHeaderCheck.value) {
    prepareGrayFields()
    checkVisible.value = true
    return
  }
  runGatewayCheck()
}

const resultFromCheckError = (err) => {
  const status = Number(err?.response?.status || 0)
  const data = err?.response?.data
  let body = ''
  if (typeof data === 'string') body = data
  else if (data && typeof data === 'object') {
    body = String(data.message || '')
    try {
      const pretty = JSON.stringify(data, null, 2)
      if (pretty) body = pretty
    } catch {
      /* 保留 message */
    }
  }
  if (status) {
    return {
      ok: false,
      status_code: status,
      message: (data && data.message) || `平台返回 HTTP ${status}，报文见下方`,
      response_text: [`HTTP/1.1 ${status}`, '', body].join('\n').trim(),
    }
  }
  const timedOut = err?.code === 'ECONNABORTED' || /timeout/i.test(String(err?.message || ''))
  return {
    ok: false,
    message: timedOut ? '等待返回超时' : '没有连上平台',
    response_text: timedOut ? '请求已发出，等待返回超时，没有收到报文。' : '没有收到返回报文。',
  }
}

const runSlotProbe = async () => {
  const id = String(props.unit?.id || '').trim()
  if (!id || gatewayChecking.value) return
  gatewayChecking.value = true
  gatewayCheckResult.value = null
  checkVisible.value = true
  try {
    gatewayCheckResult.value = await API.mdeploy.DeployUnitSlotProbe(id)
  } catch (err) {
    gatewayCheckResult.value = resultFromCheckError(err)
  } finally {
    gatewayChecking.value = false
  }
}

const runGatewayCheck = async () => {
  const id = String(props.unit?.id || '').trim()
  if (!id || retryBlockReason.value) return
  if (gatewayChecking.value) return
  gatewayChecking.value = true
  gatewayCheckResult.value = null
  checkVisible.value = true
  const payload = {
    url: String(checkURL.value || '').trim(),
    method: grayMethod.value || 'GET',
  }
  if (payload.method === 'POST') payload.body = grayBody.value || ''
  if (isGrayHeaderCheck.value) {
    payload.header_name = grayHeaderName.value
    payload.header_value = String(grayHeaderValue.value || '').trim()
  }
  try {
    gatewayCheckResult.value = await API.mdeploy.DeployUnitGatewayCheck(id, payload)
  } catch (err) {
    gatewayCheckResult.value = resultFromCheckError(err)
  } finally {
    gatewayChecking.value = false
  }
}

const goAddGateway = () => {
  const envId = props.unit?.environment_id
  router.push({
    name: 'GatewayCreate',
    query: envId ? { environment_id: envId } : {},
  })
}

// 入口地址不可用时，直达**这套网关**的详情（比让用户自己找快 ✓）；没有设施 Id 才退回新建页。
const goFixGateway = () => {
  const id = String(access.value?.gateway_facility_id || '').trim()
  if (id) {
    router.push({ name: 'GatewayDetail', params: { id } })
    return
  }
  goAddGateway()
}

// 复制入口地址：灰度/预发验证要把它带进 curl、工单或聊天 ✓
async function copyAccessUrl() {
  const url = String(accessUrl.value || '')
  if (!url) return
  try {
    await navigator.clipboard.writeText(url)
    Message.success('已复制入口地址')
  } catch (e) {
    Message.error('复制失败：' + (e?.message || '浏览器未授权剪贴板'))
  }
}
</script>

<style scoped>
.du-access-line {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
  font-size: 13px;
}

.du-access-url {
  min-width: 0;
  overflow: hidden;
  color: rgb(var(--primary-6));
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  text-decoration: none;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.du-access-url:hover {
  text-decoration: underline;
}

/* 入口不可用（环境内地址）：说清原因，不用链接样式伪装成能打开 ✓。 */
.du-access-problem {
  min-width: 0;
  color: rgb(var(--orange-6));
  font-size: 13px;
  line-height: 1.5;
}

.du-access-line :deep(.arco-btn) {
  flex: none;
}

.du-access-note {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
}

.du-access-note .du-access-url {
  margin-left: 6px;
  font-size: 12px;
}

.du-access-check {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
}

.du-access-check.is-ok {
  color: rgb(var(--green-6));
}

.du-access-check.is-bad {
  color: rgb(var(--red-6));
}

.du-check-target {
  display: flex;
  align-items: baseline;
  gap: 8px;
  margin: 0 0 8px;
  min-width: 0;
}

.du-check-target .du-access-url {
  overflow: visible;
  white-space: normal;
  word-break: break-all;
}

.du-access-packet {
  min-width: 0;
  margin-top: 8px;
  background: var(--color-fill-2);
}

.du-access-packet-h {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 4px 8px;
  color: var(--color-text-2);
  font-size: 12px;
  font-weight: 600;
}

.du-access-packet-body {
  margin: 0;
  max-height: 220px;
  overflow: auto;
  padding: 0 8px 8px;
  color: var(--color-text-1);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}

.is-muted {
  color: var(--color-text-3);
}

.du-gray-check {
  margin-top: 8px;
}

.du-gray-form {
  margin-top: 8px;
}

.du-check-footer {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}

.disabled-btn-wrap {
  display: inline-flex;
}
</style>

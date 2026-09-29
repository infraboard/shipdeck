<template>
  <div v-if="show" class="du-access">
    <div class="du-access-line">
      <a
        v-if="accessUrl"
        class="du-access-url"
        :href="accessUrl"
        target="_blank"
        rel="noopener noreferrer"
      >
        {{ accessUrl }}
      </a>
      <span v-else-if="accessNotApplicable" class="is-muted">无公网入口</span>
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
            @click="runGatewayCheck"
          >
            测试连通
          </a-button>
        </template>
      </PermAction>
    </div>
    <p
      v-if="gatewayCheckResult && !checkVisible"
      class="du-access-check"
      :class="gatewayCheckResult.ok ? 'is-ok' : 'is-bad'"
      role="status"
    >
      {{ gatewayCheckResult.message }}
      <span v-if="gatewayCheckResult.status_code"> · HTTP {{ gatewayCheckResult.status_code }}</span>
      <a-button type="text" size="small" @click="checkVisible = true">查看报文</a-button>
    </p>
    <p v-if="probeHint" class="du-access-note">
      {{ probeHint }}
      <a
        v-if="probeURL"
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
      title="连通测试"
      ok-text="关闭"
      hide-cancel
      unmount-on-close
      width="720px"
      @ok="checkVisible = false"
      @cancel="checkVisible = false"
      @update:visible="(v) => { checkVisible = v }"
    >
      <p class="du-check-target">
        <span class="is-muted">目标</span>
        <span class="du-access-url">{{ gatewayCheckResult?.url || accessUrl }}</span>
      </p>
      <p
        class="du-access-check"
        :class="gatewayChecking ? '' : gatewayCheckResult?.ok ? 'is-ok' : gatewayCheckResult ? 'is-bad' : ''"
        role="status"
      >
        <template v-if="gatewayChecking">正在从网关入口请求…</template>
        <template v-else-if="gatewayCheckResult">
          {{ gatewayCheckResult.message }}
          <span v-if="gatewayCheckResult.status_code"> · HTTP {{ gatewayCheckResult.status_code }}</span>
          <span v-if="gatewayCheckResult.request_text && gatewayCheckResult.latency_ms != null">
            · {{ gatewayCheckResult.latency_ms }}ms
          </span>
        </template>
      </p>
      <p v-if="unit?.lane_id && accessUrl" class="du-access-note">
        只测本单元发布到网关上的这一条路由，不检查同泳道的其它服务。
      </p>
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
    </a-modal>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { useRouter } from 'vue-router'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'

const props = defineProps({
  unit: { type: Object, default: null },
})

const router = useRouter()
const access = computed(() => props.unit?.access || null)
const show = computed(() => Boolean(props.unit && access.value))
const accessUrl = computed(() => access.value?.url || '')
const accessNotApplicable = computed(() => access.value?.blocker === 'not_applicable')
const accessNeedsGateway = computed(
  () => access.value?.blocker === 'gateway_missing' || access.value?.blocker === 'exposure_off',
)
const gatewayChecking = ref(false)
const gatewayCheckResult = ref(null)
const checkVisible = ref(false)
const responsePacketText = computed(() => {
  if (gatewayCheckResult.value?.response_text) return gatewayCheckResult.value.response_text
  if (gatewayChecking.value) return '等待网关返回…'
  if (gatewayCheckResult.value?.message) return gatewayCheckResult.value.message
  return '等待网关返回…'
})
const gatewayCheckBlock = computed(() => {
  if (!access.value) return '还没有访问信息'
  if (accessNotApplicable.value) return '该服务没有经网关的入口'
  if (!accessUrl.value) {
    if (access.value?.blocker === 'gateway_missing') return '环境还没有网关数据面，请先添加网关'
    return '还没有可测试的访问地址'
  }
  return ''
})
const probeURL = computed(() => String(access.value?.probe_url || '').trim())
const probeHint = computed(() => {
  const path = String(access.value?.probe_path || '').trim()
  if (!path || accessNotApplicable.value) return ''
  const source = access.value?.probe_source
  const where = source === 'service' ? '来自服务' : source === 'unit' ? '来自本单元' : '默认'
  const gate = access.value?.probe_enforced
    ? '网关会向节点请求这条路径'
    : '尚未下发到网关，避免没有该接口的节点被摘掉'
  return `探测 ${path}（${where}）。${gate}。`
})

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

const runGatewayCheck = async () => {
  const id = String(props.unit?.id || '').trim()
  if (!id || gatewayCheckBlock.value) return
  gatewayChecking.value = true
  gatewayCheckResult.value = null
  checkVisible.value = true
  try {
    gatewayCheckResult.value = await API.mdeploy.DeployUnitGatewayCheck(id)
  } catch (err) {
    gatewayCheckResult.value = {
      ok: false,
      message: err?.response?.data?.message || err?.message || '连通测试失败',
    }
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
</style>

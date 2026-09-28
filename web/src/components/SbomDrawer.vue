<script setup>
/**
 * SBOM 组件清单抽屉：核对依赖版本，配合 SCA/镜像扫描闭环升级。
 */
import { computed, ref, watch } from 'vue'
import { Message } from '@arco-design/web-vue'
import client from '@/api/client'
import API from '@/api'

const props = defineProps({
  visible: { type: Boolean, default: false },
  evidenceId: { type: String, default: '' },
})
const emit = defineEmits(['update:visible'])

const loading = ref(false)
const rawError = ref('')
const data = ref(null)
const query = ref('')

const drawerVisible = computed({
  get: () => props.visible,
  set: (v) => emit('update:visible', v),
})

const components = computed(() => data.value?.components || [])
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return components.value
  return components.value.filter((c) =>
    `${c.name} ${c.version} ${c.type} ${c.purl}`.toLowerCase().includes(q),
  )
})

watch(
  () => [props.visible, props.evidenceId],
  async ([vis, id]) => {
    if (!vis || !id) return
    await load(id)
  },
)

async function load(id) {
  loading.value = true
  rawError.value = ''
  data.value = null
  query.value = ''
  try {
    const text = await client.get(`/api/devops-server/v1/artifact/evidence/${id}/report`, {
      responseType: 'text',
      transformResponse: [(d) => d],
    })
    const body = typeof text === 'string' ? text : text?.data
    const parsed = parseReport(String(body || ''))
    if (!parsed) {
      rawError.value = '报告中未找到 SBOM 明细（需升级 sbom 插件并注入 environment_id 后重新上报）'
      return
    }
    data.value = {
      tool: parsed.tool || '',
      format: parsed.format || '',
      target_image: parsed.target_image || '',
      component_count: Number(parsed.component_count ?? 0),
      hint: parsed.hint || '',
      components: (parsed.components || []).map((c) => ({
        name: c.name || '',
        version: c.version || '',
        type: c.type || '',
        purl: c.purl || '',
      })),
    }
  } catch (e) {
    rawError.value = e?.message || '加载 SBOM 报告失败'
    Message.error(rawError.value)
  } finally {
    loading.value = false
  }
}

function parseReport(text) {
  const script = text.match(/<script[^>]*id=["']sbom-data["'][^>]*>([\s\S]*?)<\/script>/i)
  if (script?.[1]) {
    try {
      return JSON.parse(script[1].trim())
    } catch {
      return null
    }
  }
  // 兼容仅上传了原始 CycloneDX JSON
  try {
    const j = JSON.parse(text)
    if (j?.components || j?.bomFormat) {
      return {
        format: 'cyclonedx',
        component_count: (j.components || []).length,
        components: (j.components || []).map((c) => ({
          name: c.name,
          version: c.version,
          type: c.type,
          purl: c.purl,
        })),
        hint: '原始 CycloneDX；建议升级 sbom 插件生成产品报告。',
      }
    }
  } catch {
    /* ignore */
  }
  return null
}

function openRaw() {
  if (!props.evidenceId) return
  window.open(API.flow.ArtifactEvidenceReportPath(props.evidenceId), '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <a-drawer
    v-model:visible="drawerVisible"
    :width="820"
    unmount-on-close
    :footer="false"
  >
    <template #title>SBOM · 组件清单</template>
    <a-spin :loading="loading" style="width: 100%">
      <a-alert v-if="rawError" type="warning" :content="rawError" style="margin-bottom: 12px" />
      <template v-else-if="data">
        <p class="hint">{{ data.hint }}</p>
        <div class="meta">
          格式 <code>{{ data.format || '—' }}</code>
          · 组件 <b>{{ data.component_count }}</b>
          <template v-if="data.target_image"> · 镜像 <code>{{ data.target_image }}</code></template>
        </div>
        <div class="toolbar">
          <a-input v-model="query" allow-clear placeholder="筛选组件名 / 版本 / purl" style="width: 280px" />
          <a-button type="text" @click="openRaw">原始报告</a-button>
        </div>
        <a-table
          :data="filtered"
          :pagination="{ pageSize: 20 }"
          row-key="name"
          size="small"
          :bordered="false"
        >
          <template #columns>
            <a-table-column title="名称" data-index="name" :width="220">
              <template #cell="{ record }"><code>{{ record.name }}</code></template>
            </a-table-column>
            <a-table-column title="版本" data-index="version" :width="120">
              <template #cell="{ record }"><code>{{ record.version || '—' }}</code></template>
            </a-table-column>
            <a-table-column title="类型" data-index="type" :width="100" />
            <a-table-column title="PURL" data-index="purl" ellipsis tooltip />
          </template>
        </a-table>
      </template>
    </a-spin>
  </a-drawer>
</template>

<style scoped>
.hint {
  margin: 0 0 8px;
  color: var(--color-text-2);
  font-size: 13px;
}
.meta {
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--color-text-2);
}
.toolbar {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12px;
}
code {
  font-size: 12px;
}
</style>

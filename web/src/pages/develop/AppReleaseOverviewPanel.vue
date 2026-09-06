<template>
  <div class="app-release-overview">
    <div class="release-toolbar">
      <p class="release-hint">
        各环境最新可用制品与质量门状态。可发起发版单按环境路径推进，或为单服务直接创建发布会话。
      </p>
      <a-space>
        <a-button size="small" :loading="loading" @click="reload">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <a-button size="small" :disabled="!applicationId" @click="goCreateSession()">
          <template #icon><icon-launch /></template>
          开会话
        </a-button>
        <a-tooltip :content="startDisabledReason || '创建应用发版单'">
          <a-button
            type="primary"
            size="small"
            :disabled="!!startDisabledReason"
            @click="goCreateRelease"
          >
            <template #icon><icon-plus /></template>
            发起发布
          </a-button>
        </a-tooltip>
      </a-space>
    </div>

    <a-spin :loading="loading" class="release-spin">
      <a-empty v-if="!rows.length && !loading" :description="emptyDesc" />
      <a-table
        v-else
        :columns="columns"
        :data="rows"
        :pagination="false"
        row-key="row_key"
        :table-layout-fixed="true"
      >
        <template #env="{ record }">
          <div class="name-cell">
            <span class="primary-text">{{ record.env_display || record.env_name }}</span>
            <span class="muted-text">{{ record.env_type }} · {{ record.env_name }}</span>
          </div>
        </template>
        <template #service="{ record }">
          <div class="name-cell">
            <span class="primary-text">{{ record.service_display || record.service_name }}</span>
            <span v-if="record.service_display !== record.service_name" class="muted-text">
              {{ record.service_name }}
            </span>
          </div>
        </template>
        <template #artifact="{ record }">
          <div v-if="record.artifact_id" class="name-cell">
            <a class="primary-link" href="javascript:;" @click.prevent="goArtifact(record)">
              {{ record.artifact_tag || shortDigest(record.artifact_digest) }}
            </a>
            <span class="muted-text">{{ shortDigest(record.artifact_digest) }}</span>
          </div>
          <span v-else class="is-muted">无可用制品</span>
        </template>
        <template #gate="{ record }">
          <a-tag
            v-if="record.artifact_id"
            :color="qualityEvalColor(record.gate_result)"
            size="small"
          >
            {{ qualityEvalLabel(record.gate_result) }}
          </a-tag>
          <span v-else class="is-muted">-</span>
        </template>
        <template #unit="{ record }">
          <a
            v-if="record.deploy_unit_id"
            class="primary-link"
            href="javascript:;"
            @click.prevent="goDeployUnit(record)"
          >
            {{ record.deploy_unit_name || '查看单元' }}
          </a>
          <span v-else class="is-muted">未配置</span>
        </template>
        <template #actions="{ record }">
          <a-space :size="4">
            <a-button type="text" size="small" @click="goArtifactsFiltered(record)">
              制品
            </a-button>
            <a-button
              type="text"
              size="small"
              :disabled="!record.service_id || !record.env_id"
              :title="!record.service_id || !record.env_id ? '缺少服务或环境' : ''"
              @click="goCreateSession(record)"
            >
              开会话
            </a-button>
          </a-space>
        </template>
      </a-table>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { IconLaunch, IconPlus, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import {
  loadQualityEvalMap,
  qualityEvalColor,
  qualityEvalLabel,
  shortDigest,
} from '@/utils/artifact'

const props = defineProps({
  applicationId: { type: String, required: true },
  services: { type: Array, default: () => [] },
})

const router = useRouter()
const loading = ref(false)
const rows = ref([])

const columns = [
  { title: '环境', slotName: 'env', width: 180 },
  { title: '服务', slotName: 'service', width: 160 },
  { title: '最新可用制品', slotName: 'artifact' },
  { title: '质量门', slotName: 'gate', width: 100, align: 'center' },
  { title: '部署单元', slotName: 'unit', width: 120 },
  { title: '操作', slotName: 'actions', width: 140, align: 'center' },
]

const emptyDesc = computed(() => {
  if (!(props.services || []).length) return '请先添加服务，再查看发布就绪情况'
  return '暂无可用环境或制品数据'
})

const startDisabledReason = computed(() => {
  if (!(props.services || []).length) return '请先添加服务'
  if (!props.applicationId) return '缺少应用 ID'
  return ''
})

const reload = async () => {
  loading.value = true
  rows.value = []
  try {
    const services = (props.services || []).filter((s) => s?.id)
    if (!services.length) return

    const envResp = await API.cmdb.EnvironmentList({
      page_number: 1,
      page_size: 100,
      status: 'active',
    })
    const envs = (envResp?.items || []).filter((e) => e?.id)
    if (!envs.length) return

    const built = []
    for (const env of envs) {
      for (const svc of services) {
        built.push({
          row_key: `${env.id}:${svc.id}`,
          env_id: env.id,
          env_name: env.name,
          env_display: env.display_name || env.name,
          env_type: env.type || '-',
          service_id: svc.id,
          service_name: svc.name,
          service_display: svc.display_name || svc.name,
          artifact_id: '',
          artifact_tag: '',
          artifact_digest: '',
          gate_result: 'off',
          deploy_unit_id: '',
          deploy_unit_name: '',
        })
      }
    }

    // 并行拉各环境制品（按应用过滤），再按 service 取最新一条
    await Promise.all(
      envs.map(async (env) => {
        try {
          const artResp = await API.flow.ArtifactList({
            application_id: props.applicationId,
            environment_id: env.id,
            status: 'available',
            page_number: 1,
            page_size: 100,
          })
          const items = artResp?.items || []
          const byService = {}
          for (const a of items) {
            const sid = a.service_id
            if (!sid) continue
            if (!byService[sid]) byService[sid] = a
          }
          const ids = Object.values(byService).map((a) => a.id)
          const qmap = await loadQualityEvalMap(ids, env.id)
          for (const row of built) {
            if (row.env_id !== env.id) continue
            const art = byService[row.service_id]
            if (!art) continue
            row.artifact_id = art.id
            row.artifact_tag = art.tag || ''
            row.artifact_digest = art.digest || ''
            row.gate_result = qmap[art.id]?.result || 'off'
          }
        } catch {
          /* 单环境失败不阻断 */
        }
      }),
    )

    // 部署单元（按应用）
    try {
      const unitResp = await API.mdeploy.DeployUnitList({
        app_id: props.applicationId,
        page_number: 1,
        page_size: 200,
      })
      const units = unitResp?.items || []
      for (const row of built) {
        const hit = units.find(
          (u) => u.service_id === row.service_id && u.environment_id === row.env_id,
        )
        if (hit) {
          row.deploy_unit_id = hit.id
          row.deploy_unit_name = hit.name || hit.display_name || hit.id.slice(0, 8)
        }
      }
    } catch {
      /* optional */
    }

    rows.value = built
  } finally {
    loading.value = false
  }
}

const goArtifact = (record) => {
  router.push({ name: 'AppArtifactDetail', params: { id: record.artifact_id } })
}

const goArtifactsFiltered = (record) => {
  router.push({
    name: 'AppArtifactList',
    query: {
      application_id: props.applicationId,
      service_id: record.service_id,
      environment_id: record.env_id,
    },
  })
}

const goDeployUnit = (record) => {
  router.push({ name: 'DeployUnitDetail', params: { id: record.deploy_unit_id } })
}

const goCreateSession = (record) => {
  const q = {}
  if (record?.service_id) q.service_id = record.service_id
  if (record?.env_id) q.environment_id = record.env_id
  if (props.applicationId) q.app_id = props.applicationId
  router.push({ name: 'ReleaseSessionCreate', query: q })
}

const goCreateRelease = () => {
  router.push({
    name: 'ApplicationReleaseCreate',
    query: props.applicationId ? { application_id: props.applicationId } : undefined,
  })
}

watch(
  () => [props.applicationId, (props.services || []).map((s) => s.id).join(',')],
  () => {
    reload()
  },
  { immediate: true },
)
</script>

<style scoped>
.app-release-overview {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.release-toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}
.release-hint {
  margin: 0;
  flex: 1;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.release-spin {
  width: 100%;
}
.name-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.primary-text {
  color: var(--color-text-1);
}
.muted-text,
.is-muted {
  font-size: 12px;
  color: var(--color-text-3);
}
.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.primary-link:hover {
  text-decoration: underline;
}
</style>

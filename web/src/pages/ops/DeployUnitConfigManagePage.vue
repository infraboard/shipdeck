<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <template v-if="unit">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">配置管理</h1>
              <a-tag
                size="medium"
                :color="configReleaseStatusColor(configMeta?.release_status || 'draft')"
              >
                {{ configReleaseStatusLabel(configMeta?.release_status || 'draft') }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ unit.name }} · 期望 release #{{ configMeta?.current_release_no || 0 }} · 线上 release
              #{{ configMeta?.live_release_no || 0 }}。发布配置只升期望版本，进容器还要去发版。
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button :loading="configLoading" @click="loadConfig">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <a-tooltip v-if="configDrift && createReleaseBlockReason" :content="createReleaseBlockReason">
              <span class="disabled-btn-wrap">
                <a-button type="outline" disabled>去发版</a-button>
              </span>
            </a-tooltip>
            <a-button v-else-if="configDrift" type="outline" @click="goCreateRelease">去发版</a-button>
            <a-button
              type="primary"
              :loading="publishing"
              :disabled="!attachmentRows.length"
              @click="handlePublish"
            >
              发布配置
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="form-card page-panel">
            <a-spin :loading="configLoading" style="width: 100%">
              <template v-if="attachmentRows.length">
                <div class="block-title-row">
                  <h3 class="section-title">已关联配置块</h3>
                  <a-space>
                    <DeployUnitConfigSetupActions
                      :unit-id="unit.id"
                      :environment-id="unit.environment_id"
                      :attached-block-ids="attachedBlockIds"
                      :attachment-count="attachments.length"
                      @attached="loadConfig"
                    />
                  </a-space>
                </div>
                <a-table
                  :columns="attachmentColumns"
                  :data="attachmentRows"
                  :pagination="false"
                  row-key="id"
                >
                  <template #name="{ record }">
                    <a
                      class="primary-link"
                      href="javascript:;"
                      @click.prevent="goBlockDetail(record)"
                    >
                      {{
                        record.block_display_name ||
                        record.block_name ||
                        record.config_block_id
                      }}
                    </a>
                  </template>
                  <template #kind="{ record }">
                    <a-tag size="small">{{ configBlockKindLabel(record.block_kind) }}</a-tag>
                  </template>
                  <template #visibility="{ record }">
                    <a-tag
                      size="small"
                      :color="record.block_visibility === 'public' ? 'arcoblue' : 'orangered'"
                    >
                      {{ configBlockVisibilityLabel(record.block_visibility) }}
                    </a-tag>
                  </template>
                  <template #mount_path="{ record }">
                    <div class="mount-cell">
                      <template v-if="record.block_is_multi_file">
                        <a-tag size="small" color="arcoblue">
                          {{ record.block_file_entry_count }} 个文件
                        </a-tag>
                        <a-tooltip position="top">
                          <template #content>
                            <div
                              v-for="(path, idx) in record.block_file_entry_paths"
                              :key="path || idx"
                              class="mount-path-tip-line"
                            >
                              {{ path }}
                            </div>
                          </template>
                          <code class="mount-path-summary">
                            {{ record.block_file_entry_paths[0] || '-' }}
                            <span v-if="record.block_file_entry_count > 1"> …</span>
                          </code>
                        </a-tooltip>
                      </template>
                      <template v-else>
                        <code>{{ record.mount_path || '-' }}</code>
                        <a-tag
                          v-if="isMountPathFollower(record)"
                          size="small"
                          color="arcoblue"
                        >
                          同路径
                        </a-tag>
                        <a-tag
                          v-if="isRecordMountPathStale(record)"
                          size="small"
                          color="orangered"
                        >
                          与块默认不一致
                        </a-tag>
                        <div
                          v-if="isRecordMountPathStale(record)"
                          class="pin-hint"
                        >
                          块默认 {{ record.block_default_mount_path }}
                        </div>
                      </template>
                    </div>
                  </template>
                  <template #mount_merge="{ record }">
                    <template v-if="isMountPathFollower(record)">
                      <a-select
                        :model-value="effectiveMountMergeMode(record)"
                        size="small"
                        style="width: 108px"
                        @change="(v) => onMountMergeModeChange(record, v)"
                      >
                        <a-option
                          v-for="opt in mountMergeOptionsFor(record)"
                          :key="opt.value"
                          :value="opt.value"
                          :label="opt.label"
                        />
                      </a-select>
                      <div
                        v-if="effectiveMountMergeMode(record) === 'overwrite'"
                        class="pin-hint is-warn"
                      >
                        将覆盖先序块内容
                      </div>
                    </template>
                    <span v-else class="is-muted">—</span>
                  </template>
                  <template #pin="{ record }">
                    <div class="pin-cell">
                      <span>{{ formatConfigBlockPinRevision(record.pin_revision) }}</span>
                      <a-tag
                        v-if="isConfigBlockPinStale(record.pin_revision, record.block_revision)"
                        size="small"
                        color="orangered"
                      >
                        有新版
                      </a-tag>
                      <div
                        v-if="formatConfigBlockPinRevisionHint(record.pin_revision, record.block_revision)"
                        class="pin-hint"
                      >
                        {{ formatConfigBlockPinRevisionHint(record.pin_revision, record.block_revision) }}
                      </div>
                    </div>
                  </template>
                  <template #enabled="{ record }">
                    <a-tag size="small" :color="record.enabled ? 'green' : 'gray'">
                      {{ record.enabled ? '启用' : '停用' }}
                    </a-tag>
                  </template>
                  <template #ops="{ record }">
                    <a-space :size="4" wrap>
                      <a-button
                        v-if="isConfigBlockPinStale(record.pin_revision, record.block_revision)"
                        type="text"
                        size="small"
                        @click="upgradeAttachmentPin(record)"
                      >
                        升级到最新
                      </a-button>
                      <a-button
                        v-if="!record.block_is_multi_file && isRecordMountPathStale(record)"
                        type="text"
                        size="small"
                        @click="syncAttachmentMountPath(record)"
                      >
                        同步路径
                      </a-button>
                      <a-button
                        type="text"
                        status="danger"
                        size="small"
                        @click="detachAttachment(record)"
                      >
                        解除
                      </a-button>
                    </a-space>
                  </template>
                </a-table>

                <div class="block-title-row" style="margin-top: 24px">
                  <h3 class="section-title">发布历史</h3>
                  <a-space>
                    <a-button :disabled="!canOpenReleaseDiff" @click="openReleaseDiff">
                      版本对比
                    </a-button>
                    <a-button :loading="releasesLoading" @click="loadReleases">
                      <template #icon><icon-refresh /></template>
                      刷新
                    </a-button>
                  </a-space>
                </div>
                <a-table
                  v-if="releases.length"
                  :columns="releaseColumns"
                  :data="releases"
                  :pagination="false"
                  :row-selection="releaseRowSelection"
                  row-key="id"
                >
                  <template #release_no="{ record }">
                    <a
                      class="primary-link"
                      href="javascript:;"
                      @click.prevent="openReleasePreview(record)"
                    >
                      #{{ record.release_no }}
                    </a>
                  </template>
                  <template #source="{ record }">
                    {{ configReleaseSourceLabel(record.source) }}
                  </template>
                  <template #rollout="{ record }">
                    <a-tag
                      size="small"
                      :color="configRolloutStatusColor(record.rollout_status)"
                    >
                      {{ configRolloutStatusLabel(record.rollout_status) }}
                    </a-tag>
                  </template>
                  <template #create_at="{ record }">
                    <span class="time-cell">{{ formatConfigTime(record.create_at) }}</span>
                  </template>
                  <template #ops="{ record }">
                    <a-space>
                      <a-button type="text" @click="openReleasePreview(record)">配置预览</a-button>
                      <a-button
                        v-if="hasPreviousConfigRelease(releases, record)"
                        type="text"
                        @click="openReleaseDiffWithPrev(record)"
                      >
                        对比上版
                      </a-button>
                      <a-button
                        v-if="record.release_no !== configMeta?.current_release_no"
                        type="text"
                        status="warning"
                        @click="confirmRollbackRelease(record)"
                      >
                        回滚到此版
                      </a-button>
                      <span v-else class="is-muted">当前期望</span>
                    </a-space>
                  </template>
                </a-table>
                <a-empty v-else description="暂无发布记录；发布配置后生成" />
              </template>

              <a-empty
                v-else
                description="尚未关联配置，部署将不注入额外 env/文件"
              >
                <a-space wrap>
                  <DeployUnitConfigSetupActions
                    :unit-id="unit.id"
                    :environment-id="unit.environment_id"
                    @attached="loadConfig"
                  />
                </a-space>
              </a-empty>
            </a-spin>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="部署单元不存在或已删除" />
    </a-spin>

    <ConfigReleasePreviewModal
      v-model:visible="releasePreviewVisible"
      :deploy-unit-id="unit?.id || ''"
      :release="releasePreviewRecord"
    />
    <ConfigReleaseDiffModal
      v-model:visible="releaseDiffVisible"
      :deploy-unit-id="unit?.id || ''"
      :releases="releaseDiffRecords"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ConfigReleaseDiffModal from '@/components/ConfigReleaseDiffModal.vue'
import ConfigReleasePreviewModal from '@/components/ConfigReleasePreviewModal.vue'
import DeployUnitConfigSetupActions from '@/components/DeployUnitConfigSetupActions.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  configBlockKindLabel,
  configBlockVisibilityLabel,
  configMountMergeModeLabel,
  configReleaseSourceLabel,
  configReleaseStatusColor,
  configReleaseStatusLabel,
  configRolloutStatusColor,
  configRolloutStatusLabel,
  defaultMountMergeMode,
  effectiveMountMergeMode,
  ensureDeployConfigCatalog,
  formatConfigBlockPinRevision,
  formatConfigBlockPinRevisionHint,
  formatConfigBlockRevision,
  formatConfigTime,
  isAttachmentMountPathStale,
  isConfigBlockPinStale,
  isMergeableConfigFileFormat,
  resolveConfigBlockFileEntries,
} from '@/utils/deployConfig'
import {
  hasPreviousConfigRelease,
  resolveConfigReleaseDiffPair,
} from '@/utils/configReleaseDiff'

const route = useRoute()
const router = useRouter()
const unitId = computed(() => String(route.params.id || ''))
const goBack = useFootprintBack({
  name: 'DeployUnitDetail',
  params: { id: unitId.value },
  query: { tab: 'config' },
}).goBack

const configDrift = computed(() => {
  const cur = Number(configMeta.value?.current_release_no || 0)
  const live = Number(configMeta.value?.live_release_no || 0)
  return cur !== live
})

const createReleaseBlockReason = computed(() => {
  const u = unit.value
  if (!u?.app_id && !u?.service_id) return '缺少应用或服务，无法开出发版单'
  return ''
})

const goCreateRelease = () => {
  const u = unit.value
  if (!u || createReleaseBlockReason.value) return
  const query = {}
  if (u.app_id) query.application_id = u.app_id
  if (u.service_id) query.service_id = u.service_id
  router.push({ name: 'ApplicationReleaseCreate', query })
}

const loading = ref(false)
const unit = ref(null)
const configLoading = ref(false)
const publishing = ref(false)
const configMeta = ref(null)
const attachments = ref([])
const blockMap = ref({})
const releases = ref([])
const releasesLoading = ref(false)

const attachedBlockIds = computed(() =>
  (attachments.value || []).map((a) => a.config_block_id).filter(Boolean),
)

const attachmentRows = computed(() =>
  (attachments.value || []).map((a) => {
    const block = blockMap.value[a.config_block_id] || {}
    const fileEntries = resolveConfigBlockFileEntries(block)
    const fileEntryPaths = fileEntries.map((e) => e.mount_path).filter(Boolean)
    return {
      ...a,
      block_name: block.name,
      block_display_name: block.display_name,
      block_kind: block.kind,
      block_visibility: block.visibility,
      block_revision: block.revision,
      block_default_mount_path: block.default_mount_path,
      block_file_format: block.file_format,
      block_file_entry_count: fileEntries.length,
      block_file_entry_paths: fileEntryPaths,
      block_is_multi_file: fileEntries.length > 1,
    }
  }),
)

const isRecordMountPathStale = (record) =>
  isAttachmentMountPathStale(
    record.mount_path,
    record.block_default_mount_path,
    record.block_kind,
    record.block_file_entry_count,
  )

const isMountPathFollower = (record) => {
  if (record.block_kind !== 'file' || !record.enabled || !record.mount_path) return false
  const same = attachmentRows.value.filter(
    (r) => r.enabled && r.block_kind === 'file' && r.mount_path === record.mount_path,
  )
  if (same.length <= 1) return false
  const sorted = [...same].sort(
    (a, b) =>
      (a.sort_order ?? 0) - (b.sort_order ?? 0) || String(a.id).localeCompare(String(b.id)),
  )
  return sorted[0].id !== record.id
}

const mountMergeOptionsFor = (record) => {
  const opts = []
  if (isMergeableConfigFileFormat(record.block_file_format)) {
    opts.push({ value: 'merge', label: configMountMergeModeLabel('merge') || '合并' })
  }
  opts.push({ value: 'overwrite', label: configMountMergeModeLabel('overwrite') || '覆盖' })
  return opts
}

const onMountMergeModeChange = (record, mode) => {
  const name = record.block_display_name || record.block_name || record.config_block_id
  const apply = async () => {
    try {
      await API.mdeploy.UpdateAttachment(record.id, { mount_merge_mode: mode })
      Message.success('已更新合并策略')
      await loadConfig()
    } catch (e) {
      Message.error(e?.message || '更新失败')
    }
  }
  if (mode === 'overwrite') {
    Modal.confirm({
      title: '确认覆盖同路径配置',
      content: `「${name}」在路径 ${record.mount_path} 上将完全覆盖先序块写入的内容，先序配置将不再出现在最终文件里。请确认不会误覆盖重要配置。`,
      okText: '确认覆盖',
      okButtonProps: { status: 'danger' },
      onOk: apply,
    })
    return
  }
  apply()
}

const attachmentColumns = [
  { title: '名称', slotName: 'name', width: 180, ellipsis: true },
  { title: '类型', slotName: 'kind', width: 90 },
  { title: '来源', slotName: 'visibility', width: 90 },
  { title: '钉住', slotName: 'pin', width: 120 },
  { title: '挂载路径', slotName: 'mount_path', width: 200 },
  { title: '同路径策略', slotName: 'mount_merge', width: 130 },
  { title: '顺序', dataIndex: 'sort_order', width: 70 },
  { title: '启用', slotName: 'enabled', width: 80 },
  { title: '操作', slotName: 'ops', width: 200, align: 'center' },
]

const releaseColumns = [
  { title: 'Release', slotName: 'release_no', width: 90 },
  { title: '来源', slotName: 'source', width: 90 },
  { title: '上线态', slotName: 'rollout', width: 130 },
  { title: '备注', dataIndex: 'remark', ellipsis: true, tooltip: true },
  { title: '时间', slotName: 'create_at', width: 168 },
  { title: '操作', slotName: 'ops', width: 280, align: 'center' },
]

const loadUnit = async () => {
  loading.value = true
  try {
    unit.value = await API.mdeploy.DeployUnitDetail(unitId.value)
  } catch {
    unit.value = null
  } finally {
    loading.value = false
  }
}

const loadConfig = async () => {
  if (!unit.value) return
  configLoading.value = true
  try {
    const meta = await API.mdeploy.DescribeDeployConfigByUnit({ deploy_unit_id: unit.value.id })
    const [atts, avail] = await Promise.all([
      API.mdeploy.AttachmentList({
        deploy_unit_id: unit.value.id,
        page_size: 200,
        page_number: 1,
      }).catch(() => ({ items: [] })),
      API.mdeploy.ConfigBlocksAvailable({
        deploy_unit_id: unit.value.id,
        page_size: 200,
        page_number: 1,
      }).catch(() => ({ items: [] })),
    ])
    configMeta.value = meta || {
      release_status: 'draft',
      current_release_no: 0,
      live_release_no: 0,
    }
    attachments.value = atts?.items || []
    const map = {}
    for (const b of avail?.items || []) {
      map[b.id] = b
    }
    const missing = (attachments.value || [])
      .map((a) => a.config_block_id)
      .filter((id) => id && !map[id])
    if (missing.length) {
      const details = await Promise.all(
        missing.map((id) => API.mdeploy.ConfigBlockDetail(id).catch(() => null)),
      )
      details.filter(Boolean).forEach((b) => {
        map[b.id] = b
      })
    }
    blockMap.value = map
    await loadReleases()
  } catch (e) {
    Message.error(e?.message || '加载配置失败')
  } finally {
    configLoading.value = false
  }
}

const loadReleases = async () => {
  if (!unit.value) return
  releasesLoading.value = true
  try {
    const resp = await API.mdeploy.ConfigReleaseList({
      deploy_unit_id: unit.value.id,
      page_size: 50,
      page_number: 1,
    })
    releases.value = resp?.items || []
    selectedReleaseKeys.value = []
  } catch {
    releases.value = []
    selectedReleaseKeys.value = []
  } finally {
    releasesLoading.value = false
  }
}

const stalePinRows = computed(() =>
  attachmentRows.value.filter((r) => isConfigBlockPinStale(r.pin_revision, r.block_revision)),
)

const staleMountRows = computed(() =>
  attachmentRows.value.filter((r) => isRecordMountPathStale(r)),
)

const overwriteMountRows = computed(() =>
  attachmentRows.value.filter(
    (r) => isMountPathFollower(r) && effectiveMountMergeMode(r) === 'overwrite',
  ),
)

const buildAttachmentUpgradePayload = (record) => {
  const payload = { clear_pin: true }
  const mountPath = String(record.block_default_mount_path || '').trim()
  if (record.block_kind === 'file' && mountPath) {
    payload.mount_path = mountPath
  }
  return payload
}

const upgradeAttachmentPin = (record) => {
  const name = record.block_display_name || record.block_name || record.config_block_id
  const target = formatConfigBlockRevision(record.block_revision)
  const mountHint =
    isRecordMountPathStale(record)
      ? `，挂载路径将同步为 ${record.block_default_mount_path}`
      : ''
  Modal.confirm({
    title: '升级到最新版本',
    content: `「${name}」当前钉在 ${formatConfigBlockPinRevision(record.pin_revision)}，将改为跟随块头 ${target}${mountHint}。下次发布时会固化为此版本。`,
    onOk: async () => {
      try {
        await API.mdeploy.UpdateAttachment(record.id, buildAttachmentUpgradePayload(record))
        Message.success(`已跟随 ${target}`)
        await loadConfig()
      } catch (e) {
        Message.error(e?.message || '升级失败')
      }
    },
  })
}

const syncAttachmentMountPath = (record) => {
  if (record.block_is_multi_file) {
    Message.info('多文件配置块的路径由块内各文件定义，请在配置块编辑页修改')
    return
  }
  const name = record.block_display_name || record.block_name || record.config_block_id
  const target = String(record.block_default_mount_path || '').trim()
  if (!target) {
    Message.warning('配置块未设置默认挂载路径')
    return
  }
  const dup = attachmentRows.value.some(
    (r) =>
      r.id !== record.id &&
      r.enabled &&
      r.block_kind === 'file' &&
      r.mount_path === target,
  )
  const mergeHint = dup
    ? isMergeableConfigFileFormat(record.block_file_format)
      ? `；与同路径块将按「${configMountMergeModeLabel('merge') || '合并'}」策略处理`
      : `；与同路径块将需使用「覆盖」策略`
    : ''
  Modal.confirm({
    title: '同步挂载路径',
    content: `将「${name}」的挂载路径从 ${record.mount_path} 更新为块默认路径 ${target}${mergeHint}。`,
    onOk: async () => {
      try {
        const payload = { mount_path: target }
        const dup = attachmentRows.value.some(
          (r) =>
            r.id !== record.id &&
            r.enabled &&
            r.block_kind === 'file' &&
            r.mount_path === target,
        )
        if (dup) {
          payload.mount_merge_mode = defaultMountMergeMode(record.block_file_format)
        }
        await API.mdeploy.UpdateAttachment(record.id, payload)
        Message.success('挂载路径已同步')
        await loadConfig()
      } catch (e) {
        Message.error(e?.message || '同步失败')
      }
    },
  })
}

const detachAttachment = (record) => {
  Modal.confirm({
    title: '解除关联',
    content: `确定解除「${record.block_display_name || record.block_name || record.config_block_id}」？不会删除配置块本身。`,
    onOk: async () => {
      try {
        await API.mdeploy.DeleteAttachment(record.id)
        Message.success('已解除')
        await loadConfig()
      } catch (e) {
        Message.error(e?.message || '解除失败')
      }
    },
  })
}

const goBlockDetail = (record) => {
  router.push({ name: 'ConfigBlockDetail', params: { id: record.config_block_id } })
}

const releasePreviewVisible = ref(false)
const releasePreviewRecord = ref(null)
const openReleasePreview = (record) => {
  releasePreviewRecord.value = record
  releasePreviewVisible.value = true
}

const selectedReleaseKeys = ref([])
const releaseRowSelection = reactive({
  type: 'checkbox',
  showCheckedAll: false,
  selectedRowKeys: selectedReleaseKeys,
  onChange: (keys) => {
    if (keys.length > 2) {
      Message.warning('请选择恰好 2 个版本进行对比')
      selectedReleaseKeys.value = keys.slice(-2)
      return
    }
    selectedReleaseKeys.value = keys
  },
})

const releaseDiffVisible = ref(false)
const releaseDiffPair = ref([])

const canOpenReleaseDiff = computed(() =>
  Boolean(
    resolveConfigReleaseDiffPair(releases.value, { selected: selectedReleaseKeys.value }),
  ),
)

const releaseDiffRecords = computed(() => releaseDiffPair.value)

const openReleaseDiff = () => {
  const pair = resolveConfigReleaseDiffPair(releases.value, {
    selected: selectedReleaseKeys.value,
  })
  if (!pair) {
    if (selectedReleaseKeys.value.length === 1) {
      Message.warning('当前版本无上一版可对比')
    } else {
      Message.warning('请选择 1 或 2 个版本进行对比')
    }
    return
  }
  releaseDiffPair.value = pair
  releaseDiffVisible.value = true
}

const openReleaseDiffWithPrev = (record) => {
  const pair = resolveConfigReleaseDiffPair(releases.value, { focus: record })
  if (!pair) {
    Message.warning('已是首个版本，无上一版可对比')
    return
  }
  releaseDiffPair.value = pair
  releaseDiffVisible.value = true
}

watch(releaseDiffVisible, (visible) => {
  if (!visible) releaseDiffPair.value = []
})

const confirmRollbackRelease = (record) => {
  Modal.confirm({
    title: '回滚单元配置',
    content: `将期望组合回滚到 release #${record.release_no}。不会自动改线上态，需再次部署后 live 才会追上。`,
    onOk: async () => {
      try {
        await API.mdeploy.RollbackUnitConfig({
          deploy_unit_id: unit.value.id,
          to_release_no: record.release_no,
        })
        Message.success('已回滚期望配置')
        await loadConfig()
      } catch (e) {
        Message.error(e?.message || '回滚失败')
      }
    },
  })
}

const handlePublish = async () => {
  if (!unit.value) return
  const stalePins = stalePinRows.value
  const staleMounts = staleMountRows.value
  const overwriteMounts = overwriteMountRows.value
  if (stalePins.length || staleMounts.length || overwriteMounts.length) {
    const parts = []
    if (stalePins.length) {
      const names = stalePins
        .map((r) => r.block_display_name || r.block_name || r.config_block_id)
        .join('、')
      parts.push(`「${names}」仍钉在旧版，发布将使用旧内容`)
    }
    if (staleMounts.length) {
      const names = staleMounts
        .map((r) => r.block_display_name || r.block_name || r.config_block_id)
        .join('、')
      parts.push(`「${names}」挂载路径与块默认不一致`)
    }
    if (overwriteMounts.length) {
      const names = overwriteMounts
        .map((r) => `${r.block_display_name || r.block_name}@${r.mount_path}`)
        .join('、')
      parts.push(`「${names}」将覆盖同路径先序配置`)
    }
    Modal.confirm({
      title: '发布前请确认',
      content: `${parts.join('；')}。确认无误后继续发布。`,
      okText: '继续发布',
      cancelText: '取消',
      onOk: () => doPublish(),
    })
    return
  }
  await doPublish()
}

const doPublish = async () => {
  if (!unit.value) return
  publishing.value = true
  try {
    await API.mdeploy.PublishConfig({ deploy_unit_id: unit.value.id })
    Message.success('配置已升为期望版本，尚未进容器')
    await loadConfig()
  } catch (e) {
    Message.error(e?.message || '发布失败')
  } finally {
    publishing.value = false
  }
}

onMounted(async () => {
  await ensureDeployConfigCatalog()
  await loadUnit()
  if (unit.value) await loadConfig()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.block-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.primary-link {
  color: rgb(var(--primary-6));
}
.time-cell {
  white-space: nowrap;
}
.is-muted {
  color: var(--color-text-3);
}
.pin-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}
.pin-cell > span:first-child {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.pin-hint {
  font-size: 12px;
  color: var(--color-text-3);
}
.mount-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}
.mount-cell code {
  font-size: 12px;
}
.mount-path-summary {
  cursor: help;
}
.mount-path-tip-line {
  font-size: 12px;
  line-height: 1.5;
}
.pin-hint.is-warn {
  color: rgb(var(--warning-6));
}
.disabled-btn-wrap {
  display: inline-flex;
}
</style>

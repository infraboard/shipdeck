<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.display_name || detail.name }}</h1>
              <a-tag size="medium" :color="configBlockStatusColor(detail.status)">
                {{ configBlockStatusLabel(detail.status) }}
              </a-tag>
              <a-tag size="medium" color="cyan">{{ configBlockKindLabel(detail.kind) }}</a-tag>
              <a-tag size="medium">{{ configBlockVisibilityLabel(detail.visibility) }}</a-tag>
              <a-tag size="medium">{{ formatConfigBlockRevision(detail.revision) }}</a-tag>
            </div>
            <p class="detail-hero-desc">{{ detail.description || '配置块详情与版本历史' }}</p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mdeploy.deploy:write">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="配置概览"
                    subtitle="内容保存即升版；关联部署单元发布后才会进入运行期望"
                  >
                    <template #actions>
                      <a-button :loading="loading" @click="loadDetail">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="当前版本"
                        :value="formatConfigBlockRevision(detail.revision)"
                        highlight
                        mono
                      >
                        <template #icon><icon-bookmark /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="类型"
                        :value="configBlockKindLabel(detail.kind)"
                      >
                        <template #icon><icon-code-block /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="共享"
                        :value="
                          detail.visibility === 'public'
                            ? configBlockShareScopeLabel(detail.share_scope)
                            : configBlockVisibilityLabel(detail.visibility)
                        "
                      >
                        <template #icon><icon-apps /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="状态">
                        <a-tag size="small" :color="configBlockStatusColor(detail.status)">
                          {{ configBlockStatusLabel(detail.status) }}
                        </a-tag>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">显示名</div>
                          <div class="detail-field-value">{{ detail.display_name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">类型</div>
                          <div class="detail-field-value">{{ configBlockKindLabel(detail.kind) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">可见性</div>
                          <div class="detail-field-value">
                            {{ configBlockVisibilityLabel(detail.visibility) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">环境 ID</div>
                          <div class="detail-field-value"><code>{{ detail.environment_id }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">当前版本</div>
                          <div class="detail-field-value">{{ formatConfigBlockRevision(detail.revision) }}</div>
                        </div>
                        <div v-if="detail.visibility === 'public'" class="detail-field">
                          <div class="detail-field-label">共享范围</div>
                          <div class="detail-field-value">
                            {{ configBlockShareScopeLabel(detail.share_scope) }}
                          </div>
                        </div>
                        <div v-if="detail.visibility === 'public'" class="detail-field">
                          <div class="detail-field-label">写入模式</div>
                          <div class="detail-field-value">
                            {{ configBlockWriteModeLabel(detail.write_mode) }}
                          </div>
                        </div>
                        <div v-if="detail.visibility === 'private'" class="detail-field">
                          <div class="detail-field-label">归属单元</div>
                          <div class="detail-field-value">
                            <code>{{ detail.owner_deploy_unit_id || '-' }}</code>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                        </div>
                      </div>
                    </section>

                    <section v-if="detail.kind === 'env'" class="detail-block">
                      <h3 class="detail-block-title">环境变量</h3>
                      <a-table
                        v-if="(detail.env_entries || []).length"
                        :columns="envColumns"
                        :data="detail.env_entries"
                        :pagination="false"
                        row-key="key"
                        size="small"
                      >
                        <template #value_mode="{ record }">
                          {{ configValueModeLabel(record.value_mode) }}
                        </template>
                        <template #remark="{ record }">
                          <span :class="{ 'is-muted': !record.remark }">
                            {{ record.remark || '-' }}
                          </span>
                        </template>
                        <template #value="{ record }">
                          <template v-if="record.value_mode === 'secret'">
                            <code>{{ record.secret_name }}</code>
                          </template>
                          <template v-else>
                            {{ record.value || '-' }}
                          </template>
                        </template>
                        <template #enabled="{ record }">
                          <a-tag size="small" :color="record.enabled !== false ? 'green' : 'gray'">
                            {{ record.enabled !== false ? '启用' : '停用' }}
                          </a-tag>
                        </template>
                      </a-table>
                      <a-empty v-else description="暂无环境变量" />
                    </section>

                    <section v-else class="detail-block">
                      <h3 class="detail-block-title">
                        文件内容
                        <a-tag size="small" style="margin-left: 8px">
                          {{ configFileFormatLabel(detail.file_format) }}
                        </a-tag>
                        <a-tag v-if="fileEntries.length > 1" size="small" color="arcoblue">
                          {{ fileEntries.length }} 个文件
                        </a-tag>
                      </h3>

                      <template v-if="fileEntries.length > 1">
                        <a-collapse
                          :bordered="false"
                          expand-icon-position="right"
                          class="file-entries-collapse"
                        >
                          <a-collapse-item
                            v-for="(entry, index) in fileEntries"
                            :key="entry.mount_path || index"
                            :name="String(index)"
                          >
                            <template #header>
                              <div class="file-entry-collapse-header">
                                <span class="file-entry-index">{{ index + 1 }}</span>
                                <div class="file-entry-header-main">
                                  <span class="file-entry-name">{{ fileEntryTabTitle(entry, index) }}</span>
                                  <code class="file-entry-path">{{ entry.mount_path || '-' }}</code>
                                </div>
                              </div>
                            </template>
                            <div class="detail-fields file-meta-fields">
                              <div class="detail-field">
                                <div class="detail-field-label">文件权限</div>
                                <div class="detail-field-value">
                                  <code>{{ entry.file_mode || '0644' }}</code>
                                </div>
                              </div>
                            </div>
                            <div class="file-viewer-shell">
                              <ConfigFileCodeViewer
                                v-if="entry.content"
                                :content="entry.content"
                                :format="detail.file_format || 'text'"
                                :max-height="480"
                                :min-height="160"
                              />
                              <div v-else class="file-empty">（空）</div>
                            </div>
                          </a-collapse-item>
                        </a-collapse>
                      </template>

                      <template v-else>
                        <div class="detail-fields file-meta-fields">
                          <div class="detail-field">
                            <div class="detail-field-label">挂载路径</div>
                            <div class="detail-field-value">
                              <code>{{ fileEntries[0]?.mount_path || detail.default_mount_path || '-' }}</code>
                            </div>
                          </div>
                          <div class="detail-field">
                            <div class="detail-field-label">文件权限</div>
                            <div class="detail-field-value">
                              <code>{{ fileEntries[0]?.file_mode || detail.file_mode || '0644' }}</code>
                            </div>
                          </div>
                        </div>
                        <div class="file-viewer-shell">
                          <ConfigFileCodeViewer
                            v-if="fileEntries[0]?.content || detail.file_content"
                            :content="fileEntries[0]?.content || detail.file_content"
                            :format="detail.file_format || 'text'"
                            :max-height="480"
                            :min-height="160"
                          />
                          <div v-else class="file-empty">（空）</div>
                        </div>
                      </template>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="versions" title="版本历史">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="版本历史"
                    subtitle="每次保存内容都会产生新版本；可查看、对比并回滚到历史修订"
                  >
                    <template #actions>
                      <a-button :loading="revisionsLoading" @click="loadRevisions">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="历史版本" :value="revisions.length" highlight>
                        <template #icon><icon-history /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip
                        label="当前"
                        :value="formatConfigBlockRevision(detail.revision)"
                        mono
                      >
                        <template #icon><icon-bookmark /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="类型" :value="configBlockKindLabel(detail.kind)">
                        <template #icon><icon-code-block /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="提示">
                        <span class="is-muted">回滚会生成新版本，不会删除历史</span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>
                  <a-spin :loading="revisionsLoading" style="width: 100%">
                    <a-table
                      v-if="revisions.length"
                      :columns="revisionColumns"
                      :data="revisions"
                      :pagination="false"
                      row-key="revision"
                      size="small"
                    >
                      <template #revision="{ record }">
                        <div class="revision-cell" :title="configBlockRevisionTooltip(record)">
                          <span class="revision-no">{{ formatConfigBlockRevision(record.revision) }}</span>
                          <a-tag
                            v-if="record.revision === detail.revision"
                            size="small"
                            color="green"
                          >
                            当前
                          </a-tag>
                        </div>
                      </template>
                      <template #create_at="{ record }">
                        {{ formatConfigTime(record.create_at) }}
                      </template>
                      <template #summary="{ record }">
                        {{ record.change_summary || '-' }}
                      </template>
                      <template #ops="{ record }">
                        <a-space :size="4" wrap>
                          <a-button type="text" size="small" @click="openRevisionView(record)">
                            查看
                          </a-button>
                          <a-button
                            v-if="getPrevRevision(record.revision)"
                            type="text"
                            size="small"
                            @click="openRevisionDiff(record)"
                          >
                            对比
                          </a-button>
                          <a-button type="text" size="small" @click="showRefs(record)">
                            引用
                          </a-button>
                          <a-button
                            v-if="record.revision !== detail.revision"
                            type="text"
                            size="small"
                            status="warning"
                            @click="confirmRollback(record)"
                          >
                            回滚
                          </a-button>
                        </a-space>
                      </template>
                    </a-table>
                    <a-empty v-else description="暂无版本记录" />
                  </a-spin>
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="配置块不存在" />
    </a-spin>

    <a-modal
      v-model:visible="refsVisible"
      title="版本引用"
      :footer="false"
      width="720px"
      unmount-on-close
    >
      <a-spin :loading="refsLoading" style="width: 100%">
        <div v-if="refsData" class="refs-summary">
          关联 {{ refsData.summary?.attachment_count ?? 0 }} ·
          发布 {{ refsData.summary?.release_count ?? 0 }} ·
          线上 {{ refsData.summary?.live_unit_count ?? 0 }}
        </div>
        <a-empty
          v-if="
            !(refsData?.pinned_attachments || []).length &&
            !(refsData?.in_releases || []).length &&
            !(refsData?.live_on || []).length
          "
          description="本环境暂无单元引用此版本"
        />
        <div v-else class="refs-blocks">
          <section v-if="(refsData?.live_on || []).length">
            <h4>线上使用</h4>
            <a-table
              :columns="liveCols"
              :data="refsData.live_on"
              :pagination="false"
              size="small"
              row-key="unit_id"
            />
          </section>
          <section v-if="(refsData?.pinned_attachments || []).length">
            <h4>关联钉住</h4>
            <a-table
              :columns="pinCols"
              :data="refsData.pinned_attachments"
              :pagination="false"
              size="small"
              row-key="unit_id"
            />
          </section>
          <section v-if="(refsData?.in_releases || []).length">
            <h4>发布快照</h4>
            <a-table
              :columns="relCols"
              :data="refsData.in_releases"
              :pagination="false"
              size="small"
              row-key="release_no"
            />
          </section>
        </div>
      </a-spin>
    </a-modal>

    <ConfigBlockRevisionViewModal
      v-model:visible="revisionViewVisible"
      :block-id="String(route.params.id || '')"
      :revision="revisionViewRev"
      :kind="detail?.kind || 'file'"
    />
    <ConfigBlockRevisionDiffModal
      v-model:visible="revisionDiffVisible"
      :block-id="String(route.params.id || '')"
      :from-revision="revisionDiffFrom"
      :to-revision="revisionDiffTo"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconApps, IconBookmark, IconCodeBlock, IconEdit, IconHistory, IconLeft, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import ConfigBlockRevisionDiffModal from '@/components/ConfigBlockRevisionDiffModal.vue'
import PermAction from '@/components/PermAction.vue'
import ConfigBlockRevisionViewModal from '@/components/ConfigBlockRevisionViewModal.vue'
import ConfigFileCodeViewer from '@/components/ConfigFileCodeViewer.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  configBlockKindLabel,
  configBlockRevisionTooltip,
  configBlockShareScopeLabel,
  configBlockStatusColor,
  configBlockStatusLabel,
  configBlockVisibilityLabel,
  configBlockWriteModeLabel,
  configFileFormatLabel,
  configValueModeLabel,
  ensureDeployConfigCatalog,
  formatConfigBlockRevision,
  formatConfigTime,
  resolveConfigBlockFileEntries,
} from '@/utils/deployConfig'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ConfigBlockManage' })
const { activeTab } = useTabAnchor(['basic', 'versions'])

const loading = ref(false)
const detail = ref(null)

const fileEntries = computed(() => resolveConfigBlockFileEntries(detail.value))

const fileEntryTabTitle = (entry, index) => {
  const path = String(entry.mount_path || '').trim()
  if (path) {
    const base = path.split('/').filter(Boolean).pop()
    return base || `文件 ${index + 1}`
  }
  return `文件 ${index + 1}`
}

const revisionsLoading = ref(false)
const revisions = ref([])
const refsVisible = ref(false)
const refsLoading = ref(false)
const refsData = ref(null)
const revisionViewVisible = ref(false)
const revisionViewRev = ref(0)
const revisionDiffVisible = ref(false)
const revisionDiffFrom = ref(0)
const revisionDiffTo = ref(0)

const envColumns = [
  { title: 'Key', dataIndex: 'key', width: 160 },
  { title: '说明', slotName: 'remark', ellipsis: true, tooltip: true },
  { title: '模式', slotName: 'value_mode', width: 120 },
  { title: '值', slotName: 'value' },
  { title: '状态', slotName: 'enabled', width: 90 },
]

const revisionColumns = [
  { title: '版本', slotName: 'revision', width: 120 },
  { title: '说明', slotName: 'summary', ellipsis: true },
  { title: '操作人', dataIndex: 'create_by', width: 120 },
  { title: '时间', slotName: 'create_at', width: 180 },
  { title: '操作', slotName: 'ops', width: 220, align: 'center' },
]

const liveCols = [
  { title: '单元', dataIndex: 'unit_id', ellipsis: true },
  { title: '环境', dataIndex: 'env_name', width: 120 },
  { title: '线上 release', dataIndex: 'live_release_no', width: 120 },
]

const pinCols = [
  { title: '单元', dataIndex: 'unit_name', ellipsis: true },
  { title: '环境', dataIndex: 'env_name', width: 120 },
  { title: '钉住', dataIndex: 'pin_revision', width: 100 },
]

const relCols = [
  { title: '单元', dataIndex: 'unit_id', ellipsis: true },
  { title: '环境', dataIndex: 'env_name', width: 120 },
  { title: 'release', dataIndex: 'release_no', width: 100 },
  { title: '来源', dataIndex: 'source', width: 100 },
]

const loadDetail = async () => {
  loading.value = true
  try {
    detail.value = await API.mdeploy.ConfigBlockDetail(route.params.id)
  } catch (e) {
    detail.value = null
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const loadRevisions = async () => {
  if (!route.params.id) return
  revisionsLoading.value = true
  try {
    const resp = await API.mdeploy.ConfigBlockRevisions(route.params.id, {
      page_size: 100,
      page_number: 1,
    })
    revisions.value = resp?.items || []
  } catch (e) {
    revisions.value = []
    Message.error(e?.message || '加载版本失败')
  } finally {
    revisionsLoading.value = false
  }
}

const goEdit = () => {
  if (!detail.value) return
  if (detail.value.visibility === 'private' && detail.value.owner_deploy_unit_id) {
    router.push({
      name: 'DeployUnitConfigBlockEdit',
      params: {
        id: detail.value.owner_deploy_unit_id,
        blockId: detail.value.id,
      },
    })
  } else {
    router.push({ name: 'ConfigBlockEdit', params: { id: detail.value.id } })
  }
}

const confirmRollback = (record) => {
  Modal.confirm({
    title: '回滚配置块',
    content: `将以 ${formatConfigBlockRevision(record.revision)} 内容创建新版本（当前 ${formatConfigBlockRevision(detail.value?.revision)}）。仅升块版本，不会自动改单元线上态。`,
    onOk: async () => {
      try {
        await API.mdeploy.RollbackConfigBlock(route.params.id, {
          config_block_id: route.params.id,
          to_revision: record.revision,
          change_summary: `rollback to ${formatConfigBlockRevision(record.revision)}`,
        })
        Message.success('已回滚并升版')
        await loadDetail()
        await loadRevisions()
      } catch (e) {
        Message.error(e?.message || '回滚失败')
      }
    },
  })
}

const getPrevRevision = (rev) => {
  const n = Number(rev)
  if (!Number.isFinite(n) || n <= 1) return null
  const prev = n - 1
  return revisions.value.some((r) => Number(r.revision) === prev) ? prev : null
}

const openRevisionView = (record) => {
  revisionViewRev.value = Number(record.revision)
  revisionViewVisible.value = true
}

const openRevisionDiff = (record) => {
  const to = Number(record.revision)
  const from = getPrevRevision(to)
  if (!from) {
    Message.info('首个版本无可对比的上一版')
    return
  }
  revisionDiffFrom.value = from
  revisionDiffTo.value = to
  revisionDiffVisible.value = true
}

const showRefs = async (record) => {
  refsVisible.value = true
  refsLoading.value = true
  refsData.value = null
  try {
    refsData.value = await API.mdeploy.ConfigBlockRevisionRefs(route.params.id, record.revision)
  } catch (e) {
    Message.error(e?.message || '加载引用失败')
  } finally {
    refsLoading.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'versions') loadRevisions()
})

onMounted(async () => {
  await ensureDeployConfigCatalog()
  await loadDetail()
  if (activeTab.value === 'versions') loadRevisions()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}
.file-viewer-shell {
  border: 1px solid var(--color-border-2);
  border-radius: 0;
  overflow: hidden;
}
.file-empty {
  padding: 24px 12px;
  text-align: center;
  color: var(--color-text-3);
  font-size: 13px;
  background: var(--color-fill-1);
}
.file-meta-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px 16px;
  margin-bottom: 12px;
}
.is-muted {
  color: var(--color-text-3);
}
.refs-summary {
  margin-bottom: 12px;
  color: var(--color-text-2);
}
.refs-blocks section {
  margin-bottom: 16px;
}
.refs-blocks h4 {
  margin: 0 0 8px;
  font-size: 14px;
}
.revision-cell {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.revision-no {
  font-variant-numeric: tabular-nums;
  font-weight: 500;
}
.file-entries-collapse {
  border: 1px solid var(--color-border-2);
}
.file-entries-collapse :deep(.arco-collapse-item-header) {
  padding: 10px 14px;
  background: var(--color-fill-1);
}
.file-entry-collapse-header {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.file-entry-index {
  flex: 0 0 auto;
  width: 22px;
  height: 22px;
  background: var(--color-fill-3);
  color: var(--color-text-2);
  font-size: 12px;
  line-height: 22px;
  text-align: center;
}
.file-entry-header-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.file-entry-name {
  font-size: 13px;
  font-weight: 500;
}
.file-entry-path {
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

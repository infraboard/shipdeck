<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="bootLoading" class="page-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">空间 AI 资源</h1>
            <a-tag color="arcoblue" size="medium">{{ items.length }}</a-tag>
            <a-tag v-if="nsTag" color="purple" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            角色基线全空间继承；本项目只写覆盖。接上 MCP 后可把例句贴到 Agent：安装套装会钉 all + 当前作业角色，并停用其它角色文件。
          </p>
        </div>
        <div class="detail-hero-actions">
          <PermAction code="ai.resource:manage">
            <template #default="{ disabled, reason }">
              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                <span class="hero-action-wrap">
                  <a-button type="primary" :disabled="true">
                    <template #icon><icon-plus /></template>
                    新建本项目条目
                  </a-button>
                </span>
              </a-tooltip>
              <a-button v-else type="primary" @click="goCreate()">
                <template #icon><icon-plus /></template>
                新建本项目条目
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <div class="list-toolbar">
            <a-select
              v-model="audienceFilter"
              placeholder="作业角色"
              allow-clear
              style="width: 160px"
              @change="loadItems"
            >
              <a-option
                v-for="opt in audienceOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
            <a-select
              v-model="kindFilter"
              placeholder="类型"
              allow-clear
              style="width: 160px"
              @change="loadItems"
            >
              <a-option
                v-for="opt in kindOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
            <a-button :loading="loading" @click="loadItems">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
            <a-button type="outline" @click="planExportRef?.openPlan()">
              <template #icon><icon-eye /></template>
              预览安装计划
            </a-button>
            <a-button type="outline" @click="planExportRef?.openExport()">
              <template #icon><icon-download /></template>
              导出无密钥片段
            </a-button>
            <div v-if="nlPhrases.length" class="nl-phrases">
              <span class="nl-phrases-label">接上 MCP 后可说</span>
              <a-button
                v-for="p in nlPhrases"
                :key="p"
                size="small"
                type="outline"
                @click="copyPhrase(p)"
              >
                {{ p }}
              </a-button>
            </div>
          </div>

          <a-spin :loading="loading">
            <div class="list-table-wrap">
              <a-table :data="items" :pagination="false" row-key="id" :bordered="false">
                <template #columns>
                  <a-table-column title="标题" :min-width="180">
                    <template #cell="{ record }">
                      <a class="primary-link" href="javascript:;" @click.prevent="goOpen(record)">
                        {{ record.title || record.id }}
                      </a>
                    </template>
                  </a-table-column>
                  <a-table-column title="来源" :width="160">
                    <template #cell="{ record }">
                      <a-space :size="4">
                        <a-tag v-if="record.enabled === false" size="small" color="orangered">已停用</a-tag>
                        <a-tag v-if="record.kind === 'knowledge'" size="small">运维知识</a-tag>
                        <a-tag v-else-if="record.overridden" size="small" color="purple">本项目覆盖</a-tag>
                        <a-tag
                          v-else-if="record.owner_scope === 'namespace'"
                          size="small"
                          color="purple"
                        >
                          本项目
                        </a-tag>
                        <a-tag v-else size="small">继承自角色</a-tag>
                        <a-tag
                          v-if="record.platform_edited && !record.overridden"
                          size="small"
                          color="arcoblue"
                        >
                          平台已改
                        </a-tag>
                        <a-tag v-if="record.grant_hint" size="small" color="orangered">
                          {{ grantHintLabel(record.grant_hint) }}
                        </a-tag>
                      </a-space>
                    </template>
                  </a-table-column>
                  <a-table-column title="角色" :width="88">
                    <template #cell="{ record }">
                      {{ audienceLabel(record.audience) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="类型" :width="88">
                    <template #cell="{ record }">
                      {{ kindLabel(record.kind) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="消费" :width="88">
                    <template #cell="{ record }">
                      {{ consumeLabel(record.consume) }}
                    </template>
                  </a-table-column>
                  <a-table-column title="操作" :width="148" align="center">
                    <template #cell="{ record }">
                      <div class="actions-cell">
                        <a-space :size="4">
                          <a-button type="text" size="small" @click="goOpen(record)">
                            <template #icon>
                              <icon-eye v-if="isReadonlyOpen(record)" />
                              <icon-edit v-else />
                            </template>
                            {{ actionLabel(record) }}
                          </a-button>
                          <a-dropdown
                            v-if="canDeleteOverlay(record) || canOverlayBaseline(record)"
                            trigger="click"
                            position="br"
                          >
                            <a-button
                              type="text"
                              size="small"
                              class="actions-more-trigger"
                              title="更多"
                              aria-label="更多操作"
                            >
                              <template #icon><icon-more-vertical /></template>
                            </a-button>
                            <template #content>
                              <PermAction v-if="canOverlayBaseline(record)" code="ai.resource:manage">
                                <template #default="{ disabled, reason }">
                                  <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                    <span>
                                      <a-doption disabled>
                                        <span class="actions-more-item">
                                          <icon-edit />
                                          覆盖
                                        </span>
                                      </a-doption>
                                    </span>
                                  </a-tooltip>
                                  <a-doption v-else class="actions-more-item" @click="goOverlay(record)">
                                    <span class="actions-more-item">
                                      <icon-edit />
                                      覆盖
                                    </span>
                                  </a-doption>
                                </template>
                              </PermAction>
                              <PermAction v-if="canDeleteOverlay(record)" code="ai.resource:manage">
                                <template #default="{ disabled, reason }">
                                  <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                    <span>
                                      <a-doption disabled>
                                        <span class="actions-more-item actions-more-danger">
                                          <icon-delete />
                                          删除覆盖
                                        </span>
                                      </a-doption>
                                    </span>
                                  </a-tooltip>
                                  <a-doption
                                    v-else
                                    class="actions-more-item actions-more-danger"
                                    @click="confirmDelete(record)"
                                  >
                                    <span class="actions-more-item actions-more-danger">
                                      <icon-delete />
                                      删除覆盖
                                    </span>
                                  </a-doption>
                                </template>
                              </PermAction>
                            </template>
                          </a-dropdown>
                        </a-space>
                      </div>
                    </template>
                  </a-table-column>
                </template>
                <template #empty>
                  <a-empty :description="emptyDescription">
                    <a-button v-if="hasFilters" @click="clearFilters">清除筛选</a-button>
                    <PermAction v-else code="ai.resource:manage">
                      <template #default="{ disabled, reason }">
                        <a-tooltip v-if="disabled" :content="reason || '无权限'">
                          <span>
                            <a-button type="primary" :disabled="true">
                              <template #icon><icon-plus /></template>
                              创建第一个本项目条目
                            </a-button>
                          </span>
                        </a-tooltip>
                        <a-button v-else type="primary" @click="goCreate()">
                          <template #icon><icon-plus /></template>
                          创建第一个本项目条目
                        </a-button>
                      </template>
                    </PermAction>
                  </a-empty>
                </template>
              </a-table>
            </div>
          </a-spin>
        </div>
      </div>
    </a-spin>

    <SpaceAiPlanExportDrawers ref="planExportRef" :namespace-code="nsTag" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconPlus, IconRefresh, IconEdit, IconDelete, IconMoreVertical, IconEye, IconDownload } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import SpaceAiPlanExportDrawers from '@/components/SpaceAiPlanExportDrawers.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ensureAiCatalog,
  AI_AUDIENCE_OPTIONS,
  AI_RESOURCE_KIND_OPTIONS,
  AI_CONSUME_OPTIONS,
  AI_GRANT_HINT_OPTIONS,
  AI_SPACE_USAGE_PROMPTS,
} from '@/utils/aiCatalog'

const route = useRoute()
const router = useRouter()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({ name: 'ProjectDetail', params: { id: namespaceId.value }, query: { tab: 'ai' } })

const bootLoading = ref(true)
const loading = ref(false)
const namespaceSnapshot = ref(null)
const items = ref([])
const audienceFilter = ref('')
const kindFilter = ref('')
const planExportRef = ref(null)

const audienceOptions = computed(() => AI_AUDIENCE_OPTIONS)
const kindOptions = computed(() =>
  (AI_RESOURCE_KIND_OPTIONS || []).filter((o) => o?.value && !o.disabled),
)
const consumeOptions = computed(() => AI_CONSUME_OPTIONS)
const grantHintOptions = computed(() => AI_GRANT_HINT_OPTIONS)
const nlPhrases = computed(() => (AI_SPACE_USAGE_PROMPTS || []).filter(Boolean))
const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)
const hasFilters = computed(() => !!(audienceFilter.value || kindFilter.value))
const emptyDescription = computed(() =>
  hasFilters.value ? '没有匹配的资源' : '暂无空间 AI 资源',
)

const clearFilters = () => {
  audienceFilter.value = ''
  kindFilter.value = ''
  loadItems()
}

const audienceLabel = (v) =>
  audienceOptions.value.find((o) => o.value === v)?.label || v || '—'
const kindLabel = (v) => kindOptions.value.find((o) => o.value === v)?.label || v || '—'
const consumeLabel = (v) => consumeOptions.value.find((o) => o.value === v)?.label || v || '—'
const grantHintLabel = (v) =>
  grantHintOptions.value.find((o) => o.value === v)?.label || v || ''

const copyPhrase = async (text) => {
  try {
    await navigator.clipboard.writeText(String(text || ''))
    Message.success('已复制，粘贴到已接入 MCP 的 Agent 对话即可')
  } catch {
    Message.error('复制失败')
  }
}

const goCreate = (query = {}) => {
  router.push({
    name: 'ProjectAiResourceCreate',
    params: { id: namespaceId.value },
    query,
  })
}

const isReadonlyOpen = (record) =>
  record?.kind === 'knowledge' ||
  !(record?.overridden || record?.owner_scope === 'namespace')

const canOverlayBaseline = (record) =>
  record?.kind !== 'knowledge' &&
  !(record?.overridden || record?.owner_scope === 'namespace')

const goOverlay = (record) => {
  goCreate({
    from: record.baseline_id || record.id,
    kind: record.kind,
    audience: record.audience,
    logical_name: record.logical_name,
    title: record.title,
  })
}

const goOpen = (record) => {
  if (record?.kind === 'knowledge') {
    router.push({
      name: 'ProjectAiKnowledgeEdit',
      params: { id: namespaceId.value, entryId: record.id },
    })
    return
  }
  if (record?.overridden || record?.owner_scope === 'namespace') {
    router.push({
      name: 'ProjectAiResourceEdit',
      params: { id: namespaceId.value, rid: record.overlay_id || record.id },
    })
    return
  }
  router.push({
    name: 'ProjectAiResourceView',
    params: { id: namespaceId.value, rid: record.baseline_id || record.id },
  })
}

const actionLabel = (record) => {
  if (record?.kind === 'knowledge') return '查看'
  if (record?.overridden || record?.owner_scope === 'namespace') return '编辑'
  return '查看'
}

const canDeleteOverlay = (record) =>
  record?.kind !== 'knowledge' && (record?.overridden || record?.owner_scope === 'namespace')

const confirmDelete = (record) => {
  const id = record.overlay_id || record.id
  Modal.confirm({
    title: '删除本项目覆盖？',
    content: '删除后该条恢复为角色基线。',
    okText: '删除',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      const code = namespaceSnapshot.value?.code
      await API.ai.DeleteAIResource(id, code)
      Message.success('已恢复继承')
      await loadItems()
    },
  })
}

const loadItems = async () => {
  const code = namespaceSnapshot.value?.code
  if (!code) return
  loading.value = true
  try {
    const resp = await API.ai.ListAIResources({
      namespace: code,
      audience: audienceFilter.value || undefined,
      kind: kindFilter.value || undefined,
    })
    items.value = resp?.items || []
  } catch (e) {
    items.value = []
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  bootLoading.value = true
  try {
    namespaceSnapshot.value = await API.mcenter.NamespaceDetail(namespaceId.value)
    await ensureAiCatalog()
    await loadItems()
  } catch {
    Message.error('加载失败')
  } finally {
    bootLoading.value = false
  }
})
</script>

<style scoped>
.page-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}
.list-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
  align-items: center;
}
.primary-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.primary-link:hover {
  text-decoration: underline;
}
.hero-action-wrap {
  display: inline-block;
}
.nl-phrases {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}
.nl-phrases-label {
  color: var(--color-text-3);
  font-size: 12px;
}
</style>


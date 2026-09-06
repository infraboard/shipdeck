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
              <a-tag
                :color="detail.status === 'active' ? 'green' : 'gray'"
                size="medium"
              >
                {{ detail.status === 'active' ? '启用' : '停用' }}
              </a-tag>
              <a-tag color="arcoblue" size="medium">
                {{ (detail.services || []).length }} 个服务
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '暂无用途说明' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="flow.application:manage">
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
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">应用信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">标识</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">展示名称</div>
                          <div class="detail-field-value">{{ detail.display_name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">用途说明</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">代码仓库</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">仓库地址</div>
                          <div class="detail-field-value">{{ detail.repo_url || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">默认分支</div>
                          <div class="detail-field-value">{{ detail.repo_branch || 'main' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">克隆凭证</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.repo_secret_id }">
                            {{ repoSecretLabel }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="services" title="服务">
                <div class="detail-tab-panel">
                  <div class="service-toolbar">
                    <p class="service-hint">
                      服务是可独立构建与部署的单元；路径相对仓库根目录，默认可为 /
                    </p>
                    <PermAction code="flow.application:manage">
                      <template #default="{ disabled }">
                        <a-button type="primary" size="small" :disabled="disabled" @click="openCreateService">
                          <template #icon><icon-plus /></template>
                          添加服务
                        </a-button>
                      </template>
                    </PermAction>
                  </div>

                  <a-table
                    :columns="serviceColumns"
                    :data="detail.services || []"
                    :pagination="false"
                    row-key="id"
                    :table-layout-fixed="true"
                  >
                    <template #name="{ record }">
                      <div class="name-cell">
                        <a
                          class="primary-link"
                          href="javascript:;"
                          @click.prevent="openServiceDetail(record)"
                        >
                          {{ record.display_name || record.name }}
                        </a>
                        <span
                          v-if="record.display_name && record.display_name !== record.name"
                          class="muted-text"
                        >
                          {{ record.name }}
                        </span>
                      </div>
                    </template>
                    <template #path="{ record }">
                      <code class="path-cell">{{ record.path || '/' }}</code>
                    </template>
                    <template #stack="{ record }">
                      <span
                        :class="{
                          'is-muted': !record.language && !record.tech_stack,
                        }"
                      >
                        {{ languageTechLabel(record.language, record.tech_stack) || '-' }}
                      </span>
                    </template>
                    <template #build="{ record }">
                      <span
                        class="build-cmd"
                        :class="{ 'is-muted': !record.build_command }"
                        :title="record.build_command || ''"
                      >
                        {{ record.build_command || '-' }}
                      </span>
                    </template>
                    <template #status="{ record }">
                      <a-badge
                        :status="record.status === 'active' ? 'success' : 'default'"
                        :text="record.status === 'active' ? '启用' : '停用'"
                      />
                    </template>
                    <template #actions="{ record }">
                      <div class="actions-cell">
                        <a-space :size="4">
                          <PermAction code="flow.application:manage">
                            <template #default="{ disabled }">
                              <a-button
                                type="text"
                                size="small"
                                :disabled="disabled"
                                @click="openEditService(record)"
                              >
                                <template #icon><icon-edit /></template>
                                编辑
                              </a-button>
                            </template>
                          </PermAction>
                          <a-dropdown trigger="click" position="br">
                            <a-button
                              type="text"
                              size="small"
                              class="actions-more-trigger"
                              title="更多"
                            >
                              <template #icon><icon-more-vertical /></template>
                            </a-button>
                            <template #content>
                              <PermAction code="flow.application:manage">
                                <template #default="{ disabled }">
                                  <a-doption
                                    :disabled="disabled"
                                    @click="openCloneService(record)"
                                  >
                                    <span class="actions-more-item">
                                      <icon-copy />
                                      克隆
                                    </span>
                                  </a-doption>
                                  <a-doption :disabled="disabled" @click="confirmDeleteService(record)">
                                    <span class="actions-more-item actions-more-danger">
                                      <icon-delete />
                                      删除
                                    </span>
                                  </a-doption>
                                </template>
                              </PermAction>
                            </template>
                          </a-dropdown>
                        </a-space>
                      </div>
                    </template>
                    <template #empty>
                      <a-empty description="暂无服务">
                        <a-button type="primary" size="small" @click="openCreateService">
                          <template #icon><icon-plus /></template>
                          添加服务
                        </a-button>
                      </a-empty>
                    </template>
                  </a-table>
                </div>
              </a-tab-pane>

              <a-tab-pane key="release" title="发布">
                <div class="detail-tab-panel">
                  <AppReleaseOverviewPanel
                    :application-id="appId"
                    :services="detail.services || []"
                  />
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :application-id="appId"
                    :show-toolbar="true"
                    :kind-filterable="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="应用不存在或无权访问" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconCopy, IconDelete, IconEdit, IconLeft, IconMoreVertical, IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { languageTechLabel } from '@/utils/serviceLanguage'
import AppReleaseOverviewPanel from '@/pages/develop/AppReleaseOverviewPanel.vue'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'AppList' })

const loading = ref(false)
const detail = ref(null)
const secretOptions = ref([])
const { activeTab } = useTabAnchor(['basic', 'services', 'release', 'events'])

const appId = computed(() => route.params.id)

const serviceColumns = [
  { title: '服务', slotName: 'name', width: 180 },
  { title: '路径', slotName: 'path', width: 160 },
  { title: '语言 / 技术栈', slotName: 'stack', width: 160 },
  { title: '构建命令', slotName: 'build' },
  { title: '状态', slotName: 'status', width: 90, align: 'center' },
  { title: '操作', slotName: 'actions', width: 112, align: 'center' },
]

const repoSecretLabel = computed(() => {
  if (!detail.value?.repo_secret_id) return '未配置'
  const hit = secretOptions.value.find((item) => item.id === detail.value.repo_secret_id)
  return hit?.secret_name || detail.value.repo_secret_id
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadSecrets = async () => {
  try {
    const resp = await API.flow.SecretList({ page_size: 200, page_number: 1, domain: 'delivery' })
    secretOptions.value = resp?.items || []
  } catch {
    secretOptions.value = []
  }
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.ApplicationDetail(appId.value, { with_services: true })
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const goEdit = () => router.push({ name: 'AppEdit', params: { id: appId.value } })

const openCreateService = () => {
  router.push({ name: 'AppServiceCreate', params: { id: appId.value } })
}

const openServiceDetail = (record) => {
  router.push({
    name: 'AppServiceDetail',
    params: { id: appId.value, serviceId: record.id },
  })
}

const openEditService = (record) => {
  router.push({
    name: 'AppServiceEdit',
    params: { id: appId.value, serviceId: record.id },
  })
}

const openCloneService = (record) => {
  if (!record?.id) return
  router.push({
    name: 'AppServiceCreate',
    params: { id: appId.value },
    query: { cloneFrom: record.id },
  })
}

const confirmDeleteService = (record) => {
  Modal.warning({
    title: '确认删除服务',
    content: `将删除服务「${record.display_name || record.name}」，此操作不可恢复。`,
    hideCancel: false,
    onOk: async () => {
      await API.flow.DeleteAppService(appId.value, record.id)
      Message.success('已删除')
      await loadDetail()
    },
  })
}

onMounted(() => {
  Promise.all([loadDetail(), loadSecrets()])
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.service-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.service-hint {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-3);
}

.name-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  min-width: 0;
  text-align: left;
}

.primary-link {
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0;
  margin: 0;
  font-weight: 500;
  font-size: 14px;
  line-height: 1.4;
  color: rgb(var(--link-6));
  text-decoration: none;
  text-align: left;
}

.primary-link:hover {
  color: rgb(var(--link-5));
}

.muted-text {
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0;
  margin: 0;
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-3);
  text-align: left;
}

.is-muted {
  color: var(--color-text-3);
  font-size: 12px;
}

.path-cell {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.build-cmd {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

:deep(.arco-table-td) {
  vertical-align: middle;
}

:deep(.arco-table-th),
:deep(.arco-table-td) {
  text-align: left;
}

:deep(.arco-table-th:last-child),
:deep(.arco-table-td:last-child) {
  text-align: center;
}

@media (max-width: 768px) {
  .service-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>

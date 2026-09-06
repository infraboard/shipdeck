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
              <a-tag v-if="languageLabel(detail.language)" color="arcoblue" size="medium">
                {{ languageLabel(detail.language) }}
              </a-tag>
              <a-tag
                v-if="techStackLabel(detail.language, detail.tech_stack)"
                color="cyan"
                size="medium"
              >
                {{ techStackLabel(detail.language, detail.tech_stack) }}
              </a-tag>
              <a-tag
                v-if="criticalityLabel(detail.criticality)"
                :color="criticalityColor(detail.criticality)"
                size="medium"
              >
                {{ criticalityLabel(detail.criticality) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              <template v-if="detail.description">{{ detail.description }}</template>
              <template v-else>
                所属应用
                <a class="app-inline-link" href="javascript:;" @click.prevent="goAppDetail">
                  {{ appLabel }}
                </a>
                下的可部署服务单元
              </template>
            </p>
          </div>
          <div class="detail-hero-actions">
            <a-button @click="goAppDetail">
              <template #icon><icon-apps /></template>
              应用详情
            </a-button>
            <PermAction code="flow.application:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button :disabled="true">
                      <template #icon><icon-copy /></template>
                      克隆
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else @click="goClone">
                  <template #icon><icon-copy /></template>
                  克隆
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.application:manage">
              <template #default="{ disabled, reason }">
                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                  <span class="disabled-btn-wrap">
                    <a-button type="primary" :disabled="true">
                      <template #icon><icon-edit /></template>
                      编辑
                    </a-button>
                  </span>
                </a-tooltip>
                <a-button v-else type="primary" @click="goEdit">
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
                      <h3 class="detail-block-title">服务信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value"><code>{{ detail.id }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">标识</div>
                          <div class="detail-field-value"><code>{{ detail.name }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">展示名称</div>
                          <div class="detail-field-value">{{ detail.display_name || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">业务关键级</div>
                          <div class="detail-field-value">
                            <a-tag
                              size="small"
                              :color="criticalityColor(detail.criticality)"
                            >
                              {{ criticalityLabel(detail.criticality) }}
                            </a-tag>
                            <div
                              v-if="criticalityDesc(detail.criticality)"
                              class="crit-desc"
                            >
                              {{ criticalityDesc(detail.criticality) }}
                            </div>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">仓库内路径</div>
                          <div class="detail-field-value"><code>{{ detail.path || '/' }}</code></div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">端口</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.port }">
                            {{ detail.port || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">健康检查</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.health_check }"
                          >
                            <code v-if="detail.health_check">{{ detail.health_check }}</code>
                            <template v-else>-</template>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.status === 'active' ? 'success' : 'default'"
                              :text="detail.status === 'active' ? '启用' : '停用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || app?.namespace || 'default' }}</code>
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
                        <div class="detail-field">
                          <div class="detail-field-label">更新人</div>
                          <div class="detail-field-value">{{ detail.update_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.update_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.description }"
                          >
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">构建配置</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">语言</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.language }"
                          >
                            {{ languageLabel(detail.language) || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">技术栈</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.tech_stack }"
                          >
                            {{ techStackLabel(detail.language, detail.tech_stack) || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">构建命令</div>
                          <div
                            class="detail-field-value service-cmd"
                            :class="{ 'is-muted': !detail.build_command }"
                          >
                            {{ detail.build_command || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">Dockerfile</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.dockerfile_path }"
                          >
                            {{ detail.dockerfile_path || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">构建上下文</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.build_context }"
                          >
                            {{ detail.build_context || '-' }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">产物路径</div>
                          <div
                            class="detail-field-value"
                            :class="{ 'is-muted': !detail.artifact_path }"
                          >
                            {{ detail.artifact_path || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :application-id="appId"
                    :service-id="serviceId"
                    :show-toolbar="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="服务不存在或无权访问" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { IconApps, IconCopy, IconEdit, IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { languageLabel, techStackLabel } from '@/utils/serviceLanguage'
import {
  criticalityLabel,
  criticalityColor,
  criticalityDesc,
  ensureApplicationCatalog,
} from '@/utils/application'

const route = useRoute()
const router = useRouter()

const appId = computed(() => route.params.id)
const serviceId = computed(() => route.params.serviceId)

const { goBack } = useFootprintBack({
  name: 'AppDetail',
  params: { id: route.params.id },
  query: { tab: 'services' },
})

const loading = ref(false)
const detail = ref(null)
const app = ref(null)
const activeTab = ref('basic')

const appLabel = computed(() => app.value?.display_name || app.value?.name || appId.value)

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const goEdit = () => {
  router.push({
    name: 'AppServiceEdit',
    params: { id: appId.value, serviceId: serviceId.value },
  })
}

const goClone = () => {
  router.push({
    name: 'AppServiceCreate',
    params: { id: appId.value },
    query: { cloneFrom: serviceId.value },
  })
}

const goAppDetail = () => {
  router.push({
    name: 'AppDetail',
    params: { id: appId.value },
    query: { tab: 'services' },
  })
}

const loadDetail = async () => {
  try {
    loading.value = true
    await ensureApplicationCatalog()
    const [svc, application] = await Promise.all([
      API.flow.AppServiceDetail(appId.value, serviceId.value),
      API.flow.ApplicationDetail(appId.value).catch(() => null),
    ])
    detail.value = svc
    app.value = application
  } catch {
    detail.value = null
    app.value = null
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (route.query.tab === 'events') activeTab.value = 'events'
  loadDetail()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.disabled-btn-wrap {
  display: inline-block;
}

.service-cmd {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  word-break: break-all;
}

.app-inline-link {
  color: rgb(var(--link-6));
  text-decoration: none;
  cursor: pointer;
}

.app-inline-link:hover {
  color: rgb(var(--link-5));
}

.is-muted {
  color: var(--color-text-3);
}

.crit-desc {
  margin-top: 6px;
  font-size: 12px;
  line-height: 18px;
  color: var(--color-text-3);
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }
}
</style>

<template>
  <div class="list-hero-page page-container">
    <a-spin :loading="bootLoading" class="page-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">Runbook / 知识</h1>
            <a-tag color="arcoblue" size="medium">{{ entries.length }}</a-tag>
            <a-tag v-if="nsTag" color="purple" size="medium">{{ nsTag }}</a-tag>
          </div>
          <p class="detail-hero-desc">
            空间级排障手册，按 surface/tags 注入 Context Pack；正文脱敏后进助手引用（kind=runbook）。
          </p>
        </div>
        <div class="detail-hero-actions">
          <PermAction code="ai.knowledge:manage">
            <template #default="{ disabled, reason }">
              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                <span class="hero-action-wrap">
                  <a-button type="primary" :disabled="true">
                    <template #icon><icon-plus /></template>
                    新建条目
                  </a-button>
                </span>
              </a-tooltip>
              <a-button v-else type="primary" @click="goCreate">
                <template #icon><icon-plus /></template>
                新建条目
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="list-body">
        <div class="list-panel page-panel">
          <div class="list-toolbar">
            <a-select
              v-model="surfaceFilter"
              placeholder="按 surface 筛选"
              allow-clear
              style="width: 240px"
              @change="loadEntries"
            >
              <a-option
                v-for="opt in surfaceOptions"
                :key="opt.value"
                :value="opt.value"
                :label="opt.label || opt.value"
              />
            </a-select>
            <a-button :loading="loading" @click="loadEntries">
              <template #icon><icon-refresh /></template>
              刷新
            </a-button>
          </div>

          <a-spin :loading="loading">
            <div class="list-table-wrap">
              <a-table :data="entries" :pagination="false" row-key="id" :bordered="false">
                <template #columns>
                  <a-table-column title="标题" :min-width="180">
                    <template #cell="{ record }">
                      <a class="primary-link" href="javascript:;" @click.prevent="goEdit(record)">
                        {{ record.title || record.id }}
                      </a>
                    </template>
                  </a-table-column>
                  <a-table-column title="Surface" :width="200">
                    <template #cell="{ record }">
                      <template v-if="(record.surfaces || []).length">
                        <a-tag
                          v-for="s in record.surfaces.slice(0, 3)"
                          :key="s"
                          size="small"
                          color="arcoblue"
                          style="margin: 0 4px 4px 0"
                        >
                          {{ s }}
                        </a-tag>
                        <span v-if="record.surfaces.length > 3" class="is-muted">
                          +{{ record.surfaces.length - 3 }}
                        </span>
                      </template>
                      <span v-else class="is-muted">按 tags 匹配</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="Tags" :width="160">
                    <template #cell="{ record }">
                      <span class="is-muted">{{ (record.tags || []).join(', ') || '—' }}</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="内容" :width="100">
                    <template #cell="{ record }">
                      <a-tag v-if="record.inline_markdown" size="small" color="green">正文</a-tag>
                      <a-tag v-else-if="record.uri" size="small">链接</a-tag>
                      <span v-else class="is-muted">—</span>
                    </template>
                  </a-table-column>
                  <a-table-column title="状态" :width="88">
                    <template #cell="{ record }">
                      <a-tag :color="record.enabled === false ? 'red' : 'green'" size="small">
                        {{ record.enabled === false ? '停用' : '启用' }}
                      </a-tag>
                    </template>
                  </a-table-column>
                  <a-table-column title="操作" :width="140" fixed="right">
                    <template #cell="{ record }">
                      <a-space>
                        <a-button type="text" size="small" @click="goEdit(record)">
                          <template #icon><icon-edit /></template>
                          编辑
                        </a-button>
                        <PermAction code="ai.knowledge:manage">
                          <template #default="{ disabled, reason }">
                            <a-tooltip v-if="disabled" :content="reason || '无权限'">
                              <span>
                                <a-button type="text" status="danger" size="small" :disabled="true">
                                  <template #icon><icon-delete /></template>
                                </a-button>
                              </span>
                            </a-tooltip>
                            <a-button
                              v-else
                              type="text"
                              status="danger"
                              size="small"
                              @click="confirmDelete(record)"
                            >
                              <template #icon><icon-delete /></template>
                            </a-button>
                          </template>
                        </PermAction>
                      </a-space>
                    </template>
                  </a-table-column>
                </template>
                <template #empty>
                  <div class="table-empty">
                    <p>还没有 Runbook 条目</p>
                    <PermAction code="ai.knowledge:manage">
                      <template #default="{ disabled, reason }">
                        <a-tooltip v-if="disabled" :content="reason || '无权限'">
                          <span>
                            <a-button type="primary" :disabled="true">创建第一个条目</a-button>
                          </span>
                        </a-tooltip>
                        <a-button v-else type="primary" @click="goCreate">创建第一个条目</a-button>
                      </template>
                    </PermAction>
                  </div>
                </template>
              </a-table>
            </div>
          </a-spin>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconPlus, IconRefresh, IconEdit, IconDelete } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'

const route = useRoute()
const router = useRouter()
const namespaceId = computed(() => route.params.id)
const { goBack } = useFootprintBack({
  name: 'ProjectDetail',
  params: { id: namespaceId.value },
  query: { tab: 'ai' },
})

const bootLoading = ref(false)
const loading = ref(false)
const namespaceSnapshot = ref(null)
const entries = ref([])
const surfaceFilter = ref(undefined)
const surfaceOptions = ref([])

const nsTag = computed(
  () => namespaceSnapshot.value?.code || namespaceSnapshot.value?.name?.trim() || '',
)

const goCreate = () => {
  router.push({ name: 'ProjectAiKnowledgeCreate', params: { id: namespaceId.value } })
}
const goEdit = (record) => {
  router.push({
    name: 'ProjectAiKnowledgeEdit',
    params: { id: namespaceId.value, entryId: record.id },
  })
}

const loadCatalogSurfaces = async () => {
  try {
    const cat = await API.ai.Catalog()
    surfaceOptions.value = (cat?.surfaces || []).map((s) => ({
      value: s.value,
      label: s.label || s.value,
    }))
  } catch {
    surfaceOptions.value = []
  }
}

const loadEntries = async () => {
  const code = namespaceSnapshot.value?.code
  if (!code) return
  loading.value = true
  try {
    const params = { namespace: code }
    if (surfaceFilter.value) params.surface = surfaceFilter.value
    const resp = await API.ai.ListKnowledge(params)
    entries.value = resp?.items || []
  } catch {
    entries.value = []
    Message.error('加载 Runbook 失败')
  } finally {
    loading.value = false
  }
}

const confirmDelete = (record) => {
  const code = namespaceSnapshot.value?.code
  if (!code || !record?.id) return
  Modal.confirm({
    title: '删除该条目？',
    content: `将删除「${record.title || record.id}」，Pack 不再注入。`,
    onOk: async () => {
      await API.ai.DeleteKnowledge(record.id, code)
      Message.success('已删除')
      await loadEntries()
    },
  })
}

onMounted(async () => {
  bootLoading.value = true
  try {
    const ns = await API.mcenter.NamespaceDetail(namespaceId.value)
    namespaceSnapshot.value = ns
    await Promise.all([loadCatalogSurfaces(), loadEntries()])
  } catch {
    Message.error('加载空间失败')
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
.is-muted {
  color: var(--color-text-3);
}
.table-empty {
  padding: 48px 16px;
  text-align: center;
  color: var(--color-text-3);
}
.table-empty p {
  margin: 0 0 12px;
}
.hero-action-wrap {
  display: inline-block;
}
</style>

<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <a-button type="text" class="detail-hero-back" @click="goBack">
        <template #icon><icon-left /></template>
      </a-button>
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">链路模板</h1>
          <a-tag color="purple" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          预定义成员顺序、阶段与默认会话类型。新建全链路时可一键套用，再手选服务与泳道。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button :loading="loading" @click="loadList">
          <template #icon><icon-refresh /></template>
          刷新
        </a-button>
        <PermAction code="mdeploy.release:write">
          <template #default="{ disabled }">
            <a-button type="primary" :disabled="disabled" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建模板
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-input-search
            v-model="searchKey"
            placeholder="搜索名称 / 描述 / ID"
            allow-clear
            class="search-input"
            @search="onSearch"
            @press-enter="onSearch"
            @clear="onSearch"
          />
          <a-button @click="resetFilters">
            <template #icon><icon-refresh /></template>
            重置
          </a-button>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table :data="list" :pagination="false" row-key="id" size="medium">
              <template #columns>
                <a-table-column title="名称" data-index="name">
                  <template #cell="{ record }">
                    <router-link
                      class="primary-link"
                      :to="{ name: 'ReleaseProgramLinkTemplateEdit', params: { id: record.id } }"
                    >
                      {{ record.name }}
                    </router-link>
                    <div class="muted-text">{{ record.id }}</div>
                  </template>
                </a-table-column>
                <a-table-column title="默认类型" data-index="default_session_type" :width="120">
                  <template #cell="{ record }">
                    {{ releaseSessionTypeLabel(record.default_session_type) }}
                  </template>
                </a-table-column>
                <a-table-column title="成员槽位" :width="100">
                  <template #cell="{ record }">
                    {{ record.members?.length || 0 }}
                  </template>
                </a-table-column>
                <a-table-column title="入口阶段" data-index="entry_phase" :width="100">
                  <template #cell="{ record }">
                    {{ record.entry_phase ? releaseProgramPhaseLabel(record.entry_phase) : '—' }}
                  </template>
                </a-table-column>
                <a-table-column title="描述" data-index="description">
                  <template #cell="{ record }">
                    {{ record.description || '—' }}
                  </template>
                </a-table-column>
                <a-table-column title="操作" :width="140" align="center">
                  <template #cell="{ record }">
                    <a-space>
                      <PermAction code="mdeploy.release:write">
                        <template #default="{ disabled }">
                          <a-button type="text" size="small" :disabled="disabled" @click="goEdit(record.id)">
                            <template #icon><icon-edit /></template>
                            编辑
                          </a-button>
                        </template>
                      </PermAction>
                      <PermAction code="mdeploy.release:write">
                        <template #default="{ disabled }">
                          <a-popconfirm content="确定删除该模板？" @ok="() => doDelete(record.id)">
                            <a-button type="text" size="small" status="danger" :disabled="disabled">
                              <template #icon><icon-delete /></template>
                              删除
                            </a-button>
                          </a-popconfirm>
                        </template>
                      </PermAction>
                    </a-space>
                  </template>
                </a-table-column>
              </template>
              <template #empty>
                <a-empty description="暂无链路模板">
                  <a-button type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个模板
                  </a-button>
                </a-empty>
              </template>
            </a-table>
          </div>
          <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
            <a-pagination
              :total="pagination.total"
              :current="pagination.page"
              :page-size="pagination.pageSize"
              show-total
              @change="onPageChange"
            />
          </div>
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconDelete, IconEdit, IconLeft, IconPlus, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ensureReleaseProgramCatalog,
  releaseProgramPhaseLabel,
} from '@/utils/releaseProgram'
import { ensureReleaseSessionCatalog, releaseSessionTypeLabel } from '@/utils/releaseSession'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ReleaseProgramList' })
const loading = ref(false)
const list = ref([])
const searchKey = ref('')
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const loadList = async () => {
  loading.value = true
  try {
    const resp = await API.mdeploy.ReleaseProgramLinkTemplateList({
      page_number: pagination.page,
      page_size: pagination.pageSize,
      keywords: searchKey.value || undefined,
    })
    list.value = resp?.items || []
    pagination.total = resp?.total || 0
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const onSearch = () => {
  pagination.page = 1
  loadList()
}

const resetFilters = () => {
  searchKey.value = ''
  pagination.page = 1
  loadList()
}

const onPageChange = (page) => {
  pagination.page = page
  loadList()
}

const goCreate = () => {
  router.push({ name: 'ReleaseProgramLinkTemplateCreate' })
}

const goEdit = (id) => {
  router.push({ name: 'ReleaseProgramLinkTemplateEdit', params: { id } })
}

const doDelete = async (id) => {
  try {
    await API.mdeploy.ReleaseProgramLinkTemplateDelete(id)
    Message.success('已删除')
    await loadList()
  } catch (e) {
    Message.error(e?.message || '删除失败')
  }
}

onMounted(async () => {
  await Promise.all([ensureReleaseProgramCatalog(), ensureReleaseSessionCatalog()])
  await loadList()
})
</script>

<style scoped>
.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
  margin-top: 2px;
}
</style>

<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">模型接入</h1>
          <a-tag color="arcoblue" size="medium">{{ items.length }}</a-tag>
          <a-tag v-if="overview?.source === 'catalog'" color="green" size="medium">平台接入</a-tag>
          <a-tag v-else color="gray" size="medium">启动配置</a-tag>
        </div>
        <p class="detail-hero-desc">
          接入 DeepSeek、通义等大模型并指定全站默认；项目可直接选用，也可自行填写。密钥只引用 Secret Id。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="ai.quota:manage">
          <template #default="{ disabled, reason }">
            <a-tooltip v-if="disabled" :content="reason || '无权限'">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">
                  <template #icon><icon-plus /></template>
                  新建接入
                </a-button>
              </span>
            </a-tooltip>
            <a-button v-else type="primary" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建接入
            </a-button>
          </template>
        </PermAction>
      </div>
    </section>

    <div class="list-body">
      <div v-if="overview" class="overview-strip page-panel">
        <div class="overview-item">
          <div class="overview-label">页内助手</div>
          <div class="overview-value">{{ overview.effective?.enabled ? '已接入' : '未启用' }}</div>
        </div>
        <div class="overview-item is-grow">
          <div class="overview-label">服务地址</div>
          <div class="overview-value mono" :title="overview.effective?.base_url || ''">
            {{ overview.effective?.base_url || '—' }}
          </div>
        </div>
        <div class="overview-item">
          <div class="overview-label">模型</div>
          <div class="overview-value">{{ overview.effective?.model || '—' }}</div>
        </div>
        <div class="overview-item">
          <div class="overview-label">来源</div>
          <div class="overview-value">
            {{ overview.source === 'catalog' ? '平台接入' : '启动配置' }}
          </div>
        </div>
      </div>

      <div class="list-panel page-panel">
        <a-table
          :data="items"
          :loading="loading"
          :pagination="false"
          row-key="id"
          :bordered="false"
        >
          <template #columns>
            <a-table-column title="名称" data-index="name">
              <template #cell="{ record }">
                <div class="name-cell">
                  <a class="primary-link" @click.prevent="goEdit(record.id)">{{ record.name }}</a>
                  <div class="muted-text">{{ record.id }}</div>
                </div>
              </template>
            </a-table-column>
            <a-table-column title="状态" :width="140" align="center">
              <template #cell="{ record }">
                <a-space :size="4">
                  <a-tag v-if="record.is_default" color="arcoblue" size="small">默认</a-tag>
                  <a-tag :color="record.enabled ? 'green' : 'gray'" size="small">
                    {{ record.enabled ? '启用' : '停用' }}
                  </a-tag>
                </a-space>
              </template>
            </a-table-column>
            <a-table-column title="模型" data-index="model" :width="160">
              <template #cell="{ record }">
                <span :class="{ 'is-muted': !record.model }">{{ record.model || '—' }}</span>
              </template>
            </a-table-column>
            <a-table-column title="服务地址" data-index="base_url">
              <template #cell="{ record }">
                <span class="mono truncate" :class="{ 'is-muted': !record.base_url }" :title="record.base_url">
                  {{ record.base_url || '—' }}
                </span>
              </template>
            </a-table-column>
            <a-table-column title="操作" slot-name="actions" :width="168" align="center">
              <template #cell="{ record }">
                <a-space>
                  <a-button type="text" size="small" @click="goEdit(record.id)">
                    <template #icon><icon-edit /></template>
                    编辑
                  </a-button>
                  <a-dropdown trigger="click" position="br">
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
                      <a-doption :disabled="record.is_default" @click="handleSetDefault(record)">
                        设为默认
                      </a-doption>
                      <a-doption class="danger-opt" @click="handleDelete(record)">删除</a-doption>
                    </template>
                  </a-dropdown>
                </a-space>
              </template>
            </a-table-column>
          </template>
          <template #empty>
            <a-empty description="暂无模型接入">
              <a-button type="primary" @click="goCreate">
                <template #icon><icon-plus /></template>
                创建第一个模型接入
              </a-button>
            </a-empty>
          </template>
        </a-table>
        <p v-if="overview?.bootstrap" class="boot-hint">
          未登记接入时使用启动配置：{{ overview.bootstrap.enabled ? '启用' : '关闭' }} ·
          {{ overview.bootstrap.model || '未指定模型' }} ·
          <span class="mono">{{ overview.bootstrap.base_url || '未指定地址' }}</span>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconPlus, IconEdit, IconMoreVertical } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'

const router = useRouter()
const loading = ref(false)
const items = ref([])
const overview = ref(null)

const load = async () => {
  loading.value = true
  try {
    const [list, view] = await Promise.all([
      API.ai.ListPlatformProviders(),
      API.ai.GetPlatformLLM(),
    ])
    items.value = Array.isArray(list) ? list : list?.items || []
    overview.value = view
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const goCreate = () => router.push({ name: 'PlatformAiProviderCreate' })
const goEdit = (id) => router.push({ name: 'PlatformAiProviderEdit', params: { id } })

const handleSetDefault = async (record) => {
  try {
    await API.ai.SetDefaultPlatformProvider(record.id)
    Message.success(`已设「${record.name}」为默认`)
    await load()
  } catch (e) {
    Message.error(e?.message || '设置失败')
  }
}

const handleDelete = (record) => {
  Modal.confirm({
    title: `删除「${record.name}」？`,
    content: record.is_default
      ? '当前为全站默认；删除后将自动挑选另一条为默认，若无其它接入则回退启动配置。'
      : '项目若仍引用该接入，将回退平台默认。',
    onOk: async () => {
      await API.ai.DeletePlatformProvider(record.id)
      Message.success('已删除')
      await load()
    },
  })
}

onMounted(load)
</script>

<style scoped>
.disabled-btn-wrap {
  display: inline-block;
}
.overview-strip {
  display: grid;
  grid-template-columns: 100px minmax(0, 1.6fr) minmax(120px, 0.8fr) 100px;
  gap: 0;
  margin-bottom: 16px;
  padding: 0;
  overflow: hidden;
}
.overview-item {
  padding: 14px 18px;
  border-right: 1px solid var(--color-border-2);
  min-width: 0;
}
.overview-item:last-child {
  border-right: none;
}
.overview-item.is-grow {
  min-width: 0;
}
.overview-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}
.overview-value {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  line-height: 1.35;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.overview-value.mono,
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  font-weight: 500;
  word-break: break-all;
}
.truncate {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}
.is-muted {
  color: var(--color-text-3);
}
.boot-hint {
  margin: 0;
  padding: 12px 16px 16px;
  font-size: 12px;
  color: var(--color-text-3);
  border-top: 1px solid var(--color-border-2);
}
.danger-opt {
  color: rgb(var(--red-6));
}
@media (max-width: 900px) {
  .overview-strip {
    grid-template-columns: 1fr 1fr;
  }
  .overview-item {
    border-right: none;
    border-bottom: 1px solid var(--color-border-2);
  }
  .overview-item:nth-last-child(-n + 2) {
    border-bottom: none;
  }
}
</style>

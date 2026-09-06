<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">我的收藏</h1>
          <a-tag color="arcoblue" size="medium">{{ items.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          收藏的快捷入口会展示在控制台；按账号汇总，不受当前工作空间切换影响（最多 20 条）
        </p>
      </div>
    </section>
    <div class="list-body">
      <div class="list-panel page-panel">
        <a-alert
          v-if="denied"
          type="warning"
          class="fav-alert"
          show-icon
          title="当前账号暂无收藏能力"
        >
          需要全局能力「管理收藏」（mcenter.favorite:manage）。内置「普通用户」角色已包含；访客可前往「我的申请」申请全局 user 角色。
          <template #action>
            <a-button type="text" size="small" @click="goApply">去申请</a-button>
          </template>
        </a-alert>
        <a-spin :loading="loading">
          <a-table
            v-if="!denied"
            :columns="columns"
            :data="items"
            :pagination="false"
            row-key="id"
          >
            <template #title="{ record }">
              <a class="primary-link" href="javascript:;" @click.prevent="open(record)">
                {{ record.title }}
              </a>
            </template>
            <template #kind="{ record }">
              <a-tag size="small">{{ kindLabel(record.resource_kind) }}</a-tag>
            </template>
            <template #actions="{ record }">
              <a-button type="text" status="danger" size="small" @click="remove(record)">
                取消收藏
              </a-button>
            </template>
            <template #empty>
              <a-empty description="暂无收藏，可在 Job / Secret / 定时任务详情页点击收藏" />
            </template>
          </a-table>
          <a-empty v-else description="暂无法管理收藏" />
        </a-spin>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import API from '@/api'
import { useAuthzStore } from '@/stores/authz'

const router = useRouter()
const authz = useAuthzStore()
const loading = ref(false)
const denied = ref(false)
const items = ref([])
const columns = [
  { title: '名称', slotName: 'title' },
  { title: '类型', slotName: 'kind', width: 120 },
  { title: '路由', dataIndex: 'route_name', width: 180 },
  { title: '操作', slotName: 'actions', width: 120, align: 'center' },
]

const canManage = computed(() => authz.hasPerm('mcenter.favorite:manage'))

const kindLabel = (k) =>
  ({ route: '页面', job: 'Job', secret: 'Secret', schedule: '定时任务' })[k] || k || '-'

const goApply = () => {
  router.push({ name: 'AccessRequestList', query: { mine: 'true', open: '1', role: 'user' } })
}

const load = async () => {
  if (authz.loaded && !canManage.value) {
    denied.value = true
    items.value = []
    return
  }
  try {
    loading.value = true
    denied.value = false
    const resp = await API.mcenter.FavoriteList(
      { page_size: 50, page_number: 1 },
      { skipErrorMessage: true },
    )
    items.value = resp?.items || []
  } catch (e) {
    items.value = []
    if (e?.response?.status === 403) {
      denied.value = true
    } else {
      Message.error(e?.response?.data?.message || e?.message || '加载收藏失败')
    }
  } finally {
    loading.value = false
  }
}

const open = (record) => {
  router.push({
    name: record.route_name,
    params: record.route_params || {},
  })
}

const remove = (record) => {
  Modal.confirm({
    title: '取消收藏',
    content: `确认取消「${record.title}」？`,
    onOk: async () => {
      await API.mcenter.DeleteFavorite(record.id)
      Message.success('已取消')
      load()
    },
  })
}

onMounted(load)
</script>

<style scoped>
.fav-alert {
  margin-bottom: 12px;
}

.primary-link {
  color: rgb(var(--primary-6));
}
</style>

<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">密钥通知</h1>
          <a-tag color="arcoblue" size="medium">{{ pagination.total }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          临期、逾期、待补值滞留与轮转结果的站内通知；点击可跳转对应密钥。
        </p>
      </div>
      <div class="detail-hero-actions">
        <a-button @click="goList">返回列表</a-button>
        <a-tooltip v-if="markAllBlockReason" :content="markAllBlockReason">
          <span>
            <a-button type="primary" disabled>全部标为已读</a-button>
          </span>
        </a-tooltip>
        <a-button
          v-else
          type="primary"
          :loading="marking"
          @click="markAllRead"
        >
          全部标为已读
        </a-button>
      </div>
    </section>

    <div class="list-body">
      <div class="list-panel page-panel">
        <div class="list-toolbar">
          <a-radio-group v-model="unreadOnly" type="button" @change="reload">
            <a-radio :value="false">全部</a-radio>
            <a-radio :value="true">仅未读</a-radio>
          </a-radio-group>
          <a-button :loading="loading" @click="reload">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
        </div>

        <a-spin :loading="loading" class="table-spin">
          <div class="list-table-wrap">
            <a-table
              class="secret-table"
              row-key="id"
              :columns="columns"
              :data="items"
              :pagination="false"
              :bordered="false"
            >
              <template #event="{ record }">
                <a-tag size="small" :color="record.read_at ? 'gray' : 'orangered'">
                  {{ secretNotifyEventLabel(record.event_type) }}
                </a-tag>
              </template>
              <template #title="{ record }">
                <div :class="['inbox-title', { 'is-unread': !record.read_at }]">
                  {{ record.title }}
                </div>
                <div class="inbox-body">{{ record.body }}</div>
              </template>
              <template #time="{ record }">
                {{ formatTime(record.create_at) }}
              </template>
              <template #actions="{ record }">
                <a-space>
                  <a-button type="text" size="small" @click="openDetail(record)">
                    查看密钥
                  </a-button>
                  <a-button
                    v-if="!record.read_at"
                    type="text"
                    size="small"
                    @click="markOne(record)"
                  >
                    标已读
                  </a-button>
                </a-space>
              </template>
              <template #empty>
                <div class="table-empty">
                  <p>暂无密钥通知</p>
                  <a-button type="primary" @click="goList">回到密钥列表</a-button>
                </div>
              </template>
            </a-table>
          </div>
        </a-spin>

        <div v-if="pagination.total > pagination.pageSize" class="list-pagination">
          <a-pagination
            :total="pagination.total"
            :current="pagination.current"
            :page-size="pagination.pageSize"
            show-total
            @change="onPage"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useSecretDomain } from '@/composables/useSecretDomain'
import { ensureSecretCatalog, secretNotifyEventLabel } from '@/utils/secret'

const router = useRouter()
const { routes } = useSecretDomain()

const loading = ref(false)
const marking = ref(false)
const unreadOnly = ref(false)
const items = ref([])
const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const unreadCount = computed(() => items.value.filter((r) => !r.read_at).length)
const markAllBlockReason = computed(() => {
  if (pagination.total === 0) return '暂无通知'
  if (unreadOnly.value && items.value.length === 0) return '暂无未读'
  if (!unreadOnly.value && unreadCount.value === 0 && pagination.current === 1) {
    return '没有未读通知'
  }
  return ''
})

const columns = [
  { title: '类型', slotName: 'event', width: 140 },
  { title: '内容', slotName: 'title' },
  { title: '时间', slotName: 'time', width: 168 },
  { title: '操作', slotName: 'actions', width: 168, align: 'center' },
]

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const loadInbox = async () => {
  try {
    loading.value = true
    const resp = await API.flow.SecretNotifyInbox({
      page_size: pagination.pageSize,
      page_number: pagination.current,
      unread_only: unreadOnly.value || undefined,
    })
    items.value = resp?.items || []
    pagination.total = Number(resp?.total || 0)
  } catch (e) {
    Message.error(e?.message || '加载通知失败')
  } finally {
    loading.value = false
  }
}

const reload = () => {
  pagination.current = 1
  loadInbox()
}

const onPage = (page) => {
  pagination.current = page
  loadInbox()
}

const goList = () => {
  router.push({ name: routes.value.list })
}

const openDetail = async (record) => {
  if (!record.read_at) {
    try {
      await API.flow.MarkSecretNotifyInboxRead({ ids: [record.id] })
      record.read_at = new Date().toISOString()
    } catch {
      /* 跳转优先 */
    }
  }
  if (record.secret_id) {
    router.push({ name: routes.value.detail, params: { id: record.secret_id } })
  }
}

const markOne = async (record) => {
  await API.flow.MarkSecretNotifyInboxRead({ ids: [record.id] })
  record.read_at = new Date().toISOString()
  Message.success('已标为已读')
}

const markAllRead = async () => {
  try {
    marking.value = true
    await API.flow.MarkSecretNotifyInboxRead({})
    Message.success('已全部标为已读')
    await loadInbox()
  } catch (e) {
    Message.error(e?.message || '操作失败')
  } finally {
    marking.value = false
  }
}

onMounted(async () => {
  await ensureSecretCatalog()
  await loadInbox()
})
</script>

<style scoped>
.table-spin {
  display: block;
  width: 100%;
  min-height: 280px;
}

.inbox-title {
  font-weight: 500;
  color: var(--color-text-1);
}

.inbox-title.is-unread {
  color: rgb(var(--primary-6));
}

.inbox-body {
  margin-top: 4px;
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.table-empty {
  padding: 48px 16px;
  text-align: center;
  color: var(--color-text-3);
}

.table-empty p {
  margin: 0 0 16px;
}
</style>

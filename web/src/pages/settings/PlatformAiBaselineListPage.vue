<template>
  <div class="list-hero-page page-container">
    <section class="detail-hero">
      <div class="detail-hero-main">
        <div class="detail-hero-title-row">
          <h1 class="detail-hero-title">作业规范</h1>
          <a-tag color="arcoblue" size="medium">{{ items.length }}</a-tag>
        </div>
        <p class="detail-hero-desc">
          改工种通用基线与平台技能。不要做到角色权限页。空间仍只写覆盖，同名空间赢。
        </p>
      </div>
      <div class="detail-hero-actions">
        <PermAction code="ai.baseline:manage">
          <template #default="{ disabled, reason }">
            <a-tooltip v-if="disabled" :content="reason || '无权限'">
              <span class="disabled-btn-wrap">
                <a-button type="primary" :disabled="true">
                  <template #icon><icon-plus /></template>
                  新建基线条目
                </a-button>
              </span>
            </a-tooltip>
            <a-button v-else type="primary" @click="goCreate">
              <template #icon><icon-plus /></template>
              新建基线条目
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
        </div>

        <a-table
          :data="items"
          :loading="loading"
          :pagination="false"
          row-key="id"
          :bordered="false"
        >
          <template #columns>
            <a-table-column title="标题" :width="220" ellipsis>
              <template #cell="{ record }">
                <div class="name-cell">
                  <a class="primary-link" href="javascript:;" @click.prevent="goEdit(record)">
                    {{ record.title || record.id }}
                  </a>
                  <div class="muted-text">{{ record.baseline_id || record.id }}</div>
                </div>
              </template>
            </a-table-column>
            <a-table-column title="来源" :width="120">
              <template #cell="{ record }">
                <a-tag v-if="record.platform_edited" size="small" color="arcoblue">平台已改</a-tag>
                <a-tag v-else size="small">内置</a-tag>
              </template>
            </a-table-column>
            <a-table-column title="角色" :width="88">
              <template #cell="{ record }">
                {{ audienceLabel(record.audience) }}
              </template>
            </a-table-column>
            <a-table-column title="类型">
              <template #cell="{ record }">
                {{ kindLabel(record.kind) }}
              </template>
            </a-table-column>
            <a-table-column title="消费" :width="88">
              <template #cell="{ record }">
                {{ consumeLabel(record.consume) }}
              </template>
            </a-table-column>
            <a-table-column title="升档" :width="96">
              <template #cell="{ record }">
                <a-tag v-if="record.grant_hint" size="small" color="orangered">
                  {{ grantHintLabel(record.grant_hint) }}
                </a-tag>
                <span v-else>—</span>
              </template>
            </a-table-column>
            <a-table-column title="操作" slot-name="actions" :width="112" align="center">
              <template #cell="{ record }">
                <div class="actions-cell">
                  <a-space :size="4">
                    <PermAction code="ai.baseline:manage">
                      <template #default="{ disabled, reason }">
                        <a-tooltip v-if="disabled" :content="reason || '无权限'">
                          <span>
                            <a-button type="text" size="small" :disabled="true">
                              <template #icon><icon-edit /></template>
                              编辑
                            </a-button>
                          </span>
                        </a-tooltip>
                        <a-button v-else type="text" size="small" @click="goEdit(record)">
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
                        aria-label="更多操作"
                      >
                        <template #icon><icon-more-vertical /></template>
                      </a-button>
                      <template #content>
                        <PermAction code="ai.baseline:manage">
                          <template #default="{ disabled, reason }">
                            <a-tooltip v-if="!record.platform_edited" content="当前已是代码内置">
                              <span>
                                <a-doption disabled>
                                  <span class="actions-more-item">
                                    <icon-undo />
                                    恢复内置
                                  </span>
                                </a-doption>
                              </span>
                            </a-tooltip>
                            <a-tooltip v-else-if="disabled" :content="reason || '无权限'">
                              <span>
                                <a-doption disabled>
                                  <span class="actions-more-item actions-more-danger">
                                    <icon-undo />
                                    {{ revertLabel(record) }}
                                  </span>
                                </a-doption>
                              </span>
                            </a-tooltip>
                            <a-doption
                              v-else
                              class="actions-more-item actions-more-danger"
                              @click="confirmRevert(record)"
                            >
                              <span class="actions-more-item actions-more-danger">
                                <icon-undo />
                                {{ revertLabel(record) }}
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
            <a-empty :description="hasFilters ? '没有匹配的作业规范' : '暂无作业规范'">
              <a-button v-if="hasFilters" @click="clearFilters">清除筛选</a-button>
              <PermAction v-else code="ai.baseline:manage">
                <template #default="{ disabled, reason }">
                  <a-tooltip v-if="disabled" :content="reason || '无权限'">
                    <span>
                      <a-button type="primary" :disabled="true">
                        <template #icon><icon-plus /></template>
                        创建第一个基线条目
                      </a-button>
                    </span>
                  </a-tooltip>
                  <a-button v-else type="primary" @click="goCreate">
                    <template #icon><icon-plus /></template>
                    创建第一个基线条目
                  </a-button>
                </template>
              </PermAction>
            </a-empty>
          </template>
        </a-table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import {
  IconPlus,
  IconRefresh,
  IconEdit,
  IconMoreVertical,
  IconUndo,
} from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import {
  ensureAiCatalog,
  AI_AUDIENCE_OPTIONS,
  AI_RESOURCE_KIND_OPTIONS,
  AI_CONSUME_OPTIONS,
  AI_GRANT_HINT_OPTIONS,
} from '@/utils/aiCatalog'

const router = useRouter()
const loading = ref(false)
const items = ref([])
const audienceFilter = ref('')
const kindFilter = ref('')

const audienceOptions = computed(() => AI_AUDIENCE_OPTIONS)
const kindOptions = computed(() =>
  (AI_RESOURCE_KIND_OPTIONS || []).filter((o) => o?.value && o.value !== 'knowledge' && !o.disabled),
)
const consumeOptions = computed(() => AI_CONSUME_OPTIONS)
const grantHintOptions = computed(() => AI_GRANT_HINT_OPTIONS)

const audienceLabel = (v) =>
  audienceOptions.value.find((o) => o.value === v)?.label || v || '—'
const kindLabel = (v) => kindOptions.value.find((o) => o.value === v)?.label || v || '—'
const consumeLabel = (v) => consumeOptions.value.find((o) => o.value === v)?.label || v || '—'
const grantHintLabel = (v) =>
  grantHintOptions.value.find((o) => o.value === v)?.label || v || ''

const hasFilters = computed(() => !!(audienceFilter.value || kindFilter.value))
const clearFilters = () => {
  audienceFilter.value = ''
  kindFilter.value = ''
  loadItems()
}

const editId = (record) => record?.baseline_id || record?.platform_id || record?.id

const revertLabel = (record) => (record?.baseline_id ? '恢复内置' : '删除技能')

const goCreate = () => {
  router.push({ name: 'PlatformAiBaselineCreate' })
}

const goEdit = (record) => {
  router.push({
    name: 'PlatformAiBaselineEdit',
    params: { id: editId(record) },
  })
}

const confirmRevert = (record) => {
  const extra = !record.baseline_id
  Modal.confirm({
    title: extra ? '删除该平台技能？' : '恢复为代码内置？',
    content: extra
      ? '删除后该技能不再出现在目录与安装计划中。'
      : '将丢掉平台改稿，全空间重新继承代码内置正文。',
    okText: extra ? '删除' : '恢复内置',
    okButtonProps: { status: 'danger' },
    onOk: async () => {
      await API.ai.DeleteAIBaseline(record.platform_id || record.id)
      Message.success(extra ? '已删除' : '已恢复内置')
      await loadItems()
    },
  })
}

const loadItems = async () => {
  loading.value = true
  try {
    const resp = await API.ai.ListAIBaselines({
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
  try {
    await ensureAiCatalog()
    await loadItems()
  } catch (e) {
    Message.error(e?.message || '加载失败')
  }
})
</script>

<style scoped>
.list-toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
  align-items: center;
}
.disabled-btn-wrap {
  display: inline-block;
}
</style>

<template>
  <div class="dt-panel">
    <DetailTabOverviewShell
      title="部署模版"
      subtitle="按部署类型与业务形态沉淀可复用起步模版；DeployUnit 创建时可直接选用"
    >
      <template #actions>
        <a-space wrap>
          <a-select
            v-model="filters.platform"
            placeholder="部署类型"
            allow-clear
            style="width: 140px"
            @change="reload"
          >
            <a-option
              v-for="p in DT_PLATFORM_OPTIONS"
              :key="p.value"
              :value="p.value"
              :label="p.label"
            />
          </a-select>
          <a-select
            v-model="filters.kind"
            placeholder="形态"
            allow-clear
            style="width: 160px"
            @change="reload"
          >
            <a-option
              v-for="k in kindFilterOptions"
              :key="k.value"
              :value="k.value"
              :label="k.label"
            />
          </a-select>
          <a-input
            v-model="filters.keywords"
            placeholder="搜索名称"
            allow-clear
            style="width: 180px"
            @press-enter="reload"
          />
          <a-button @click="reload">
            <template #icon><icon-refresh /></template>
            刷新
          </a-button>
          <a-button type="primary" @click="goCreate">新建模版</a-button>
        </a-space>
      </template>
      <template #metrics>
        <DetailTabMetricChip label="模版总数" :value="items.length" highlight>
          <template #icon><icon-apps /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="已启用" :value="enabledCount">
          <template #icon><icon-check-circle /></template>
        </DetailTabMetricChip>
        <DetailTabMetricChip label="已停用" :value="disabledCount">
          <template #icon><icon-close-circle /></template>
        </DetailTabMetricChip>
        <DetailTabStatusPanel label="筛选">
          <a-tag v-if="filters.platform" size="small" color="arcoblue">
            {{ dtPlatformLabel(filters.platform) }}
          </a-tag>
          <a-tag v-if="filters.kind" size="small" color="purple">
            {{ dtKindLabel(filters.kind) }}
          </a-tag>
          <a-tag v-if="!filters.platform && !filters.kind" size="small" color="gray">全部</a-tag>
        </DetailTabStatusPanel>
      </template>
    </DetailTabOverviewShell>

    <a-table
      :data="items"
      :loading="loading"
      :pagination="false"
      row-key="id"
      :bordered="false"
    >
      <template #columns>
        <a-table-column title="名称" data-index="display_name" :width="200">
          <template #cell="{ record }">
            <a class="name-link" @click.prevent="goEdit(record)">{{
              record.display_name || record.name
            }}</a>
            <div class="muted">{{ record.name }}</div>
          </template>
        </a-table-column>
        <a-table-column title="部署类型" :width="110">
          <template #cell="{ record }">{{ dtPlatformLabel(record.platform) }}</template>
        </a-table-column>
        <a-table-column title="形态" :width="120">
          <template #cell="{ record }">{{ dtKindLabel(record.kind) }}</template>
        </a-table-column>
        <a-table-column title="匹配范围" :width="200">
          <template #cell="{ record }">
            <a-tag v-if="record.tech_stack" size="small" color="arcoblue">
              {{ languageTechLabel(record.language, record.tech_stack) || record.tech_stack }}
            </a-tag>
            <a-tag v-else-if="record.language" size="small" color="purple">
              {{ languageLabel(record.language) }} · 全部技术栈
            </a-tag>
            <a-tag v-else size="small" color="gray">所有语言 · 所有技术栈</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="启用" :width="80">
          <template #cell="{ record }">
            <a-tag :color="record.enabled ? 'green' : 'red'" size="small">
              {{ record.enabled ? '是' : '否' }}
            </a-tag>
          </template>
        </a-table-column>
        <a-table-column title="版本" data-index="version" :width="70" />
        <a-table-column title="操作" :width="160" fixed="right">
          <template #cell="{ record }">
            <a-button type="text" @click="goEdit(record)">
              <template #icon><icon-edit /></template>
              编辑
            </a-button>
            <a-popconfirm content="确认删除该模版？" @ok="onDelete(record)">
              <a-button type="text" status="danger">
                <template #icon><icon-delete /></template>
                删除
              </a-button>
            </a-popconfirm>
          </template>
        </a-table-column>
      </template>
    </a-table>
    <a-empty v-if="!loading && !items.length" description="暂无部署模版，请基于常见起步模版创建" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconApps, IconCheckCircle, IconCloseCircle, IconDelete, IconEdit, IconRefresh } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  DT_PLATFORM_OPTIONS,
  dtKindLabel,
  dtKindOptionsForPlatform,
  dtPlatformLabel,
  ensureDeployTemplateCatalog,
} from '@/utils/deployTemplate'
import { languageLabel, languageTechLabel } from '@/utils/serviceLanguage'

const props = defineProps({
  environmentId: { type: String, required: true },
})

const router = useRouter()
const loading = ref(false)
const items = ref([])
const filters = reactive({
  platform: undefined,
  kind: undefined,
  keywords: '',
})

const kindFilterOptions = computed(() => dtKindOptionsForPlatform(filters.platform))
const enabledCount = computed(() => items.value.filter((x) => x.enabled).length)
const disabledCount = computed(() => items.value.filter((x) => !x.enabled).length)

watch(
  () => filters.platform,
  () => {
    filters.kind = undefined
  },
)

const reload = async () => {
  if (!props.environmentId) return
  loading.value = true
  try {
    const resp = await API.mdeploy.DeployTemplateList({
      environment_id: props.environmentId,
      platform: filters.platform || undefined,
      kind: filters.kind || undefined,
      keywords: filters.keywords || undefined,
      page_size: 200,
      page_number: 1,
    })
    items.value = resp?.items || []
  } catch (e) {
    items.value = []
    Message.error(e?.message || '加载模版失败')
  } finally {
    loading.value = false
  }
}

const goCreate = () => {
  router.push({
    name: 'DeployTemplateCreate',
    params: { envId: props.environmentId },
  })
}

const goEdit = (record) => {
  router.push({
    name: 'DeployTemplateEdit',
    params: { envId: props.environmentId, templateId: record.id },
  })
}

const onDelete = async (record) => {
  try {
    await API.mdeploy.DeleteDeployTemplate(record.id)
    Message.success('已删除')
    reload()
  } catch (e) {
    Message.error(e?.message || '删除失败')
  }
}

onMounted(async () => {
  await ensureDeployTemplateCatalog()
  await reload()
})

watch(
  () => props.environmentId,
  () => reload(),
)

defineExpose({ reload })
</script>

<style scoped>
.name-link {
  color: rgb(var(--primary-6));
  cursor: pointer;
  font-weight: 500;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
  margin-top: 2px;
}
</style>

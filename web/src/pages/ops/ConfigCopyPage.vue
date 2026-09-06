<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">复制已有配置</h1>
            <a-tag color="arcoblue" size="medium">向导</a-tag>
          </div>
          <p class="detail-hero-desc">
            复制同服务其他环境的配置结构与 Secret 引用名；密文不拷贝，可创建 pending 占位
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <a-button
            v-if="step > 1 && step < 4"
            @click="step -= 1"
          >
            上一步
          </a-button>
          <a-button
            v-if="step < 3"
            type="primary"
            :disabled="!canNext"
            @click="goNext"
          >
            下一步
          </a-button>
          <a-button
            v-else-if="step === 3"
            type="primary"
            :loading="applying"
            :disabled="!selectedIds.length"
            @click="handleApply"
          >
            确认应用
          </a-button>
          <a-button
            v-else
            type="primary"
            @click="goBack"
          >
            完成
          </a-button>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-steps :current="step" class="copy-steps">
            <a-step title="选择源单元" />
            <a-step title="勾选配置项" />
            <a-step title="确认映射" />
            <a-step title="完成" />
          </a-steps>

          <div v-if="step === 1" class="step-body">
            <a-alert type="info" style="margin-bottom: 16px">
              目标单元：{{ targetUnit?.name || targetUnitId }}（服务
              {{ targetUnit?.service_name || targetUnit?.service_id || '-' }}）
            </a-alert>
            <a-form layout="vertical">
              <a-form-item label="同源服务的其他环境部署单元" required>
                <a-select
                  v-model="sourceUnitId"
                  allow-search
                  :loading="sourcesLoading"
                  placeholder="选择源部署单元"
                >
                  <a-option
                    v-for="u in sourceUnits"
                    :key="u.id"
                    :value="u.id"
                    :label="`${u.name} · ${u.env_name || u.environment_id}`"
                  >
                    {{ u.name }}
                    <span class="option-muted">{{ u.env_name || u.environment_id }}</span>
                  </a-option>
                </a-select>
              </a-form-item>
            </a-form>
            <a-empty v-if="!sourcesLoading && !sourceUnits.length" description="同服务暂无其他环境部署单元" />
          </div>

          <div v-else-if="step === 2" class="step-body">
            <a-spin :loading="previewLoading" style="width: 100%">
              <a-table
                v-if="previewBlocks.length"
                row-key="id"
                :columns="blockColumns"
                :data="previewBlocks"
                :pagination="false"
                :row-selection="rowSelection"
                size="small"
              >
                <template #kind="{ record }">
                  {{ configBlockKindLabel(record.kind) }}
                </template>
                <template #visibility="{ record }">
                  {{ configBlockVisibilityLabel(record.visibility) }}
                </template>
                <template #mount="{ record }">
                  <a-tooltip
                    v-if="configAttachmentMountTooltip(record)"
                    :content="configAttachmentMountTooltip(record)"
                  >
                    <span>{{ formatConfigAttachmentMountLabel(record) }}</span>
                  </a-tooltip>
                  <span v-else>{{ formatConfigAttachmentMountLabel(record) }}</span>
                </template>
                <template #secrets="{ record }">
                  {{ (record.secret_names || []).join(', ') || '-' }}
                </template>
              </a-table>
              <a-empty v-else description="源单元暂无可复制的配置关联" />
            </a-spin>
          </div>

          <div v-else-if="step === 3" class="step-body">
            <a-form layout="vertical">
              <a-form-item label="目标可见性">
                <a-radio-group v-model="targetVisibility">
                  <a-radio value="private">建成私有配置（推荐）</a-radio>
                  <a-radio value="public">建成目标环境公共配置</a-radio>
                </a-radio-group>
              </a-form-item>
              <a-form-item label="Secret 占位">
                <a-checkbox v-model="ensurePending">
                  目标空间不存在时创建 pending 占位 Secret（不拷贝密文）
                </a-checkbox>
              </a-form-item>
            </a-form>
            <div v-if="previewSecrets" class="secret-plan">
              <h4>Secret 计划</h4>
              <ul>
                <li v-if="(previewSecrets.reused_active_secrets || []).length">
                  已存在可直接用：{{ previewSecrets.reused_active_secrets.join(', ') }}
                </li>
                <li v-if="(previewSecrets.pending_existing_secrets || []).length">
                  已存在待补值：{{ previewSecrets.pending_existing_secrets.join(', ') }}
                </li>
                <li v-if="(previewSecrets.will_create_pending_secrets || []).length">
                  将创建占位：{{ previewSecrets.will_create_pending_secrets.join(', ') }}
                </li>
                <li v-if="(previewSecrets.blocked_inactive_secrets || []).length">
                  已停用需处理：{{ previewSecrets.blocked_inactive_secrets.join(', ') }}
                </li>
                <li
                  v-if="
                    !(previewSecrets.reused_active_secrets || []).length &&
                    !(previewSecrets.pending_existing_secrets || []).length &&
                    !(previewSecrets.will_create_pending_secrets || []).length &&
                    !(previewSecrets.blocked_inactive_secrets || []).length
                  "
                >
                  无 Secret 引用
                </li>
              </ul>
            </div>
            <a-alert
              v-for="(w, i) in previewWarnings"
              :key="i"
              type="warning"
              style="margin-top: 8px"
            >
              {{ w }}
            </a-alert>
          </div>

          <div v-else class="step-body">
            <a-result status="success" title="复制完成" :subtitle="applySummary">
              <template #extra>
                <div v-if="(applyResult?.pending_secrets || []).length" class="pending-box">
                  <h4>待补值启用的 Secret</h4>
                  <ul>
                    <li v-for="name in applyResult.pending_secrets" :key="name">
                      <a class="primary-link" href="javascript:;" @click.prevent="openSecret(name)">
                        {{ name }}
                      </a>
                    </li>
                  </ul>
                </div>
              </template>
            </a-result>
          </div>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  configAttachmentMountTooltip,
  configBlockKindLabel,
  configBlockVisibilityLabel,
  ensureDeployConfigCatalog,
  formatConfigAttachmentMountLabel,
} from '@/utils/deployConfig'

const route = useRoute()
const router = useRouter()
const targetUnitId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({
  name: 'DeployUnitConfigManage',
  params: { id: targetUnitId.value },
})

const loading = ref(false)
const sourcesLoading = ref(false)
const previewLoading = ref(false)
const applying = ref(false)
const step = ref(1)
const targetUnit = ref(null)
const sourceUnits = ref([])
const sourceUnitId = ref(undefined)
const previewBlocks = ref([])
const previewSecrets = ref(null)
const previewWarnings = ref([])
const selectedIds = ref([])
const targetVisibility = ref('private')
const ensurePending = ref(true)
const applyResult = ref(null)

const blockColumns = [
  { title: '配置块', dataIndex: 'source_block_name', width: 200 },
  { title: '类型', slotName: 'kind', width: 100 },
  { title: '可见性', slotName: 'visibility', width: 100 },
  { title: '挂载', slotName: 'mount', width: 160, ellipsis: true },
  { title: 'Secret 引用', slotName: 'secrets' },
]

const rowSelection = reactive({
  type: 'checkbox',
  showCheckedAll: true,
  selectedRowKeys: selectedIds,
  onChange: (keys) => {
    selectedIds.value = keys
  },
})

const canNext = computed(() => {
  if (step.value === 1) return !!sourceUnitId.value
  if (step.value === 2) return selectedIds.value.length > 0
  return true
})

const applySummary = computed(() => {
  const r = applyResult.value
  if (!r) return ''
  const blocks = (r.created_blocks || []).length
  const atts = (r.created_attachments || []).length
  return `已创建 ${blocks} 个配置块、${atts} 条关联（draft）`
})

const loadTarget = async () => {
  loading.value = true
  try {
    targetUnit.value = await API.mdeploy.DeployUnitDetail(targetUnitId.value)
  } catch (e) {
    Message.error(e?.message || '加载目标单元失败')
  } finally {
    loading.value = false
  }
}

const loadSources = async () => {
  if (!targetUnit.value?.service_id) return
  sourcesLoading.value = true
  try {
    const resp = await API.mdeploy.DeployUnitList({
      page_size: 200,
      page_number: 1,
      service_id: targetUnit.value.service_id,
    })
    sourceUnits.value = (resp?.items || []).filter(
      (u) =>
        u.id !== targetUnit.value.id &&
        u.environment_id !== targetUnit.value.environment_id,
    )
  } catch {
    sourceUnits.value = []
  } finally {
    sourcesLoading.value = false
  }
}

const loadPreview = async () => {
  previewLoading.value = true
  try {
    const [resp, atts] = await Promise.all([
      API.mdeploy.CopyConfigPreview({
        source_deploy_unit_id: sourceUnitId.value,
        target_deploy_unit_id: targetUnitId.value,
      }),
      API.mdeploy.AttachmentList({
        deploy_unit_id: sourceUnitId.value,
        page_size: 200,
        page_number: 1,
      }),
    ])
    previewSecrets.value = resp?.secrets || null
    previewWarnings.value = resp?.warnings || []
    const attByBlock = {}
    for (const a of atts?.items || []) {
      attByBlock[a.config_block_id] = a
    }
    previewBlocks.value = (resp?.blocks || []).map((b) => ({
      ...b,
      id: attByBlock[b.source_block_id]?.id || b.source_block_id,
      _attachment_id: attByBlock[b.source_block_id]?.id,
    }))
    selectedIds.value = previewBlocks.value
      .map((b) => b._attachment_id || b.id)
      .filter(Boolean)
    rowSelection.selectedRowKeys = selectedIds
  } catch (e) {
    previewBlocks.value = []
    Message.error(e?.message || '预览失败')
  } finally {
    previewLoading.value = false
  }
}

const goNext = async () => {
  if (step.value === 1) {
    await loadPreview()
    step.value = 2
    return
  }
  if (step.value === 2) {
    step.value = 3
  }
}

const handleApply = async () => {
  applying.value = true
  try {
    const attachmentIds = selectedIds.value
    applyResult.value = await API.mdeploy.CopyConfigApply({
      source_deploy_unit_id: sourceUnitId.value,
      target_deploy_unit_id: targetUnitId.value,
      attachment_ids: attachmentIds,
      ensure_pending_secrets: ensurePending.value,
      target_visibility: targetVisibility.value,
    })
    Message.success('复制已应用')
    step.value = 4
  } catch (e) {
    Message.error(e?.message || '应用失败')
  } finally {
    applying.value = false
  }
}

const openSecret = async (name) => {
  try {
    const resp = await API.flow.SecretList({ keywords: name, page_size: 20, page_number: 1, domain: 'ops' })
    const hit = (resp?.items || []).find((s) => s.secret_name === name)
    if (hit) {
      router.push({ name: 'OpsSecretDetail', params: { id: hit.id } })
    } else {
      router.push({ name: 'OpsSecretList', query: { keywords: name } })
    }
  } catch {
    router.push({ name: 'OpsSecretList' })
  }
}

onMounted(async () => {
  await ensureDeployConfigCatalog()
  await loadTarget()
  await loadSources()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.copy-steps {
  margin-bottom: 24px;
  max-width: 720px;
}
.step-body {
  min-height: 240px;
}
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}
.secret-plan h4,
.pending-box h4 {
  margin: 0 0 8px;
  font-size: 14px;
}
.secret-plan ul,
.pending-box ul {
  margin: 0;
  padding-left: 18px;
  color: var(--color-text-2);
}
.pending-box {
  text-align: left;
  margin-top: 16px;
}
</style>

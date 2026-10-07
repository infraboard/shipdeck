<template>
  <div class="ds-panel">
    <!-- 列表态 -->
    <template v-if="view === 'list'">
      <DetailTabOverviewShell
        v-if="showListToolbar"
        title="部署规格"
        subtitle="定义 CPU/内存等资源档位与相对成本；导入推荐规格后可快速控本"
      >
        <template #actions>
          <a-space wrap>
            <a-select
              v-model="filterProfile"
              placeholder="规格类型"
              allow-clear
              style="width: 140px"
              @change="reload"
            >
              <a-option
                v-for="p in DS_PROFILE_OPTIONS"
                :key="p.value"
                :value="p.value"
                :label="p.label"
              />
            </a-select>
            <a-popconfirm
              :content="`确认删除已选 ${selectedKeys.length} 条规格？`"
              :disabled="!selectedKeys.length || batchDeleting"
              @ok="onBatchDelete"
            >
              <a-tooltip :disabled="!!selectedKeys.length" content="请先勾选要删除的规格">
                <span>
                  <a-button
                    status="danger"
                    :disabled="!selectedKeys.length"
                    :loading="batchDeleting"
                  >
                    批量删除{{ selectedKeys.length ? `（${selectedKeys.length}）` : '' }}
                  </a-button>
                </span>
              </a-tooltip>
            </a-popconfirm>
            <a-button type="primary" @click="startImportWizard">导入推荐规格</a-button>
          </a-space>
        </template>
        <template #metrics>
          <DetailTabMetricChip label="规格总数" :value="items.length" highlight>
            <template #icon><icon-apps /></template>
          </DetailTabMetricChip>
          <DetailTabMetricChip label="类型默认" :value="defaultCount">
            <template #icon><icon-star /></template>
          </DetailTabMetricChip>
          <DetailTabMetricChip label="已选中" :value="selectedKeys.length">
            <template #icon><icon-check-circle /></template>
          </DetailTabMetricChip>
          <DetailTabStatusPanel label="类型筛选">
            <a-tag v-if="filterProfile" size="small" color="arcoblue">
              {{ dsProfileLabel(filterProfile) }}
            </a-tag>
            <a-tag v-else size="small" color="gray">全部类型</a-tag>
          </DetailTabStatusPanel>
        </template>
      </DetailTabOverviewShell>
      <a-table
        v-if="items.length || loading"
        v-model:selected-keys="selectedKeys"
        :data="items"
        :loading="loading"
        :pagination="false"
        :row-selection="rowSelection"
        row-key="id"
        :bordered="false"
      >
        <template #columns>
          <a-table-column title="名称" :width="200">
            <template #cell="{ record }">
              <a class="name-link" href="javascript:;" @click.prevent="openEdit(record)">
                {{ record.display_name || record.name }}
              </a>
              <div class="muted">{{ record.name }}</div>
            </template>
          </a-table-column>
          <a-table-column title="部署方式" :width="110">
            <template #cell="{ record }">{{ dsModeLabel(record.deploy_mode) }}</template>
          </a-table-column>
          <a-table-column title="类型" :width="90">
            <template #cell="{ record }">{{ dsProfileLabel(record.profile) }}</template>
          </a-table-column>
          <a-table-column title="尺码" :width="80">
            <template #cell="{ record }">{{ dsSizeLabel(record.size) }}</template>
          </a-table-column>
          <a-table-column title="资源配置" :width="220">
            <template #cell="{ record }">
              <div>{{ specSummaryOf(record).primary }}</div>
              <div v-if="specSummaryOf(record).chips.length > 2" class="muted">
                {{ specSummaryOf(record).chips.slice(2).join(' · ') }}
              </div>
            </template>
          </a-table-column>
          <a-table-column title="相对成本" :width="100">
            <template #cell="{ record }">
              <span class="cost-text">{{ costOf(record) }}</span>
            </template>
          </a-table-column>
          <a-table-column title="类型默认" :width="88">
            <template #cell="{ record }">
              <a-tag v-if="record.is_default" size="small" color="green">默认</a-tag>
              <span v-else class="muted">-</span>
            </template>
          </a-table-column>
          <a-table-column title="操作" :width="140" align="center">
            <template #cell="{ record }">
              <div class="ds-ops">
                <a-button type="text" size="small" @click="openEdit(record)">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
                <a-dropdown trigger="click" position="br">
                  <a-button type="text" size="small" class="actions-more-trigger" title="更多">
                    <template #icon><icon-more-vertical /></template>
                  </a-button>
                  <template #content>
                    <a-doption
                      v-if="!record.is_default"
                      class="actions-more-item"
                      @click="setDefault(record)"
                    >
                      设为该类型默认
                    </a-doption>
                    <a-doption class="actions-more-item actions-more-danger" @click="confirmDelete(record)">
                      删除
                    </a-doption>
                  </template>
                </a-dropdown>
              </div>
            </template>
          </a-table-column>
        </template>
      </a-table>
      <div v-else-if="!loading && filterProfile" class="ds-empty">
        <a-empty :description="`暂无「${dsProfileLabel(filterProfile)}」类型规格`" />
      </div>
      <div v-else-if="!loading" class="ds-empty">
        <a-empty description="尚未导入部署规格，导入后可感知相对成本并控本">
          <a-button type="primary" @click="startImportWizard">导入推荐规格</a-button>
        </a-empty>
      </div>
    </template>

    <!-- 步骤1：部署方式 -->
    <template v-else-if="view === 'pick-mode'">
      <div class="ds-wizard-head">
        <a-button type="text" @click="cancelWizard">
          <template #icon><icon-left /></template>
          返回
        </a-button>
        <h3 class="ds-wizard-title">选择部署方式</h3>
        <p class="ds-wizard-desc">
          规格用于感知相对成本、方便控本。选定后将一次性导入通用 / CPU / 内存 / IO 四类推荐规格。
        </p>
      </div>
      <div class="ds-mode-grid">
        <button
          v-for="m in DS_MODE_OPTIONS"
          :key="m.value"
          type="button"
          class="ds-mode-card"
          @click="pickMode(m.value)"
        >
          <div class="ds-mode-card-title">{{ m.label }}</div>
          <p class="ds-mode-card-desc">{{ m.description || '' }}</p>
        </button>
      </div>
    </template>

    <!-- 步骤2：四类 × 尺码，统一微调后导入 -->
    <template v-else-if="view === 'tune'">
      <div class="ds-wizard-head">
        <a-button type="text" @click="view = 'pick-mode'">
          <template #icon><icon-left /></template>
          重选部署方式
        </a-button>
        <h3 class="ds-wizard-title">统一导入 · {{ dsModeLabel(wizardMode) }}</h3>
        <p class="ds-wizard-desc">
          通用、CPU 型、内存型、IO 型一并勾选导入。尺码为 T-shirt（超小～超大）；相对成本中档≈4×为基准。每类可单独指定默认档。
        </p>
      </div>

      <div class="ds-cost-legend">
        <span>成本图例（相对指数）</span>
        <span v-for="s in DS_SIZE_OPTIONS" :key="s.value" class="ds-cost-chip">
          {{ s.label }} {{ costIndexOfSize(s.value) }}×
        </span>
      </div>

      <div class="ds-scale-bar">
        <span>CPU 倍率</span>
        <a-input-number v-model="cpuScale" :min="0.1" :max="20" :step="0.1" style="width: 100px" />
        <span>内存倍率</span>
        <a-input-number
          v-model="memoryScale"
          :min="0.1"
          :max="20"
          :step="0.1"
          style="width: 100px"
        />
        <a-button :loading="scaling" @click="applyScaleToAll">应用到勾选项</a-button>
        <a-button @click="resetAllDrafts">重置预置</a-button>
      </div>

      <div class="ds-tune-groups">
        <section v-for="group in tuneGroups" :key="group.profile" class="ds-profile-group">
          <div class="ds-profile-group-head">
            <div>
              <h4 class="ds-profile-title">{{ group.profileLabel }}</h4>
              <p class="ds-profile-desc">{{ group.description }}</p>
            </div>
            <a-button type="text" @click="toggleGroup(group.profile)">
              {{ groupAllSelected(group.profile) ? '取消本组' : '全选本组' }}
            </a-button>
          </div>
          <div class="ds-tune-list">
            <section
              v-for="row in group.rows"
              :key="row.key"
              class="ds-tune-card"
            >
              <div class="ds-tune-card-head">
                <a-checkbox v-model="row.selected">
                  <span class="ds-tune-name">{{ row.sizeLabel }}</span>
                  <a-tag v-if="row.isRecommendDefault" size="small" color="arcoblue">推荐默认</a-tag>
                </a-checkbox>
                <div class="ds-cost-block">
                  <span class="cost-bar">{{ formatCostBar(row.costIndex) }}</span>
                  <strong class="cost-label">{{ row.costLabel }}</strong>
                </div>
                <a-button
                  type="text"
                  :disabled="!row.selected"
                  @click="setProfileDefault(row)"
                >
                  {{ defaultByProfile[row.profile] === row.key ? '当前类型默认' : '设为该类型默认' }}
                </a-button>
              </div>
              <p class="ds-tune-desc">{{ row.costHint || row.description }}</p>
              <div class="ds-fields">
                <a-form-item
                  v-for="key in dsEditableSpecKeys(row.spec)"
                  :key="key"
                  :label="dsSpecFieldLabel(key)"
                >
                  <a-input-number
                    v-if="typeof row.spec[key] === 'number'"
                    v-model="row.spec[key]"
                    style="width: 100%"
                    :disabled="!row.selected"
                  />
                  <a-input v-else v-model="row.spec[key]" allow-clear :disabled="!row.selected" />
                </a-form-item>
              </div>
            </section>
          </div>
        </section>
      </div>

      <div class="ds-wizard-actions">
        <a-checkbox v-model="importOverwrite">覆盖同档已有</a-checkbox>
        <a-button @click="cancelWizard">取消</a-button>
        <a-button type="primary" :disabled="!selectedTuneRows.length" @click="confirmImport">
          确认导入四类（{{ selectedTuneRows.length }}）
        </a-button>
      </div>
    </template>

    <!-- 进度 -->
    <template v-else-if="view === 'progress'">
      <div class="ds-wizard-head">
        <h3 class="ds-wizard-title">正在统一导入</h3>
        <p class="ds-wizard-desc">{{ progressText }}</p>
      </div>
      <!-- Arco 2.58 起 percent 为 0~1 比例，勿传 0~100；文本取整避免长小数 -->
      <a-progress :percent="progressRatio" :status="progressStatus">
        <template #text="{ percent }">
          {{ Math.round((percent || 0) * 100) }}%
        </template>
      </a-progress>
      <ul class="ds-progress-log">
        <li v-for="(line, idx) in progressLog" :key="idx" :class="line.ok === false ? 'is-err' : ''">
          {{ line.text }}
        </li>
      </ul>
      <div v-if="progressDone" class="ds-wizard-actions">
        <a-button type="primary" @click="finishImport">完成</a-button>
      </div>
    </template>

    <a-modal
      v-model:visible="editVisible"
      title="编辑部署规格"
      :ok-loading="editSaving"
      :width="840"
      :modal-style="{ maxWidth: 'calc(100vw - 32px)' }"
      :body-style="{ maxHeight: 'calc(100vh - 200px)', overflow: 'auto' }"
      modal-class="ds-edit-modal"
      unmount-on-close
      @ok="saveEdit"
      @cancel="closeEdit"
    >
      <a-spin :loading="editLoading" class="ds-edit-spin">
        <a-form v-if="editForm" :model="editForm" layout="vertical" class="ds-edit-form">
          <div class="ds-edit-tags">
            <a-tag color="arcoblue">{{ dsModeLabel(editForm.deploy_mode) }}</a-tag>
            <a-tag color="purple">{{ dsProfileLabel(editForm.profile) }}</a-tag>
            <a-tag>{{ dsSizeLabel(editForm.size) }}</a-tag>
            <span v-if="editCostLabel" class="ds-edit-cost">相对成本 {{ editCostLabel }}</span>
          </div>
          <a-form-item label="编码">
            <a-input :model-value="editForm.name" disabled />
          </a-form-item>
          <a-form-item label="展示名称" required>
            <a-input v-model="editForm.display_name" allow-clear placeholder="列表与下拉中展示的名称" />
          </a-form-item>
          <a-form-item label="描述">
            <a-textarea
              v-model="editForm.description"
              :auto-size="{ minRows: 2, maxRows: 4 }"
              allow-clear
              placeholder="可选，说明适用场景或控本建议"
            />
          </a-form-item>
          <div class="ds-edit-switches">
            <a-form-item label="类型默认">
              <a-switch v-model="editForm.is_default" />
            </a-form-item>
            <a-form-item label="启用">
              <a-switch v-model="editForm.enabled" />
            </a-form-item>
          </div>
          <div class="ds-edit-section-title">资源配置</div>
          <p class="ds-edit-section-hint">按部署方式调整 CPU / 内存等资源参数；成本指数仍按尺码档位展示。</p>
          <div class="ds-edit-fields">
            <a-form-item
              v-for="key in editSpecKeys"
              :key="key"
              :label="dsSpecFieldLabel(key)"
            >
              <a-input-number
                v-if="typeof editForm.spec[key] === 'number'"
                v-model="editForm.spec[key]"
                style="width: 100%"
              />
              <a-input
                v-else
                v-model="editForm.spec[key]"
                allow-clear
                style="width: 100%"
              />
            </a-form-item>
          </div>
        </a-form>
      </a-spin>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { Message, Modal } from '@arco-design/web-vue'
import { IconApps, IconCheckCircle, IconEdit, IconLeft, IconMoreVertical, IconStar } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import {
  DS_MODE_OPTIONS,
  DS_PROFILE_OPTIONS,
  DS_SIZE_OPTIONS,
  cloneSpec,
  dsBuiltinProfiles,
  dsEditableSpecKeys,
  dsModeLabel,
  dsPresetsFor,
  dsProfileLabel,
  dsSizeLabel,
  dsSpecFieldLabel,
  ensureDeploySpecCatalog,
  formatCostBar,
  formatSpecSummary,
} from '@/utils/deploySpec'

const props = defineProps({
  environmentId: { type: String, required: true },
})

const view = ref('list')
const loading = ref(false)
const items = ref([])
const selectedKeys = ref([])
const batchDeleting = ref(false)
/** 规格类型筛选（catalog profiles） */
const filterProfile = ref(undefined)
const showListToolbar = computed(
  () => loading.value || items.value.length > 0 || !!filterProfile.value,
)
const defaultCount = computed(() => items.value.filter((x) => x.is_default).length)
const rowSelection = {
  type: 'checkbox',
  showCheckedAll: true,
  onlyCurrent: false,
}
const wizardMode = ref('')
const tuneRows = ref([])
const cpuScale = ref(1)
const memoryScale = ref(1)
const scaling = ref(false)
/** 每类默认：profile → profile/size，如 { general: 'general/medium', cpu: 'cpu/medium' } */
const defaultByProfile = ref({})
const importOverwrite = ref(true)

const setProfileDefault = (row) => {
  defaultByProfile.value = {
    ...defaultByProfile.value,
    [row.profile]: row.key,
  }
}

/** 导入进度，0~1 比例（与 Arco 2.58 progress percent 语义一致） */
const progressRatio = ref(0)
const progressStatus = ref('normal')
const progressText = ref('')
const progressLog = ref([])
const progressDone = ref(false)

const editVisible = ref(false)
const editLoading = ref(false)
const editSaving = ref(false)
const editForm = ref(null)

const editSpecKeys = computed(() => dsEditableSpecKeys(editForm.value?.spec))
const editCostLabel = computed(() => {
  const spec = editForm.value?.spec
  if (!spec) return ''
  return String(spec.cost_label || '').trim() || (spec.cost_index ? `约 ${spec.cost_index}×` : '')
})

const selectedTuneRows = computed(() => tuneRows.value.filter((r) => r.selected))

const tuneGroups = computed(() => {
  const profiles = dsBuiltinProfiles()
  return profiles.map((p) => {
    const rows = tuneRows.value.filter((r) => r.profile === p.value)
    return {
      profile: p.value,
      profileLabel: p.label,
      description: p.description || '',
      rows,
    }
  }).filter((g) => g.rows.length)
})

const costIndexOfSize = (size) => {
  const map = { tiny: 1, small: 2, medium: 4, large: 8, xlarge: 16 }
  return map[size] || 4
}

const costOf = (record) => {
  const idx = record?.spec?.cost_index ?? costIndexOfSize(record?.size)
  const label = record?.spec?.cost_label || `约 ${idx}×`
  return label
}

const specSummaryOf = (record) => formatSpecSummary(record?.spec, record?.deploy_mode)

const openEdit = async (record) => {
  if (!record?.id) return
  editVisible.value = true
  editLoading.value = true
  editForm.value = null
  try {
    const data = await API.mdeploy.DeploySpecDetail(record.id)
    editForm.value = {
      id: data.id,
      name: data.name || '',
      display_name: data.display_name || data.name || '',
      description: data.description || '',
      deploy_mode: data.deploy_mode,
      profile: data.profile,
      size: data.size,
      is_default: !!data.is_default,
      enabled: data.enabled !== false,
      spec: cloneSpec(data.spec),
    }
  } catch (e) {
    editVisible.value = false
    Message.error(e?.message || '加载规格失败')
  } finally {
    editLoading.value = false
  }
}

const closeEdit = () => {
  editVisible.value = false
  editForm.value = null
}

const saveEdit = async () => {
  if (!editForm.value?.id) return false
  const displayName = String(editForm.value.display_name || '').trim()
  if (!displayName) {
    Message.warning('请填写展示名称')
    return false
  }
  editSaving.value = true
  try {
    await API.mdeploy.UpdateDeploySpec(editForm.value.id, {
      display_name: displayName,
      description: editForm.value.description || '',
      is_default: editForm.value.is_default,
      enabled: editForm.value.enabled,
      spec: cloneSpec(editForm.value.spec),
    })
    Message.success('已保存')
    editVisible.value = false
    editForm.value = null
    await reload()
    return true
  } catch (e) {
    Message.error(e?.message || '保存失败')
    return false
  } finally {
    editSaving.value = false
  }
}

const confirmDelete = (record) => {
  Modal.confirm({
    title: '确认删除',
    content: `删除「${record.display_name || record.name}」？关联部署单元需重新选择规格。`,
    okButtonProps: { status: 'danger' },
    onOk: () => onDelete(record),
  })
}

const rowKey = (profile, size) => `${profile}/${size}`

const groupAllSelected = (profile) => {
  const rows = tuneRows.value.filter((r) => r.profile === profile)
  return rows.length > 0 && rows.every((r) => r.selected)
}

const toggleGroup = (profile) => {
  const rows = tuneRows.value.filter((r) => r.profile === profile)
  const next = !groupAllSelected(profile)
  rows.forEach((r) => {
    r.selected = next
  })
}

const buildTuneRows = (mode) => {
  const presets = dsPresetsFor(mode)
  tuneRows.value = presets.map((p) => ({
    key: rowKey(p.profile, p.size),
    profile: p.profile,
    profileLabel: dsProfileLabel(p.profile),
    size: p.size,
    sizeLabel: dsSizeLabel(p.size),
    title: p.title,
    description: p.description,
    costIndex: p.cost_index,
    costLabel: p.cost_label,
    costHint: p.cost_hint,
    isRecommendDefault: !!p.default,
    // 四类全部选中，一次性统一导入
    selected: true,
    baseSpec: cloneSpec(p.spec),
    spec: cloneSpec(p.spec),
  }))
  const nextDefaults = {}
  dsBuiltinProfiles().forEach((p) => {
    const recommend =
      presets.find((x) => x.profile === p.value && x.default) ||
      presets.find((x) => x.profile === p.value && x.size === 'medium') ||
      presets.find((x) => x.profile === p.value)
    if (recommend) nextDefaults[p.value] = rowKey(recommend.profile, recommend.size)
  })
  defaultByProfile.value = nextDefaults
}

const startImportWizard = () => {
  view.value = 'pick-mode'
  wizardMode.value = ''
  tuneRows.value = []
  cpuScale.value = 1
  memoryScale.value = 1
  selectedKeys.value = []
}

const cancelWizard = () => {
  view.value = 'list'
}

const pickMode = (mode) => {
  wizardMode.value = mode
  buildTuneRows(mode)
  view.value = 'tune'
}

const applyScaleToAll = async () => {
  scaling.value = true
  try {
    for (const row of tuneRows.value) {
      if (!row.selected) continue
      const resp = await API.mdeploy.PreviewDeploySpecScale({
        deploy_mode: wizardMode.value,
        spec: cloneSpec(row.baseSpec),
        cpu_scale: cpuScale.value,
        memory_scale: memoryScale.value,
      })
      const next = resp?.spec || cloneSpec(row.baseSpec)
      next.cost_index = row.baseSpec.cost_index
      next.cost_label = row.baseSpec.cost_label
      row.spec = next
    }
    Message.success('已按比例更新勾选项，成本指数仍按尺码展示')
  } catch (e) {
    Message.error(e?.message || '缩放失败')
  } finally {
    scaling.value = false
  }
}

const resetAllDrafts = () => {
  cpuScale.value = 1
  memoryScale.value = 1
  tuneRows.value.forEach((row) => {
    row.spec = cloneSpec(row.baseSpec)
  })
}

const confirmImport = async () => {
  const rows = selectedTuneRows.value
  if (!rows.length) {
    Message.warning('请至少勾选一条规格')
    return
  }
  const profiles = new Set(rows.map((r) => r.profile))
  const missing = dsBuiltinProfiles()
    .map((p) => p.value)
    .filter((v) => !profiles.has(v))
  if (missing.length) {
    Message.warning(`请保留四类规格（还缺：${missing.map(dsProfileLabel).join('、')}）`)
    return
  }
  const nextDefaults = { ...defaultByProfile.value }
  for (const profile of profiles) {
    const inProfile = rows.filter((r) => r.profile === profile)
    const cur = nextDefaults[profile]
    if (!inProfile.some((r) => r.key === cur)) {
      const fallback =
        inProfile.find((r) => r.size === 'medium') || inProfile[0]
      if (fallback) nextDefaults[profile] = fallback.key
    }
  }
  defaultByProfile.value = nextDefaults
  view.value = 'progress'
  progressDone.value = false
  progressRatio.value = 0
  progressStatus.value = 'normal'
  progressLog.value = []
  progressText.value = `准备统一导入四类共 ${rows.length} 条…`

  let ok = 0
  for (let i = 0; i < rows.length; i++) {
    const row = rows[i]
    progressText.value = `正在导入 ${row.profileLabel} · ${row.sizeLabel}（${i + 1}/${rows.length}）`
    try {
      await API.mdeploy.ImportDeploySpec({
        environment_id: props.environmentId,
        deploy_mode: wizardMode.value,
        profile: row.profile,
        size: row.size,
        name: `${wizardMode.value}-${row.profile}-${row.size}`,
        display_name: `${row.profileLabel} · ${row.sizeLabel}`,
        description: row.costHint || row.description,
        spec: cloneSpec(row.spec),
        from_preset: `${wizardMode.value}/${row.profile}/${row.size}`,
        is_default: row.key === defaultByProfile.value[row.profile],
        overwrite: importOverwrite.value,
      })
      ok += 1
      progressLog.value.push({
        text: `✓ ${row.profileLabel} · ${row.sizeLabel}（${row.costLabel}）`,
        ok: true,
      })
    } catch (e) {
      progressLog.value.push({
        text: `✗ ${row.profileLabel} · ${row.sizeLabel}：${e?.message || '失败'}`,
        ok: false,
      })
      progressStatus.value = 'warning'
    }
    progressRatio.value = (i + 1) / rows.length
  }
  progressDone.value = true
  progressText.value =
    ok === rows.length ? `四类全部导入完成（${ok}/${rows.length}）` : `部分完成（${ok}/${rows.length}）`
  if (ok === rows.length) progressStatus.value = 'success'
  await reload()
}

const finishImport = () => {
  view.value = 'list'
}

const reload = async () => {
  if (!props.environmentId) return
  loading.value = true
  try {
    const resp = await API.mdeploy.DeploySpecList({
      environment_id: props.environmentId,
      profile: filterProfile.value || undefined,
      page_size: 200,
      page_number: 1,
    })
    items.value = resp?.items || []
    // 清理已不存在的勾选
    const ids = new Set(items.value.map((i) => i.id))
    selectedKeys.value = selectedKeys.value.filter((k) => ids.has(k))
  } catch (e) {
    items.value = []
    selectedKeys.value = []
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const setDefault = async (record) => {
  try {
    await API.mdeploy.UpdateDeploySpec(record.id, { is_default: true })
    Message.success(`已设为「${dsProfileLabel(record.profile)}」类型默认`)
    reload()
  } catch (e) {
    Message.error(e?.message || '设置失败')
  }
}

const onDelete = async (record) => {
  try {
    await API.mdeploy.DeleteDeploySpec(record.id)
    Message.success('已删除')
    selectedKeys.value = selectedKeys.value.filter((k) => k !== record.id)
    reload()
  } catch (e) {
    Message.error(e?.message || '删除失败')
  }
}

const onBatchDelete = async () => {
  const keys = [...selectedKeys.value]
  if (!keys.length) {
    Message.warning('请先勾选要删除的规格')
    return
  }
  batchDeleting.value = true
  let ok = 0
  const failed = []
  try {
    for (const id of keys) {
      try {
        await API.mdeploy.DeleteDeploySpec(id)
        ok += 1
      } catch (e) {
        failed.push(e?.message || id)
      }
    }
    if (failed.length === 0) {
      Message.success(`已删除 ${ok} 条规格`)
    } else {
      Message.warning(`删除完成：成功 ${ok}，失败 ${failed.length}`)
    }
    selectedKeys.value = []
    await reload()
  } finally {
    batchDeleting.value = false
  }
}

onMounted(async () => {
  await ensureDeploySpecCatalog()
  await reload()
})

watch(
  () => props.environmentId,
  () => {
    view.value = 'list'
    selectedKeys.value = []
    filterProfile.value = undefined
    reload()
  },
)

defineExpose({ reload })
</script>

<style scoped>
.ds-empty {
  padding: 48px 16px;
  text-align: center;
}
.ds-empty :deep(.arco-empty-description) {
  margin-bottom: 16px;
}
.ds-wizard-head {
  margin-bottom: 16px;
}
.ds-wizard-title {
  margin: 8px 0 6px;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}
.ds-wizard-desc {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.ds-mode-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
}
.ds-mode-card {
  text-align: left;
  padding: 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
  cursor: pointer;
  border-radius: 0;
}
.ds-mode-card:hover {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
}
.ds-mode-card-title {
  font-weight: 600;
  margin-bottom: 6px;
}
.ds-mode-card-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.ds-cost-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-bottom: 12px;
  font-size: 12px;
  color: var(--color-text-3);
}
.ds-cost-chip {
  padding: 2px 8px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}
.ds-scale-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  font-size: 13px;
}
.ds-tune-groups {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.ds-profile-group {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.ds-profile-group-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 12px;
}
.ds-profile-title {
  margin: 0 0 4px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}
.ds-profile-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.45;
}
.ds-tune-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.ds-tune-card {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: #fff;
}
.ds-tune-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.ds-tune-name {
  font-weight: 600;
  margin-right: 8px;
}
.ds-cost-block {
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}
.cost-bar {
  color: rgb(var(--primary-6));
  letter-spacing: 1px;
}
.cost-label,
.cost-text {
  color: var(--color-text-1);
  font-weight: 600;
}
.ds-tune-desc {
  margin: 8px 0 10px;
  font-size: 12px;
  color: var(--color-text-3);
}
.ds-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}
.ds-wizard-actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 12px;
  margin-top: 20px;
  flex-wrap: wrap;
}
.ds-progress-log {
  margin: 16px 0 0;
  padding: 0;
  list-style: none;
  font-size: 13px;
}
.ds-progress-log li {
  padding: 4px 0;
}
.ds-progress-log li.is-err {
  color: rgb(var(--danger-6));
}
.ds-ops {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  flex-wrap: nowrap;
  white-space: nowrap;
}
.name-link {
  color: rgb(var(--primary-6));
  text-decoration: none;
}
.name-link:hover {
  text-decoration: underline;
}
.actions-more-trigger {
  padding: 0 4px;
}
.ds-edit-form {
  width: 100%;
  box-sizing: border-box;
}
.ds-edit-form :deep(.arco-form-item),
.ds-edit-form :deep(.arco-form-item-wrapper-col),
.ds-edit-form :deep(.arco-form-item-content-wrapper),
.ds-edit-form :deep(.arco-form-item-content) {
  width: 100%;
}
.ds-edit-form :deep(.arco-input-wrapper),
.ds-edit-form :deep(.arco-textarea-wrapper),
.ds-edit-form :deep(.arco-input-number) {
  width: 100%;
}
.ds-edit-spin {
  display: block;
  width: 100%;
}
.ds-edit-spin :deep(.arco-spin-children) {
  width: 100%;
}
:deep(.ds-edit-modal) {
  width: min(840px, calc(100vw - 32px)) !important;
  max-width: calc(100vw - 32px);
}
:deep(.ds-edit-modal .arco-modal-body) {
  padding-top: 8px;
}
.ds-edit-fields {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 20px;
}
.ds-edit-fields :deep(.arco-form-item) {
  margin-bottom: 12px;
}
.ds-edit-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.ds-edit-cost {
  font-size: 12px;
  color: var(--color-text-3);
}
.ds-edit-switches {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}
.ds-edit-section-title {
  margin: 4px 0 4px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}
.ds-edit-section-hint {
  margin: 0 0 10px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}
.muted {
  color: var(--color-text-3);
  font-size: 12px;
}
@media (max-width: 900px) {
  .ds-fields,
  .ds-edit-fields {
    grid-template-columns: 1fr;
  }
}
</style>

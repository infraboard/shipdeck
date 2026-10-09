<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">新建全链路发布</h1>
            <a-tag color="purple" size="medium">全链路</a-tag>
          </div>
          <p class="detail-hero-desc">
            一次为多个服务开发布会话，共用同一个发布标记。创建后到工作台：各成员会话部署 / 切流 / 验证 → 办结（入口会话仍在时自动写入 x-release-tag）。
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="mdeploy.release:write"
            :disabled="!!submitBlockReason"
            :block-reason="submitBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                创建全链路发布
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form ref="formRef" :model="form" layout="vertical" class="deploy-unit-form">
            <a-alert type="info" class="wizard-tip" :show-icon="true">
              <div class="wizard-tip-title">怎么用这张表</div>
              <ol class="wizard-tip-steps">
                <li>选环境与会话类型（金丝雀 / 蓝绿分批）</li>
                <li>至少加 2 个「服务 + 泳道」成员；可选模板预填顺序与阶段</li>
                <li>建议指定一个入口成员；办结时若会话仍在会自动写入 x-release-tag</li>
                <li>创建后进入工作台，按成员「看会话」推进，全部验证后再办结</li>
              </ol>
            </a-alert>

            <div class="form-grid">
              <a-form-item
                label="链路模板"
                field="link_template"
                class="is-full"
                tooltip="可选。用模板预填成员槽位的顺序与阶段（如入口→核心），仍需手选服务与泳道。"
              >
                <a-select
                  v-model="selectedTemplateId"
                  placeholder="可选：从模板填充成员顺序与阶段"
                  allow-clear
                  @change="applyLinkTemplate"
                >
                  <a-option
                    v-for="tpl in linkTemplates"
                    :key="tpl.id"
                    :value="tpl.id"
                    :label="tpl.name"
                  />
                </a-select>
                <template v-if="activeTemplateDesc" #extra>
                  {{ activeTemplateDesc }}
                </template>
              </a-form-item>
            </div>

            <div class="form-section-head">
              <div class="form-section-title">1. 作用域</div>
              <p class="form-section-desc">先定环境与发布策略；名称建议带版本或业务含义，方便在列表识别。</p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="名称"
                field="name"
                class="is-full"
                tooltip="列表与工作台标题。建议简短可读，例如「v2.3.0 全链路金丝雀」。"
              >
                <a-input v-model="form.name" placeholder="如 v2.3.0 全链路金丝雀" allow-clear />
              </a-form-item>
              <a-form-item
                label="环境"
                field="environment_id"
                class="is-full"
                tooltip="全链路成员必须落在同一环境。"
                :rules="[{ required: true, message: '请选择环境' }]"
              >
                <EnvSelectField v-model="form.environment_id" placeholder="选择环境" @change="onEnvChange" />
              </a-form-item>
              <a-form-item
                label="会话类型"
                field="session_type"
                tooltip="所有成员会话共用同一类型：金丝雀 / 蓝绿分批。日常直发、灰度滚动（A/B 对等双槽）请用单服务发布会话，不要开全链路。"
                :rules="[{ required: true, message: '请选择会话类型' }]"
              >
                <a-select v-model="form.session_type" placeholder="金丝雀 / 蓝绿分批" @change="onSessionTypeChange">
                  <a-option
                    v-for="opt in sessionTypeOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  />
                </a-select>
              </a-form-item>
              <a-form-item label="备注" field="remark" class="is-full" tooltip="可选说明，会显示在工作台备注区。">
                <a-input v-model="form.remark" placeholder="可选" allow-clear />
              </a-form-item>
            </div>

            <div class="form-section-head">
              <div class="form-section-title">2. 成员列表</div>
              <p class="form-section-desc">
                每个成员 = 一个服务 + 一条泳道，创建后对应独立发布会话。至少 2 个；顺序 &gt; 0 为软约束（仅提示先后）。
              </p>
            </div>
            <a-table :data="form.lanes" :pagination="false" size="small" class="lane-table">
              <template #columns>
                <a-table-column title="服务" data-index="service_id">
                  <template #cell="{ record, rowIndex }">
                    <a-select
                      v-model="record.service_id"
                      placeholder="选择服务"
                      allow-search
                      :loading="unitsLoading"
                      @change="() => onLaneServiceChange(rowIndex)"
                    >
                      <a-option
                        v-for="svc in serviceOptions"
                        :key="svc.service_id"
                        :value="svc.service_id"
                        :label="svc.label"
                      />
                    </a-select>
                  </template>
                </a-table-column>
                <a-table-column title="泳道" data-index="lane_id">
                  <template #cell="{ record }">
                    <a-select
                      v-model="record.lane_id"
                      placeholder="选择泳道"
                      allow-search
                      :disabled="!record.service_id"
                      @change="syncEntryFromTemplate"
                    >
                      <a-option
                        v-for="lane in laneOptionsForService(record.service_id)"
                        :key="lane.lane_id"
                        :value="lane.lane_id"
                        :label="laneLabel(lane)"
                      />
                    </a-select>
                  </template>
                </a-table-column>
                <a-table-column title="顺序" data-index="order" :width="88">
                  <template #cell="{ record }">
                    <a-input-number v-model="record.order" :min="0" :max="99" placeholder="0" />
                  </template>
                </a-table-column>
                <a-table-column title="阶段" data-index="phase" :width="120">
                  <template #cell="{ record }">
                    <a-select v-model="record.phase" placeholder="可选" allow-clear allow-create>
                      <a-option
                        v-for="opt in phaseOptions"
                        :key="opt.value"
                        :value="opt.value"
                        :label="opt.label"
                      />
                    </a-select>
                  </template>
                </a-table-column>
                <a-table-column title="" :width="72">
                  <template #cell="{ rowIndex }">
                    <a-button
                      type="text"
                      status="danger"
                      :disabled="form.lanes.length <= 2"
                      @click="removeLane(rowIndex)"
                    >
                      移除
                    </a-button>
                  </template>
                </a-table-column>
              </template>
            </a-table>
            <a-button type="outline" long class="add-lane-btn" :disabled="!form.environment_id" @click="addLane">
              <template #icon><icon-plus /></template>
              添加成员
            </a-button>

            <div class="form-section-head">
              <div class="form-section-title">3. 入口网关（建议配置）</div>
              <p class="form-section-desc">
                指定流量先进来的成员。会话仍进行时可同步 x-release-tag；办结时若还能注入会自动写入，办结后清理。灰度白名单 Header 在各成员会话内操作。
              </p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="入口成员"
                field="entry_member_key"
                class="is-full"
                tooltip="从已选成员中指定。不配入口则办结不要求网关染色，但带标流量可能无法进旁路。"
              >
                <a-select
                  v-model="entryMemberKey"
                  placeholder="从已选成员中指定入口"
                  allow-clear
                  :disabled="entryMemberOptions.length === 0"
                >
                  <a-option
                    v-for="opt in entryMemberOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  />
                </a-select>
              </a-form-item>
            </div>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import EnvSelectField from '@/components/EnvSelectField.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  deployUnitReleaseShapeLabel,
  ensureDeployUnitCatalog,
} from '@/utils/deployUnit'
import {
  ensureReleaseProgramCatalog,
  findReleaseProgramLinkTemplate,
  RELEASE_PROGRAM_LINK_TEMPLATES,
  RELEASE_PROGRAM_PHASE_OPTIONS,
} from '@/utils/releaseProgram'
import {
  ensureReleaseSessionCatalog,
  laneHasSlotPair,
  laneMultiSlotMode,
  releaseSessionTypeLabel,
} from '@/utils/releaseSession'

const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ReleaseProgramList' })
const formRef = ref(null)
const submitting = ref(false)
const unitsLoading = ref(false)
const envUnits = ref([])
const serviceNameMap = ref(new Map())

const form = reactive({
  name: '',
  environment_id: undefined,
  session_type: 'canary',
  remark: '',
  entry_service_id: '',
  entry_lane_id: '',
  lanes: [
    { service_id: '', lane_id: '', order: 0, phase: '' },
    { service_id: '', lane_id: '', order: 0, phase: '' },
  ],
})

const phaseOptions = RELEASE_PROGRAM_PHASE_OPTIONS
const linkTemplates = RELEASE_PROGRAM_LINK_TEMPLATES
const selectedTemplateId = ref('')

const activeTemplateDesc = computed(() => {
  const tpl = findReleaseProgramLinkTemplate(selectedTemplateId.value)
  return tpl?.description || ''
})

const submitBlockReason = computed(() => {
  if (!form.environment_id) return '请选择环境'
  const filled = form.lanes.filter((l) => l.service_id && l.lane_id)
  if (filled.length < 2) return '请至少配置 2 个有效成员（服务 + 泳道）'
  return ''
})

const applyLinkTemplate = (templateId) => {
  if (!templateId) return
  const tpl = findReleaseProgramLinkTemplate(templateId)
  if (!tpl) return
  if (tpl.default_session_type) {
    form.session_type = tpl.default_session_type
  }
  form.lanes = (tpl.members || []).map((m) => ({
    service_id: '',
    lane_id: '',
    order: Number(m.order) || 0,
    phase: m.phase || '',
  }))
  if (form.lanes.length < 2) {
    while (form.lanes.length < 2) {
      form.lanes.push({ service_id: '', lane_id: '', order: 0, phase: '' })
    }
  }
  form.entry_service_id = ''
  form.entry_lane_id = ''
}

const syncEntryFromTemplate = () => {
  const tpl = findReleaseProgramLinkTemplate(selectedTemplateId.value)
  const entryPhase = tpl?.entry_phase
  if (!entryPhase || form.entry_service_id) return
  const matches = form.lanes.filter(
    (l) => l.phase === entryPhase && String(l.service_id || '').trim() && String(l.lane_id || '').trim(),
  )
  if (matches.length !== 1) return
  form.entry_service_id = matches[0].service_id
  form.entry_lane_id = matches[0].lane_id
}

const memberKey = (serviceId, laneId) => `${serviceId}\0${laneId}`

const entryMemberKey = computed({
  get() {
    const sid = String(form.entry_service_id || '').trim()
    const lid = String(form.entry_lane_id || '').trim()
    if (!sid || !lid) return undefined
    return memberKey(sid, lid)
  },
  set(key) {
    if (!key) {
      form.entry_service_id = ''
      form.entry_lane_id = ''
      return
    }
    const [sid, lid] = String(key).split('\0')
    form.entry_service_id = sid || ''
    form.entry_lane_id = lid || ''
  },
})

const entryMemberOptions = computed(() =>
  form.lanes
    .map((l) => ({
      service_id: String(l.service_id || '').trim(),
      lane_id: String(l.lane_id || '').trim(),
    }))
    .filter((l) => l.service_id && l.lane_id)
    .map((l) => ({
      value: memberKey(l.service_id, l.lane_id),
      label: `${serviceNameMap.value.get(l.service_id) || l.service_id} / ${l.lane_id}`,
    })),
)

const sessionTypeOptions = computed(() =>
  ['canary', 'blue_green'].map((value) => ({
    value,
    label: releaseSessionTypeLabel(value),
  })),
)

const serviceOptions = computed(() => {
  const map = new Map()
  for (const u of envUnits.value) {
    const sid = String(u.service_id || '').trim()
    if (!sid || map.has(sid)) continue
    map.set(sid, {
      service_id: sid,
      label: serviceNameMap.value.get(sid) || sid,
    })
  }
  return [...map.values()].sort((a, b) => a.label.localeCompare(b.label))
})

const laneMatchesSessionType = (lane, sessionType) => {
  const units = lane?.units || []
  const shapes = new Set(units.map((u) => String(u.release_shape || '').trim()).filter(Boolean))
  const mode = laneMultiSlotMode(units)
  switch (sessionType) {
    case 'blue_green':
      return shapes.has('blue_green')
    case 'canary':
      return shapes.has('multi_slot') && mode === 'canary'
    case 'slot_rollout':
      return shapes.has('multi_slot') && mode === 'slot_rollout'
    case 'gray':
      return shapes.has('multi_slot') && laneHasSlotPair(units)
    default:
      return false
  }
}

const lanesByService = computed(() => {
  const out = new Map()
  for (const u of envUnits.value) {
    const sid = String(u.service_id || '').trim()
    const lid = String(u.lane_id || '').trim()
    if (!sid || !lid) continue
    if (!out.has(sid)) out.set(sid, new Map())
    const laneMap = out.get(sid)
    if (!laneMap.has(lid)) laneMap.set(lid, { lane_id: lid, units: [] })
    laneMap.get(lid).units.push(u)
  }
  return out
})

const laneOptionsForService = (serviceId) => {
  const sid = String(serviceId || '').trim()
  if (!sid) return []
  const laneMap = lanesByService.value.get(sid)
  if (!laneMap) return []
  return [...laneMap.values()]
    .filter((lane) => laneMatchesSessionType(lane, form.session_type))
    .sort((a, b) => a.lane_id.localeCompare(b.lane_id))
}

const laneLabel = (lane) => {
  const n = lane?.units?.length || 0
  const shapes = [...new Set((lane.units || []).map((u) => deployUnitReleaseShapeLabel(u.release_shape)))]
  return `${lane.lane_id}（${n} 单元 · ${shapes.join('/') || '-'}）`
}

const loadServiceNames = async () => {
  const svcMap = new Map()
  try {
    const appResp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    await Promise.all(
      (appResp?.items || []).map(async (app) => {
        const svcResp = await API.flow.AppServiceList(app.id, { page_size: 500, page_number: 1 })
        for (const svc of svcResp?.items || []) {
          svcMap.set(svc.id, svc.display_name || svc.name || svc.id)
        }
      }),
    )
  } catch {
    /* ignore */
  }
  serviceNameMap.value = svcMap
}

const loadEnvUnits = async () => {
  envUnits.value = []
  form.lanes.forEach((lane) => {
    lane.service_id = ''
    lane.lane_id = ''
  })
  form.entry_service_id = ''
  form.entry_lane_id = ''
  if (!form.environment_id) return
  unitsLoading.value = true
  try {
    const resp = await API.mdeploy.DeployUnitList({
      environment_id: form.environment_id,
      page_size: 500,
    })
    envUnits.value = resp?.items || []
  } finally {
    unitsLoading.value = false
  }
}

const onEnvChange = () => loadEnvUnits()
const onSessionTypeChange = () => {
  form.lanes.forEach((lane) => {
    lane.lane_id = ''
  })
  form.entry_service_id = ''
  form.entry_lane_id = ''
}

const onLaneServiceChange = (rowIndex) => {
  form.lanes[rowIndex].lane_id = ''
  syncEntryFromTemplate()
}

const addLane = () => {
  form.lanes.push({ service_id: '', lane_id: '', order: 0, phase: '' })
}

const removeLane = (rowIndex) => {
  if (form.lanes.length <= 2) return
  const removed = form.lanes[rowIndex]
  form.lanes.splice(rowIndex, 1)
  if (
    removed.service_id === form.entry_service_id &&
    removed.lane_id === form.entry_lane_id
  ) {
    form.entry_service_id = ''
    form.entry_lane_id = ''
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const err = await formRef.value?.validate()
  if (err) return
  const lanes = form.lanes
    .map((l) => ({
      service_id: String(l.service_id || '').trim(),
      lane_id: String(l.lane_id || '').trim(),
      order: Number(l.order) || 0,
      phase: String(l.phase || '').trim(),
    }))
    .filter((l) => l.service_id && l.lane_id)
  if (lanes.length < 2) {
    Message.warning('请至少配置 2 个有效成员')
    return
  }
  const keys = new Set(lanes.map((l) => `${l.service_id}\0${l.lane_id}`))
  if (keys.size !== lanes.length) {
    Message.warning('存在重复的服务 + 泳道组合')
    return
  }
  submitting.value = true
  try {
    const resp = await API.mdeploy.ReleaseProgramCreate({
      name: form.name,
      environment_id: form.environment_id,
      session_type: form.session_type,
      remark: form.remark,
      entry_service_id: form.entry_service_id,
      entry_lane_id: form.entry_lane_id,
      members: lanes,
    })
    Message.success('全链路发布已创建')
    if (resp?.id) {
      router.replace({ name: 'ReleaseProgramDetail', params: { id: resp.id } })
    } else {
      goBack()
    }
  } catch (e) {
    Message.error(e?.message || '创建失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([
    ensureReleaseProgramCatalog(),
    ensureReleaseSessionCatalog(),
    ensureDeployUnitCatalog(),
    loadServiceNames(),
  ])
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.wizard-tip {
  margin-bottom: 20px;
}

.wizard-tip-title {
  font-weight: 600;
  margin-bottom: 6px;
}

.wizard-tip-steps {
  margin: 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
}

.form-section-head {
  margin: 8px 0 12px;
}

.form-section-title {
  font-weight: 600;
  font-size: 15px;
}

.form-section-desc {
  margin: 4px 0 0;
  color: var(--color-text-3);
  font-size: 13px;
}

.lane-table {
  margin-bottom: 12px;
}

.add-lane-btn {
  margin-top: 4px;
}

.submit-hint {
  color: var(--color-text-3);
  font-size: 12px;
  max-width: 200px;
  line-height: 1.4;
}
</style>

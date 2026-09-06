<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading || submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ editMode ? '编辑链路模板' : '新建链路模板' }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'purple'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">
            定义成员槽位的顺序、阶段与角色说明；创建全链路发布时选择模板即可填充，再为各槽位选择具体服务与泳道。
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
                {{ editMode ? '保存' : '创建' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form ref="formRef" :model="form" layout="vertical" class="deploy-unit-form">
            <div class="form-grid">
              <a-form-item
                label="名称"
                field="name"
                class="is-full"
                :rules="[{ required: true, message: '请填写名称' }]"
              >
                <a-input v-model="form.name" placeholder="如 分层三阶段金丝雀" allow-clear />
              </a-form-item>
              <a-form-item label="描述" field="description" class="is-full">
                <a-textarea
                  v-model="form.description"
                  placeholder="说明适用场景、顺序约束等"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
              </a-form-item>
              <a-form-item
                label="默认会话类型"
                field="default_session_type"
                :rules="[{ required: true, message: '请选择会话类型' }]"
              >
                <a-select v-model="form.default_session_type" placeholder="canary / gray / 蓝绿">
                  <a-option
                    v-for="opt in sessionTypeOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  />
                </a-select>
              </a-form-item>
              <a-form-item label="入口阶段" field="entry_phase">
                <a-select v-model="form.entry_phase" placeholder="可选，匹配成员 phase" allow-clear>
                  <a-option
                    v-for="opt in phaseOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  />
                </a-select>
                <template #extra>创建全链路发布时，可据此自动指定入口成员</template>
              </a-form-item>
            </div>

            <div class="form-section-head">
              <div class="form-section-title">成员槽位</div>
              <p class="form-section-desc">至少 2 个槽位；创建发布时再绑定具体服务与泳道。</p>
            </div>
            <a-table :data="form.members" :pagination="false" size="small" class="member-table">
              <template #columns>
                <a-table-column title="角色说明" data-index="role_label">
                  <template #cell="{ record }">
                    <a-input v-model="record.role_label" placeholder="如 基础服务" allow-clear />
                  </template>
                </a-table-column>
                <a-table-column title="顺序" data-index="order" :width="88">
                  <template #cell="{ record }">
                    <a-input-number v-model="record.order" :min="0" :max="99" />
                  </template>
                </a-table-column>
                <a-table-column title="阶段" data-index="phase" :width="140">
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
                      :disabled="form.members.length <= 2"
                      @click="removeMember(rowIndex)"
                    >
                      移除
                    </a-button>
                  </template>
                </a-table-column>
              </template>
            </a-table>
            <a-button type="outline" long class="add-member-btn" @click="addMember">
              <template #icon><icon-plus /></template>
              添加槽位
            </a-button>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft, IconPlus } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  ensureReleaseProgramCatalog,
  RELEASE_PROGRAM_PHASE_OPTIONS,
} from '@/utils/releaseProgram'
import { ensureReleaseSessionCatalog, releaseSessionTypeLabel } from '@/utils/releaseSession'

const route = useRoute()
const router = useRouter()
const templateId = computed(() => route.params.id)
const editMode = computed(() => Boolean(templateId.value))
const { goBack } = useFootprintBack({ name: 'ReleaseProgramLinkTemplateList' })

const formRef = ref(null)
const loading = ref(false)
const submitting = ref(false)
const phaseOptions = RELEASE_PROGRAM_PHASE_OPTIONS

const form = reactive({
  name: '',
  description: '',
  default_session_type: 'canary',
  entry_phase: '',
  members: [
    { role_label: '', order: 0, phase: '' },
    { role_label: '', order: 0, phase: '' },
  ],
})

const sessionTypeOptions = computed(() =>
  ['canary', 'gray', 'blue_green'].map((value) => ({
    value,
    label: releaseSessionTypeLabel(value),
  })),
)

const submitBlockReason = computed(() => {
  if (!String(form.name || '').trim()) return '请填写名称'
  if (form.members.length < 2) return '请至少配置 2 个成员槽位'
  return ''
})

const addMember = () => {
  form.members.push({ role_label: '', order: 0, phase: '' })
}

const removeMember = (rowIndex) => {
  if (form.members.length <= 2) return
  form.members.splice(rowIndex, 1)
}

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const data = await API.mdeploy.ReleaseProgramLinkTemplateDetail(templateId.value)
    form.name = data?.name || ''
    form.description = data?.description || ''
    form.default_session_type = data?.default_session_type || 'canary'
    form.entry_phase = data?.entry_phase || ''
    form.members = (data?.members || []).map((m) => ({
      role_label: m.role_label || '',
      order: Number(m.order) || 0,
      phase: m.phase || '',
    }))
    if (form.members.length < 2) {
      while (form.members.length < 2) {
        form.members.push({ role_label: '', order: 0, phase: '' })
      }
    }
  } catch (e) {
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const buildPayload = () => ({
  name: String(form.name || '').trim(),
  description: String(form.description || '').trim(),
  default_session_type: form.default_session_type,
  entry_phase: String(form.entry_phase || '').trim(),
  members: form.members.map((m) => ({
    role_label: String(m.role_label || '').trim(),
    order: Number(m.order) || 0,
    phase: String(m.phase || '').trim(),
  })),
})

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.warning(submitBlockReason.value)
    return
  }
  const err = await formRef.value?.validate()
  if (err) return
  submitting.value = true
  try {
    const payload = buildPayload()
    if (editMode.value) {
      await API.mdeploy.ReleaseProgramLinkTemplateUpdate(templateId.value, payload)
      Message.success('已保存')
    } else {
      const resp = await API.mdeploy.ReleaseProgramLinkTemplateCreate(payload)
      Message.success('已创建')
      if (resp?.id) {
        router.replace({ name: 'ReleaseProgramLinkTemplateEdit', params: { id: resp.id } })
        return
      }
    }
    goBack()
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([ensureReleaseProgramCatalog(), ensureReleaseSessionCatalog()])
  await loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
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

.member-table {
  margin-bottom: 12px;
}

.add-member-btn {
  margin-top: 4px;
}
</style>

<template>
  <a-space wrap>
    <a-button @click="openAttachModal">关联公共配置</a-button>
    <a-button type="primary" @click="goCreatePrivateBlock">添加私有配置</a-button>
    <a-button @click="goConfigCopy">复制已有配置</a-button>
  </a-space>

  <a-modal
    v-model:visible="attachModalVisible"
    title="关联公共配置"
    :ok-loading="attachSaving"
    unmount-on-close
    width="560px"
    @ok="submitAttach"
  >
    <a-form :model="attachForm" layout="vertical">
      <a-form-item label="配置块" required>
        <a-select
          v-model="attachForm.config_block_id"
          allow-search
          :loading="availableLoading"
          placeholder="选择本环境可挂载的公共配置"
        >
          <a-option
            v-for="b in availableBlocks"
            :key="b.id"
            :value="b.id"
            :label="b.display_name || b.name"
          >
            <div class="attach-block-opt">
              <span>{{ b.display_name || b.name }}</span>
              <span class="option-muted">
                {{ configBlockKindLabel(b.kind) }} · {{ formatConfigBlockRevision(b.revision) }}
                <template v-if="b.kind === 'file'">
                  · {{ attachBlockMountHint(b) }}
                </template>
              </span>
            </div>
          </a-option>
        </a-select>
        <template v-if="selectedAttachBlock" #extra>
          <span v-if="selectedAttachBlock.kind === 'file'">
            {{ attachBlockMountExtra(selectedAttachBlock) }}
          </span>
          <span v-else>环境变量配置，关联后注入进程环境，无需挂载路径</span>
        </template>
      </a-form-item>
      <a-form-item label="备注">
        <a-input v-model="attachForm.remark" allow-clear />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import API from '@/api'
import {
  configBlockKindLabel,
  formatConfigBlockRevision,
  resolveConfigBlockFileEntries,
} from '@/utils/deployConfig'

const props = defineProps({
  unitId: {
    type: String,
    required: true,
  },
  environmentId: {
    type: String,
    default: '',
  },
  attachedBlockIds: {
    type: Array,
    default: () => [],
  },
  attachmentCount: {
    type: Number,
    default: 0,
  },
})

const emit = defineEmits(['attached'])

const router = useRouter()

const attachModalVisible = ref(false)
const attachSaving = ref(false)
const availableLoading = ref(false)
const availableBlocks = ref([])
const attachForm = reactive({
  config_block_id: undefined,
  remark: '',
})

const selectedAttachBlock = computed(() =>
  availableBlocks.value.find((b) => b.id === attachForm.config_block_id) || null,
)

const attachedSet = computed(() => new Set(props.attachedBlockIds || []))

const attachBlockMountHint = (block) => {
  const entries = resolveConfigBlockFileEntries(block)
  if (entries.length > 1) return `${entries.length} 个文件`
  return entries[0]?.mount_path || block.default_mount_path || '未设置路径'
}

const attachBlockMountExtra = (block) => {
  const entries = resolveConfigBlockFileEntries(block)
  if (entries.length > 1) {
    const paths = entries.map((e) => e.mount_path).filter(Boolean)
    if (!paths.length) return '该多文件配置块尚未设置挂载路径，请先在配置块编辑页补全。'
    return `多文件块将展开为 ${paths.length} 个挂载路径：${paths.join('、')}`
  }
  const path = entries[0]?.mount_path || block.default_mount_path || ''
  if (!path) return '该配置块未设置默认挂载路径，请先在配置块编辑页填写。'
  return `将使用配置块内默认挂载路径：${path}`
}

const validateAttachBlockMount = (block) => {
  if (!block || block.kind !== 'file') return true
  const entries = resolveConfigBlockFileEntries(block)
  if (entries.length > 1) {
    const missing = entries.some((e) => !String(e.mount_path || '').trim())
    if (missing) {
      Message.warning('该多文件配置块存在未填写的挂载路径，请先在配置块编辑页补全')
      return false
    }
    return true
  }
  const path = String(entries[0]?.mount_path || block.default_mount_path || '').trim()
  if (!path) {
    Message.warning('该配置块未设置默认挂载路径，请先在配置块编辑页填写')
    return false
  }
  return true
}

const openAttachModal = async () => {
  if (!props.unitId) return
  attachForm.config_block_id = undefined
  attachForm.remark = ''
  availableLoading.value = true
  attachModalVisible.value = true
  try {
    const resp = await API.mdeploy.ConfigBlocksAvailable({
      deploy_unit_id: props.unitId,
      page_size: 200,
      page_number: 1,
    })
    availableBlocks.value = (resp?.items || []).filter(
      (b) =>
        b.visibility === 'public' &&
        !attachedSet.value.has(b.id) &&
        b.status !== 'disabled',
    )
  } catch (e) {
    availableBlocks.value = []
    Message.error(e?.message || '加载可关联配置失败')
  } finally {
    availableLoading.value = false
  }
}

const submitAttach = async () => {
  if (!attachForm.config_block_id) {
    Message.warning('请选择配置块')
    return false
  }
  const hit = selectedAttachBlock.value
  if (!validateAttachBlockMount(hit)) return false
  attachSaving.value = true
  try {
    await API.mdeploy.CreateAttachment({
      deploy_unit_id: props.unitId,
      config_block_id: attachForm.config_block_id,
      enabled: true,
      sort_order: props.attachmentCount,
      remark: attachForm.remark || undefined,
    })
    Message.success('已关联')
    attachModalVisible.value = false
    emit('attached')
  } catch {
    return false
  } finally {
    attachSaving.value = false
  }
}

const goCreatePrivateBlock = () => {
  router.push({
    name: 'DeployUnitConfigBlockCreate',
    params: { id: props.unitId },
    query: props.environmentId ? { environment_id: props.environmentId } : undefined,
  })
}

const goConfigCopy = () => {
  router.push({ name: 'ConfigCopy', params: { id: props.unitId } })
}

defineExpose({
  openAttachModal,
  goCreatePrivateBlock,
  goConfigCopy,
})
</script>

<style scoped>
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.attach-block-opt {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}

.attach-block-opt .option-muted {
  margin-left: 0;
}
</style>

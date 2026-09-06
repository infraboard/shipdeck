<template>
  <a-modal
    :visible="visible"
    title="选择挂载路径"
    :width="480"
    unmount-on-close
    @cancel="emit('update:visible', false)"
    @ok="confirmSelect"
  >
    <p class="tree-hint">从常见目录结构中选择目标文件路径，仍可在输入框中手动修改。</p>
    <a-tree
      :data="treeData"
      :selected-keys="selectedKeys"
      block-node
      @select="onTreeSelect"
    />
  </a-modal>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { getMountPathTree } from '@/utils/mountPathPresets'

const props = defineProps({
  visible: { type: Boolean, default: false },
  format: { type: String, default: 'text' },
  modelValue: { type: String, default: '' },
})

const emit = defineEmits(['update:visible', 'select'])

const treeData = computed(() => getMountPathTree(props.format))
const selectedKeys = ref([])
const pendingPath = ref('')

const onTreeSelect = (keys, { node }) => {
  selectedKeys.value = keys
  if (node?.isLeaf) {
    pendingPath.value = String(node.key || '')
  }
}

const confirmSelect = () => {
  const path = pendingPath.value || selectedKeys.value[0]
  if (!path) return false
  emit('select', path)
  emit('update:visible', false)
  return true
}

watch(
  () => [props.visible, props.modelValue],
  ([vis, value]) => {
    if (!vis) return
    const path = String(value || '').trim()
    pendingPath.value = path
    selectedKeys.value = path ? [path] : []
  },
)
</script>

<style scoped>
.tree-hint {
  margin: 0 0 12px;
  font-size: 13px;
  color: var(--color-text-3);
}
</style>

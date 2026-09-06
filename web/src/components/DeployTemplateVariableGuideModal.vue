<template>
  <a-modal
    :visible="visible"
    title="系统变量说明"
    :width="840"
    :modal-style="{ maxWidth: 'calc(100vw - 32px)' }"
    :body-style="{ maxHeight: 'calc(100vh - 200px)', overflow: 'auto' }"
    modal-class="dt-var-guide-modal"
    unmount-on-close
    :footer="false"
    @update:visible="(v) => emit('update:visible', v)"
    @cancel="emit('update:visible', false)"
  >
    <p class="guide-intro">
      模版正文支持 Go template 语法。一个<strong>应用</strong>下可有多个<strong>服务</strong>：
      <code>.Service.*</code> 为部署主体，<code>.App.*</code> 为归属标注。点击下方「复制」获取
      <code>{{ varPlaceholderExample }}</code> 形式的占位符。
    </p>

    <div v-for="group in variableGroups" :key="group.key" class="var-guide-group">
      <h4 class="var-guide-group-title">{{ group.label }}</h4>
      <div class="var-guide-list">
        <div v-for="item in group.items" :key="item.path" class="var-guide-item">
          <div class="var-guide-item-main">
            <div class="var-guide-item-text">
              <div class="var-guide-item-head">
                <span class="var-guide-label">{{ item.label || item.path }}</span>
                <code class="var-guide-path">{{ item.path }}</code>
              </div>
              <p v-if="item.description" class="var-guide-desc">{{ item.description }}</p>
              <p v-if="item.example" class="var-guide-example">示例：{{ item.example }}</p>
            </div>
            <a-button type="outline" size="small" @click="copyVar(item.path)">
              <template #icon><icon-copy /></template>
              复制
            </a-button>
          </div>
        </div>
      </div>
    </div>
  </a-modal>
</template>

<script setup>
import { computed } from 'vue'
import { Message } from '@arco-design/web-vue'
import { IconCopy } from '@arco-design/web-vue/es/icon'
import { dtVariableGroups } from '@/utils/deployTemplate'

defineProps({
  visible: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible'])

const varPlaceholderExample = '{{ .Service.Name }}'

const variableGroups = computed(() => dtVariableGroups())

const copyVar = async (path) => {
  const snippet = `{{ ${path} }}`
  try {
    await navigator.clipboard.writeText(snippet)
    Message.success(`已复制 ${snippet}`)
  } catch {
    Message.error('复制失败，请手动选择复制')
  }
}
</script>

<style scoped>
.guide-intro {
  margin: 0 0 16px;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.6;
}
.guide-intro code {
  font-size: 12px;
}
.var-guide-group + .var-guide-group {
  margin-top: 18px;
}
.var-guide-group-title {
  margin: 0 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}
.var-guide-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.var-guide-item {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}
.var-guide-item-main {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}
.var-guide-item-text {
  min-width: 0;
  flex: 1;
}
.var-guide-item-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.var-guide-label {
  font-weight: 600;
  color: var(--color-text-1);
}
.var-guide-path {
  font-family: var(--font-family-mono, monospace);
  font-size: 12px;
  color: rgb(var(--primary-6));
  word-break: break-all;
}
.var-guide-desc,
.var-guide-example {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.var-guide-example {
  color: var(--color-text-2);
}
</style>

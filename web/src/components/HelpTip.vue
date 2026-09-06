<template>
  <a-tooltip :content="text" :position="position" content-class="devops-help-tip-content">
    <span
      class="help-tip"
      role="img"
      :aria-label="ariaLabel || text"
      @click.stop
    >
      <icon-question-circle />
    </span>
  </a-tooltip>
</template>

<script setup>
import { IconQuestionCircle } from '@arco-design/web-vue/es/icon'

/**
 * 字段旁轻量「？」提示：用于解释术语，不打断主流程。
 */
defineProps({
  text: { type: String, required: true },
  ariaLabel: { type: String, default: '' },
  position: { type: String, default: 'top' },
})
</script>

<style scoped>
.help-tip {
  display: inline-flex;
  align-items: center;
  margin-left: 4px;
  color: var(--color-text-3);
  cursor: help;
  vertical-align: -0.1em;
  font-size: 14px;
  line-height: 1;
}

.help-tip:hover {
  color: rgb(var(--primary-6));
}
</style>

<!-- tooltip 挂到 body，需非 scoped -->
<style>
.devops-help-tip-content {
  max-width: 360px;
  line-height: 1.5;
  white-space: normal;
  word-break: break-word;
}
</style>


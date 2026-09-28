<script setup>
/**
 * 仓库源码位置：可点则新开 blob:line；不能跳时 Tooltip 说明原因。
 */
import { computed } from 'vue'
import { Message } from '@arco-design/web-vue'
import { resolveSourceLink } from '@/utils/repoBrowse'

const props = defineProps({
  path: { type: String, default: '' },
  line: { type: Number, default: 0 },
  /** 展示文案；空则显示 path[:line] */
  label: { type: String, default: '' },
  repoUrl: { type: String, default: '' },
  gitSha: { type: String, default: '' },
  gitRef: { type: String, default: '' },
  repoBranch: { type: String, default: '' },
  servicePath: { type: String, default: '' },
  disabledReason: { type: String, default: '' },
})

const link = computed(() =>
  resolveSourceLink({
    repoUrl: props.repoUrl,
    gitSha: props.gitSha,
    gitRef: props.gitRef,
    repoBranch: props.repoBranch,
    path: props.path,
    line: props.line,
    servicePath: props.servicePath,
  }),
)

const display = computed(() => {
  if (props.label) return props.label
  if (!props.path) return ''
  const path = link.value.relPath || props.path
  return props.line > 0 ? `${path}:${props.line}` : path
})

const canBrowse = computed(() => Boolean(link.value.url))
const reason = computed(() => {
  if (props.disabledReason) return props.disabledReason
  if (!props.repoUrl) return '应用未配置仓库地址（repo_url）'
  if (!link.value.ref) return '制品缺少 git_sha / git_ref，无法定位提交'
  if (!props.path) return '报告未包含源码路径'
  return '仓库地址无法识别，无法打开源码'
})

function open() {
  if (!link.value.url) {
    Message.warning(reason.value)
    return
  }
  window.open(link.value.url, '_blank', 'noopener,noreferrer')
}
</script>

<template>
  <span v-if="path || label" class="src-link-host">
    <a-tooltip v-if="!canBrowse" :content="reason">
      <span>
        <button type="button" class="src-link is-off" disabled :aria-label="reason">
          {{ display }}
        </button>
      </span>
    </a-tooltip>
    <button
      v-else
      type="button"
      class="src-link"
      :aria-label="`在仓库打开 ${display}`"
      :title="link.relPath ? `在仓库打开 · ${link.relPath}${line > 0 ? ':' + line : ''}` : `在仓库打开 · ${display}`"
      @click="open"
    >
      {{ display }}
    </button>
  </span>
</template>

<style scoped>
.src-link-host {
  display: inline;
}
.src-link {
  display: inline;
  min-width: 0;
  max-width: 100%;
  border: 0;
  background: none;
  padding: 0;
  margin: 0;
  white-space: normal;
  overflow-wrap: anywhere;
  word-break: break-word;
  font-family: ui-monospace, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.5;
  color: #722ed1;
  cursor: pointer;
  text-align: left;
}
.src-link:hover {
  text-decoration: underline;
}
.src-link:focus-visible {
  outline: 2px solid rgba(114, 46, 209, 0.45);
  outline-offset: 2px;
}
.src-link.is-off {
  color: var(--color-text-3);
  cursor: not-allowed;
  text-decoration: underline dotted;
}
</style>

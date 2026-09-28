<script setup>
/**
 * 修复建议文案：其中的 file:line 内联成仓库链接。
 */
import { computed } from 'vue'
import { splitTextSourceLocs } from '@/utils/repoBrowse'
import SourceLocLink from '@/components/SourceLocLink.vue'

const props = defineProps({
  text: { type: String, default: '' },
  knownPath: { type: String, default: '' },
  knownLine: { type: Number, default: 0 },
  repoUrl: { type: String, default: '' },
  gitSha: { type: String, default: '' },
  gitRef: { type: String, default: '' },
  repoBranch: { type: String, default: '' },
  servicePath: { type: String, default: '' },
  disabledReason: { type: String, default: '' },
})

const parts = computed(() =>
  splitTextSourceLocs(props.text, { path: props.knownPath, line: props.knownLine }),
)
</script>

<template>
  <span v-if="text" class="hint-with-locs">
    <template v-for="(seg, i) in parts" :key="i">
      <span v-if="seg.type === 'text'">{{ seg.text }}</span>
      <SourceLocLink
        v-else
        :path="seg.path"
        :line="seg.line"
        :repo-url="repoUrl"
        :git-sha="gitSha"
        :git-ref="gitRef"
        :repo-branch="repoBranch"
        :service-path="servicePath"
        :disabled-reason="disabledReason"
      />
    </template>
  </span>
</template>

<style scoped>
.hint-with-locs {
  overflow-wrap: anywhere;
  word-break: break-word;
}
</style>

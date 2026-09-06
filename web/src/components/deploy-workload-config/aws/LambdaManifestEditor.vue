<template>
  <div class="aws-json-editor">
    <p v-if="targetHint" class="aws-json-hint is-muted">{{ targetHint }}</p>
    <JsonCodeEditor v-model="manifestJson" :min-height="480" @validate="onValidate" />
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import JsonCodeEditor from '../shared/JsonCodeEditor.vue'

const props = defineProps({
  manifest: { type: String, default: '' },
  targetHint: { type: String, default: '' },
})

const emit = defineEmits(['update:manifest'])

const manifestJson = ref(props.manifest)

watch(
  () => props.manifest,
  (v) => {
    if (v !== manifestJson.value) manifestJson.value = v
  },
)

watch(manifestJson, (v) => emit('update:manifest', v))

const jsonOk = ref(true)
const onValidate = ({ ok }) => {
  jsonOk.value = ok
}

const yamlValid = computed(() => jsonOk.value)
defineExpose({ yamlValid })
</script>

<style scoped>
.aws-json-hint {
  margin: 0 0 8px;
  font-size: 12px;
}
</style>

<template>
  <div class="run-params-editor">
    <template v-if="mode === 'define'">
      <div v-if="!localParams.length" class="empty-hint">
        暂无运行参数。运行时可让用户填写 branch、env 等变量，供 when 表达式与步骤引用。
      </div>
      <div v-for="(item, index) in localParams" :key="index" class="define-row">
        <a-input v-model="item.name" placeholder="参数名" class="col-name" />
        <a-input v-model="item.name_desc" placeholder="说明" class="col-desc" />
        <a-select v-model="item.value_type" placeholder="类型" class="col-type">
          <a-option value="string">string</a-option>
          <a-option value="boolean">boolean</a-option>
          <a-option value="secret">secret</a-option>
        </a-select>
        <a-input v-model="item.value" placeholder="默认值" class="col-value" />
        <a-checkbox v-model="item.required">必填</a-checkbox>
        <a-button type="text" status="danger" @click="removeDefineRow(index)">
          删除
        </a-button>
      </div>
      <a-button type="outline" long @click="addDefineRow">
        <template #icon><icon-plus /></template>
        添加运行参数
      </a-button>
    </template>

    <template v-else>
      <div v-if="!visibleFields.length" class="empty-hint">该模板未声明运行参数</div>

      <template v-else-if="grouped">
        <section v-if="requiredFields.length" class="param-group">
          <header class="param-group-head">
            <span class="param-group-title">必填参数</span>
            <a-tag size="small" color="orangered">{{ requiredFields.length }}</a-tag>
          </header>
          <div class="param-group-body">
            <div v-for="item in requiredFields" :key="item.name" class="fill-row">
              <div class="fill-meta">
                <span class="fill-name">
                  {{ item.name }}
                  <span class="required-mark">*</span>
                </span>
                <span v-if="item.name_desc" class="fill-desc">{{ item.name_desc }}</span>
              </div>
              <SecretRefPicker
                v-if="item.value_type === 'secret'"
                :model-value="localValues[item.name]"
                :secrets="secrets"
                :loading="secretLoading"
                :expected-domain="expectedDomain"
                :resource-kind="resourceKind"
                @update:model-value="(v) => setValue(item.name, v)"
              />
              <a-select
                v-else-if="item.value_type === 'boolean'"
                :model-value="localValues[item.name]"
                :placeholder="item.example || `请选择 ${item.name}`"
                allow-clear
                @update:model-value="(v) => setValue(item.name, v)"
              >
                <a-option value="true">true</a-option>
                <a-option value="false">false</a-option>
              </a-select>
              <a-input
                v-else
                :model-value="localValues[item.name]"
                :placeholder="item.example || `请输入 ${item.name}`"
                allow-clear
                @update:model-value="(v) => setValue(item.name, v)"
              />
            </div>
          </div>
        </section>

        <section v-if="optionalFields.length" class="param-group is-optional">
          <button type="button" class="param-group-toggle" @click="optionalOpen = !optionalOpen">
            <span class="param-group-title">可选参数</span>
            <a-tag size="small">{{ optionalFields.length }}</a-tag>
            <span class="param-group-hint">{{ optionalOpen ? '收起' : '展开' }}</span>
            <icon-down class="param-group-chevron" :class="{ open: optionalOpen }" />
          </button>
          <div v-show="optionalOpen" class="param-group-body">
            <div v-for="item in optionalFields" :key="item.name" class="fill-row">
              <div class="fill-meta">
                <span class="fill-name">{{ item.name }}</span>
                <span v-if="item.name_desc" class="fill-desc">{{ item.name_desc }}</span>
              </div>
              <SecretRefPicker
                v-if="item.value_type === 'secret'"
                :model-value="localValues[item.name]"
                :secrets="secrets"
                :loading="secretLoading"
                :expected-domain="expectedDomain"
                :resource-kind="resourceKind"
                @update:model-value="(v) => setValue(item.name, v)"
              />
              <a-select
                v-else-if="item.value_type === 'boolean'"
                :model-value="localValues[item.name]"
                :placeholder="item.example || `请选择 ${item.name}`"
                allow-clear
                @update:model-value="(v) => setValue(item.name, v)"
              >
                <a-option value="true">true</a-option>
                <a-option value="false">false</a-option>
              </a-select>
              <a-input
                v-else
                :model-value="localValues[item.name]"
                :placeholder="item.example || `请输入 ${item.name}`"
                allow-clear
                @update:model-value="(v) => setValue(item.name, v)"
              />
            </div>
          </div>
        </section>
      </template>

      <template v-else>
        <div v-for="item in visibleFields" :key="item.name" class="fill-row">
          <div class="fill-meta">
            <span class="fill-name">
              {{ item.name }}
              <span v-if="item.required" class="required-mark">*</span>
            </span>
            <span v-if="item.name_desc" class="fill-desc">{{ item.name_desc }}</span>
          </div>
          <SecretRefPicker
            v-if="item.value_type === 'secret'"
            :model-value="localValues[item.name]"
            :secrets="secrets"
            :loading="secretLoading"
            :expected-domain="expectedDomain"
            :resource-kind="resourceKind"
            @update:model-value="(v) => setValue(item.name, v)"
          />
          <a-select
            v-else-if="item.value_type === 'boolean'"
            :model-value="localValues[item.name]"
            :placeholder="item.example || `请选择 ${item.name}`"
            allow-clear
            @update:model-value="(v) => setValue(item.name, v)"
          >
            <a-option value="true">true</a-option>
            <a-option value="false">false</a-option>
          </a-select>
          <a-input
            v-else
            :model-value="localValues[item.name]"
            :placeholder="item.example || `请输入 ${item.name}`"
            allow-clear
            @update:model-value="(v) => setValue(item.name, v)"
          />
        </div>
      </template>
    </template>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { IconDown, IconPlus } from '@arco-design/web-vue/es/icon'
import SecretRefPicker from '@/components/SecretRefPicker.vue'

const props = defineProps({
  mode: { type: String, default: 'fill' },
  fields: { type: Array, default: () => [] },
  modelValue: { type: [Array, Object], default: () => ({}) },
  secrets: { type: Array, default: () => [] },
  secretLoading: { type: Boolean, default: false },
  /** fill 模式下按必填/可选分组，可选默认折叠 */
  grouped: { type: Boolean, default: false },
  expectedDomain: { type: String, default: 'delivery' },
  resourceKind: { type: String, default: 'job' },
})

const emit = defineEmits(['update:modelValue'])

const localParams = ref([])
const localValues = ref({})
const optionalOpen = ref(false)

const visibleFields = computed(() =>
  (props.fields || []).filter((item) => item?.name && !item.is_hidden),
)

const requiredFields = computed(() => visibleFields.value.filter((item) => item.required))

const optionalFields = computed(() => visibleFields.value.filter((item) => !item.required))

const syncDefineFromProps = () => {
  localParams.value = (props.modelValue || []).map((item) => ({
    name: item?.name || '',
    name_desc: item?.name_desc || '',
    value_type: item?.value_type || 'string',
    value: item?.value != null ? String(item.value) : '',
    required: !!item?.required,
    is_hidden: !!item?.is_hidden,
    example: item?.example || '',
  }))
}

const syncFillFromProps = () => {
  localValues.value = { ...(props.modelValue || {}) }
}

watch(
  () => [props.mode, props.modelValue, props.fields],
  () => {
    if (props.mode === 'define') syncDefineFromProps()
    else syncFillFromProps()
  },
  { immediate: true, deep: true },
)

watch(
  () => [props.grouped, requiredFields.value.length, optionalFields.value.length],
  () => {
    if (props.grouped && !requiredFields.value.length && optionalFields.value.length) {
      optionalOpen.value = true
    }
  },
  { immediate: true },
)

watch(
  localParams,
  (rows) => {
    if (props.mode !== 'define') return
    emit(
      'update:modelValue',
      rows.map((item, index) => ({
        ...item,
        number: index + 1,
        name: String(item.name || '').trim(),
      })),
    )
  },
  { deep: true },
)

const setValue = (name, value) => {
  localValues.value = { ...localValues.value, [name]: value != null ? String(value) : '' }
  emit('update:modelValue', { ...localValues.value })
}

const addDefineRow = () => {
  localParams.value.push({
    name: '',
    name_desc: '',
    value_type: 'string',
    value: '',
    required: false,
    is_hidden: false,
  })
}

const removeDefineRow = (index) => {
  localParams.value.splice(index, 1)
}
</script>

<style scoped>
.run-params-editor {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.empty-hint {
  font-size: 13px;
  color: var(--color-text-3);
  line-height: 1.6;
}

.define-row {
  display: grid;
  grid-template-columns: 120px 1fr 100px 120px auto auto;
  gap: 8px;
  align-items: center;
}

.param-group {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.param-group-head,
.param-group-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 10px 12px;
  margin: 0;
  border: none;
  background: var(--color-fill-1);
  text-align: left;
  cursor: default;
}

.param-group-toggle {
  cursor: pointer;
}

.param-group-toggle:hover {
  background: var(--color-fill-2);
}

.param-group-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.param-group-hint {
  margin-left: auto;
  font-size: 12px;
  color: var(--color-text-3);
}

.param-group-chevron {
  font-size: 12px;
  color: var(--color-text-3);
  transition: transform 0.15s ease;
}

.param-group-chevron.open {
  transform: rotate(180deg);
}

.param-group-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  border-top: 1px solid var(--color-border-2);
}

.fill-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.fill-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.fill-name {
  font-size: 13px;
  font-weight: 500;
}

.fill-desc {
  font-size: 12px;
  color: var(--color-text-3);
}

.required-mark {
  color: rgb(var(--danger-6));
  margin-left: 2px;
}

@media (max-width: 960px) {
  .define-row {
    grid-template-columns: 1fr;
  }
}
</style>

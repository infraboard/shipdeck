<template>
  <aside class="node-config">
    <div v-if="!node" class="node-config-empty">
      <a-empty description="选中画布中的插件节点后，在此配置步骤" />
    </div>
    <template v-else>
      <div class="node-config-head">
        <h3>步骤配置</h3>
        <a-button type="text" status="danger" @click="emit('remove', node.id)">
          移除
        </a-button>
      </div>
      <a-form layout="vertical" class="node-config-form">
        <a-form-item label="节点名称" required>
          <a-input :model-value="node.data.node_name || node.id" disabled />
          <template #extra>DAG 节点 ID，连线依赖使用此名称</template>
        </a-form-item>
        <a-form-item label="引用插件">
          <a-input :model-value="node.data.ref_job_name" disabled />
        </a-form-item>
        <a-form-item label="展示名">
          <a-input
            :model-value="node.data.display_name"
            @update:model-value="(v) => patch({ display_name: v })"
          />
        </a-form-item>
        <a-form-item
          label="Agent 环境 (env_name)"
          required
          extra="调度时按 agent_lable.env_name 匹配在线 Agent"
        >
          <AgentEnvField
            :model-value="node.data.env_name || ''"
            @update:model-value="(v) => patch({ env_name: v || '' })"
          />
        </a-form-item>
        <a-form-item label="失败策略">
          <a-select
            :model-value="node.data.on_failure_policy || (node.data.ignore_error ? 'continue' : 'block')"
            placeholder="继承插件默认"
            allow-clear
            @change="(v) => patchFailurePolicy(v)"
          >
            <a-option value="block">阻断</a-option>
            <a-option value="continue">继续</a-option>
            <a-option value="pause">暂停审核</a-option>
          </a-select>
          <template #extra>覆盖插件默认；继续 ≈ 原「忽略错误」</template>
        </a-form-item>
        <a-form-item label="执行条件 when_condition">
          <a-input
            :model-value="node.data.when_condition"
            placeholder="如 always / deps.x.status == 'success'"
            allow-clear
            @update:model-value="(v) => patch({ when_condition: v || '' })"
          />
        </a-form-item>
        <a-divider orientation="left">入参覆盖</a-divider>
        <div v-if="paramEntries.length" class="param-list">
          <div v-for="key in paramEntries" :key="key" class="param-row">
            <label>{{ key }}</label>
            <a-input
              :model-value="node.data.input_params?.[key] ?? ''"
              allow-clear
              @update:model-value="(v) => patchParam(key, v)"
            />
          </div>
        </div>
        <a-empty v-else description="该插件无入参或未加载定义" />
      </a-form>
    </template>
  </aside>
</template>

<script setup>
import { computed, watch } from 'vue'
import API from '@/api'
import AgentEnvField from '@/components/AgentEnvField.vue'

const props = defineProps({
  node: { type: Object, default: null },
})

const emit = defineEmits(['update', 'remove'])

const paramEntries = computed(() => Object.keys(props.node?.data?.input_params || {}))

const patch = (partial) => {
  if (!props.node) return
  emit('update', props.node.id, partial)
}

const patchFailurePolicy = (v) => {
  const policy = v || ''
  patch({
    on_failure_policy: policy,
    ignore_error: policy === 'continue',
  })
}

const patchParam = (key, value) => {
  if (!props.node) return
  emit('update', props.node.id, {
    input_params: {
      ...(props.node.data.input_params || {}),
      [key]: value != null ? String(value) : '',
    },
  })
}

watch(
  () => [props.node?.id, props.node?.data?.ref_job_name],
  async ([nodeId, name]) => {
    if (!nodeId || !name || !props.node) return
    // 切换节点时以 id 为准，避免同插件步骤不触发刷新
    if (props.node.id !== nodeId) return
    if (props.node.data.job_snapshot) return
    try {
      const detail = await API.flow.JobDetail(name)
      // 异步返回时节点可能已切换
      if (!props.node || props.node.id !== nodeId) return
      const params = Object.fromEntries(
        (detail?.input_params || [])
          .filter((p) => p?.name)
          .map((p) => [
            p.name,
            props.node.data.input_params?.[p.name] ??
              (p.value != null ? String(p.value) : ''),
          ]),
      )
      patch({
        job_snapshot: detail,
        runner_type: detail.runner_type || props.node.data.runner_type,
        category: detail.category || props.node.data.category,
        input_params: params,
        display_name:
          props.node.data.display_name || detail.display_name || detail.name,
      })
    } catch {
      /* ignore */
    }
  },
  { immediate: true },
)
</script>

<style scoped>
.node-config {
  width: 100%;
  min-width: 0;
  box-sizing: border-box;
  border-left: none;
  background: #fff;
  overflow: visible;
}

.node-config-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 200px;
  padding: 24px 16px;
  box-sizing: border-box;
}

.node-config-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--color-border-1);
  position: sticky;
  top: 0;
  z-index: 1;
  background: #fff;
  box-sizing: border-box;
}

.node-config-head h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  min-width: 0;
}

.node-config-form {
  padding: 12px 16px 24px;
  box-sizing: border-box;
}

.param-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.param-row label {
  display: block;
  margin-bottom: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}
</style>

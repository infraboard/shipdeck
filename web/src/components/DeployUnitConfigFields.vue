<template>
  <a-form ref="unitFormRef" :model="model" layout="vertical" class="deploy-unit-config-fields">
    <div class="form-section-head">
      <div class="form-section-title">单元信息</div>
      <p v-if="roleLabel" class="form-section-desc">{{ roleLabel }}</p>
    </div>
    <div class="form-grid">
      <a-form-item
        label="名称"
        field="name"
        tooltip="环境内唯一标识；K8s 下也建议与工作负载名一致，创建后不可改。"
        :rules="[{ required: true, message: '请输入名称' }]"
      >
        <a-input v-model="model.name" placeholder="环境内唯一标识" allow-clear @input="onNameInput" />
        <template #extra>部署单元在环境内的唯一标识名；K8s 下也会用作工作负载名建议。</template>
      </a-form-item>
      <a-form-item
        label="形态"
        field="kind"
        tooltip="平台下的工作负载类型，决定 Pipeline 模版与实例同步方式。"
      >
        <a-select v-model="model.kind" :disabled="kindLocked" @change="syncYamlFromBasics">
          <a-option v-for="opt in kindOptions" :key="opt.value" :value="opt.value" :label="opt.label">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">{{ opt.label }}</span>
              <span v-if="opt.description" class="spec-profile-opt-desc">{{ opt.description }}</span>
            </div>
          </a-option>
        </a-select>
        <template #extra>{{ kindExtraHint }}</template>
      </a-form-item>
      <a-form-item
        label="描述"
        field="description"
        class="is-full"
        tooltip="仅用于团队识别与协作备注，不影响部署行为。"
      >
        <a-textarea
          v-model="model.description"
          placeholder="可选：补充业务背景、负责人或注意事项"
          :auto-size="{ minRows: 2, maxRows: 4 }"
          allow-clear
        />
        <template #extra>仅用于展示与协作，不影响实际部署行为。</template>
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">发布档案</div>
      <p class="form-section-desc">{{ DEPLOY_UNIT_RELEASE_TOOLTIP }}</p>
    </div>
    <div class="form-grid release-profile-readonly">
      <a-form-item
        label="容量类型"
        tooltip="标准集群承接主流量；验证集群用于预发/灰度白名单验证，不接生产主流量。"
      >
        <a-input :model-value="capacityClassLabel" disabled />
        <template #extra>{{ capacityClassHint || '标准集群承接主流量；验证集群用于预发/灰度白名单验证，不接主流量。' }}</template>
      </a-form-item>
      <a-form-item
        label="发布形态"
        tooltip="单槽直发、蓝绿双槽或多槽金丝雀；复杂流程在发布会话内推进。"
      >
        <a-input :model-value="releaseShapeLabel" disabled />
        <template #extra>{{ releaseShapeHint || '单版本、蓝绿双槽或多槽金丝雀；验证环境可选预发/灰度。' }}</template>
      </a-form-item>
      <a-form-item
        label="槽位角色"
        tooltip="泳道内逻辑角色；蓝绿为 blue/green，多槽为 slot_a、slot_b…"
      >
        <a-input :model-value="slotRoleLabel" disabled />
        <template #extra>泳道内槽位唯一；多槽可填 slot_{label}，如 slot_d。</template>
      </a-form-item>
      <a-form-item
        v-if="model.lane_id"
        label="泳道 ID"
        class="is-full"
        tooltip="同一服务+环境下，将多槽单元编为一组；lane + slot_role 唯一标识槽位。"
      >
        <a-input :model-value="model.lane_id" disabled />
        <template #extra>同一服务+环境下，lane_id + slot_role 唯一标识一个槽位单元。</template>
      </a-form-item>
      <TrafficBindingFields
        :model="model"
        :environment-id="ctx.environmentId"
        :app-id="ctx.appId"
        disabled-provider
        :show-backend-ref="showBackendRef"
        class="is-full"
      />
      <RegistryBindingFields
        :model="model"
        :environment-id="ctx.environmentId"
        class="is-full"
      />
    </div>

    <template v-if="model.platform === 'k8s'">
      <div class="form-section-head">
        <div class="form-section-title">投放目标</div>
        <p class="form-section-desc">指定工作负载落到哪套集群/Namespace；公共设施与同构池二选一。</p>
      </div>
      <div class="form-grid">
        <a-form-item label="K8s Namespace" field="target.k8s_namespace">
          <a-input
            v-model="model.target.k8s_namespace"
            placeholder="如 default / prod"
            allow-clear
            @change="syncYamlFromBasics"
          />
          <template #extra>集群内命名空间；资源将创建到此 Namespace（需已存在或由流水线创建）。</template>
        </a-form-item>
        <a-form-item
          label="投放方式"
          class="is-full"
          tooltip="指定某一套 Kubernetes 公共设施，或使用同构调度池二选一"
        >
          <a-radio-group v-model="placementMode" type="button" @change="onPlacementModeChange">
            <a-radio value="facility">指定公共设施</a-radio>
            <a-radio value="pool">同构调度池</a-radio>
          </a-radio-group>
          <template #extra>
            「指定公共设施」钉死某一套集群；「同构调度池」按 pool 在同构集群间调度（生产双活推荐）。二者不可同时填写。
          </template>
        </a-form-item>
        <a-form-item
          v-if="placementMode === 'facility'"
          label="公共设施"
          field="target.facility_ref"
          tooltip="环境内已登记的 K8s 集群/设施（含 kubeconfig 等凭证引用）；选定后部署只打到这一套。"
          :rules="[{ required: true, message: '请选择公共设施' }]"
        >
          <a-select
            v-model="model.target.facility_ref"
            placeholder="选择 Kubernetes 公共设施"
            allow-clear
            allow-search
            :loading="facilityLoading"
            @change="onFacilityPick"
          >
            <a-option v-for="c in facilityOptions" :key="c.id" :value="c.id" :label="c.name">
              {{ c.name }}
              <span v-if="c.pool" class="option-muted">池 {{ c.pool }}</span>
            </a-option>
          </a-select>
          <template #extra>环境内已登记的 K8s 集群/设施；选定后部署只打到这一套。</template>
        </a-form-item>
        <a-form-item
          v-if="placementMode === 'pool'"
          label="同构调度池"
          field="target.facility_pool"
          tooltip="与公共设施上的 pool 标签对齐；同环境同 pool 的设施可互换调度，默认常用 default。"
          :rules="[{ required: true, message: '请填写同构调度池' }]"
        >
          <a-select
            v-if="poolOptions.length"
            v-model="model.target.facility_pool"
            placeholder="选择或输入 pool"
            allow-clear
            allow-search
            allow-create
            @change="onPoolPick"
          >
            <a-option v-for="p in poolOptions" :key="p" :value="p">{{ p }}</a-option>
          </a-select>
          <a-input v-else v-model="model.target.facility_pool" placeholder="如 default" allow-clear @change="onPoolPick" />
          <template #extra>与公共设施上的 pool 标签对齐；同环境同 pool 的设施可互换调度，默认常用 default。</template>
        </a-form-item>
      </div>
    </template>

    <template v-else-if="model.platform === 'vm'">
      <div class="form-section-head">
        <div class="form-section-title">投放目标</div>
        <p class="form-section-desc">按平台填写投放位置（主机组 / 区域与账号）。</p>
      </div>
      <div class="form-grid">
        <a-form-item
          label="主机组 Id"
          field="target.host_group_id"
          tooltip="目标主机组，决定实例落到哪些机器。"
        >
          <a-input v-model="model.target.host_group_id" placeholder="HostGroup Id" allow-clear />
          <template #extra>目标主机组，决定实例落到哪些机器。</template>
        </a-form-item>
        <a-form-item
          label="目标架构"
          field="target.cpu_arch"
          tooltip="虚拟机部署必填；快速部署时用于筛选匹配架构的应用制品。"
          :rules="[{ required: true, message: '请选择架构' }]"
        >
          <a-select v-model="model.target.cpu_arch" placeholder="选择架构" allow-clear>
            <a-option value="linux/amd64" label="linux/amd64" />
            <a-option value="linux/arm64" label="linux/arm64" />
            <a-option value="multi" label="multi（多架构）" />
          </a-select>
          <template #extra>虚拟机部署必填；快速部署时用于筛选匹配架构的应用制品。</template>
        </a-form-item>
      </div>
    </template>

    <div class="form-section-head">
      <div class="form-section-title">工作负载</div>
      <p class="form-section-desc">
        定义副本与资源规格（配置定义，不会立刻部署）；制品在「快速部署」时再选。规格类型会记在部署单元上，便于成本与容量管理。
      </p>
    </div>
    <div class="form-grid">
      <a-form-item label="期望副本" field="workload_spec.replicas">
        <a-input-number
          v-model="model.workload_spec.replicas"
          :min="0"
          :max="1000"
          style="width: 100%"
          @change="syncYamlFromBasics"
        />
        <template #extra>期望常驻实例数（Deployment 的 replicas）。非生产默认 1、生产默认 2，可按需改。</template>
      </a-form-item>
      <a-form-item
        label="规格类型"
        field="spec_profile"
        tooltip="应用资源画像：通用均衡、CPU 计算密集、内存密集或 IO/磁盘密集。"
      >
        <a-select
          v-model="model.spec_profile"
          placeholder="选择通用 / CPU / 内存 / IO"
          :loading="specLoading"
          :disabled="!context.environmentId || !specProfileOptions.length"
          @change="onSpecProfileChange"
        >
          <a-option v-for="p in specProfileOptions" :key="p.value" :value="p.value" :label="p.label">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">{{ p.label }}</span>
              <span v-if="p.description" class="spec-profile-opt-desc">{{ p.description }}</span>
            </div>
          </a-option>
        </a-select>
        <template #extra>应用资源画像：通用均衡、CPU 计算密集、内存密集或 IO/磁盘密集。</template>
      </a-form-item>
      <a-form-item label="部署规格" field="deploy_spec_id" tooltip="在已选类型下选尺码（超小～超大）；含 CPU/内存与相对成本。">
        <a-select
          v-model="model.deploy_spec_id"
          :placeholder="specSelectPlaceholder"
          allow-clear
          allow-search
          :loading="specLoading"
          :disabled="!context.environmentId || !model.spec_profile"
          @change="onDeploySpecPick"
        >
          <a-option
            v-for="s in filteredSpecOptions"
            :key="s.id"
            :value="s.id"
            :label="specOptionLabel(s)"
          />
        </a-select>
        <template #extra>{{ specHint || specSelectExtra }}</template>
      </a-form-item>
      <a-form-item
        v-if="showManifestEditor"
        field="workload_spec.manifest_yaml"
        class="is-full"
        tooltip="工作负载清单骨架（镜像占位，真正制品在快速部署时注入）。"
        :rules="[yamlRequiredRule]"
      >
        <template #label>Workload YAML</template>
        <div class="yaml-entry">
          <div class="yaml-entry-main">
            <a-tag v-if="yamlReady" color="green" size="small">已配置</a-tag>
            <a-tag v-else color="orangered" size="small">未填写</a-tag>
            <span class="yaml-entry-hint">
              {{ templateSourceHint || '由环境部署模版按服务语言/技术栈渲染生成' }}
            </span>
          </div>
          <div class="yaml-entry-actions">
            <a-button :loading="resolvingYaml" @click="resetManifestYaml">重新解析模版</a-button>
            <a-button type="outline" @click="openYamlEditor">
              {{ yamlReady ? '查看 / 编辑' : '编辑 YAML' }}
            </a-button>
          </div>
        </div>
        <template #extra>
          工作负载清单骨架（镜像占位，真正制品在快速部署时注入）。点击按钮在弹窗中编辑，不影响当前表单布局。
        </template>
      </a-form-item>
    </div>

    <div class="form-section-head">
      <div class="form-section-title">访问暴露</div>
      <p class="form-section-desc">声明服务如何被访问；具体 Service/Ingress 由部署流水线按此期望生成。</p>
    </div>
    <div class="form-grid">
      <a-form-item label="访问类型" field="exposure.type">
        <a-select v-model="model.exposure.type" placeholder="选择暴露方式">
          <a-option value="none" label="不暴露 (none)">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">不暴露</span>
              <span class="spec-profile-opt-desc">仅集群内 Pod 互访，不创建 Service</span>
            </div>
          </a-option>
          <a-option value="cluster_ip" label="ClusterIP">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">ClusterIP</span>
              <span class="spec-profile-opt-desc">集群内稳定虚拟 IP，最常用</span>
            </div>
          </a-option>
          <a-option value="node_port" label="NodePort">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">NodePort</span>
              <span class="spec-profile-opt-desc">经节点端口从集群外访问</span>
            </div>
          </a-option>
          <a-option value="load_balancer" label="LoadBalancer">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">LoadBalancer</span>
              <span class="spec-profile-opt-desc">云厂商负载均衡对外暴露</span>
            </div>
          </a-option>
          <a-option value="ingress" label="Ingress">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">Ingress</span>
              <span class="spec-profile-opt-desc">按域名/路径七层路由，需填 Hosts</span>
            </div>
          </a-option>
          <a-option value="host_port" label="HostPort">
            <div class="spec-profile-opt">
              <span class="spec-profile-opt-title">HostPort</span>
              <span class="spec-profile-opt-desc">容器直接占用宿主机端口</span>
            </div>
          </a-option>
        </a-select>
        <template #extra>{{ exposureTypeHint }}</template>
      </a-form-item>
      <a-form-item label="服务端口" field="exposure.port">
        <a-input-number v-model="model.exposure.port" :min="1" :max="65535" style="width: 100%" @change="syncYamlFromBasics" />
        <template #extra>Service 对外端口（port）；调用方通常访问此端口。</template>
      </a-form-item>
      <a-form-item label="目标端口" field="exposure.target_port">
        <a-input-number
          v-model="model.exposure.target_port"
          :min="1"
          :max="65535"
          style="width: 100%"
          @change="syncYamlFromBasics"
        />
        <template #extra>容器内进程监听端口（targetPort / containerPort），需与应用实际监听一致。</template>
      </a-form-item>
      <a-form-item label="Hosts" field="exposure.hosts" class="is-full">
        <a-input v-model="model.exposure.hosts" placeholder="api.example.com（多个用逗号分隔）" allow-clear />
        <template #extra>Ingress 域名列表；访问类型为 Ingress 时建议填写，否则可留空。</template>
      </a-form-item>
    </div>

    <a-modal
      v-model:visible="yamlEditorVisible"
      title="编辑 Workload YAML"
      :footer="false"
      width="860px"
      unmount-on-close
      modal-class="yaml-editor-modal"
    >
      <div class="yaml-modal-toolbar">
        <a-button :loading="resolvingYaml" @click="resetManifestYaml">重新解析模版</a-button>
        <span class="yaml-modal-hint">{{ templateSourceHint || '由环境部署模版按服务语言/技术栈渲染生成' }}</span>
      </div>
      <YamlCodeEditor
        v-if="yamlEditorVisible"
        v-model="model.workload_spec.manifest_yaml"
        :min-height="480"
      />
      <div class="yaml-modal-footer">
        <a-button type="primary" @click="yamlEditorVisible = false">完成</a-button>
      </div>
    </a-modal>
  </a-form>
</template>

<script setup>
import { computed, defineAsyncComponent, nextTick, onMounted, ref } from 'vue'
import { useDeployUnitFormFields } from '@/composables/useDeployUnitFormFields'
import TrafficBindingFields from '@/components/TrafficBindingFields.vue'
import RegistryBindingFields from '@/components/RegistryBindingFields.vue'
import {
  DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS,
  DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS,
  DEPLOY_UNIT_RELEASE_TOOLTIP,
  deployUnitCapacityClassLabel,
  deployUnitOptionHint,
  deployUnitReleaseShapeLabel,
  deployUnitSlotRoleLabel,
} from '@/utils/deployUnit'

const YamlCodeEditor = defineAsyncComponent(() => import('@/components/YamlCodeEditor.vue'))

const KIND_BY_PLATFORM = {
  k8s: [
    { value: 'deployment', label: 'Deployment', description: '无状态副本集，最常见的无状态服务' },
    { value: 'statefulset', label: 'StatefulSet', description: '有状态：稳定网络标识与持久卷' },
  ],
  vm: [
    { value: 'instance_group', label: '实例组', description: '一组对等实例水平扩展' },
    { value: 'single_host', label: '单主机', description: '单机投放' },
  ],
}

const props = defineProps({
  model: { type: Object, required: true },
  context: { type: Object, required: true },
  roleLabel: { type: String, default: '' },
  kindLocked: { type: Boolean, default: false },
  embedded: { type: Boolean, default: false },
  /** 为 false 时隐藏节点输入（由向导顶部共享槽位节点填写） */
  showBackendRef: { type: Boolean, default: true },
})

const emit = defineEmits(['name-edit'])

const ctx = computed(() => props.context)

const {
  placementMode,
  facilityLoading,
  facilityOptions,
  poolOptions,
  resolvingYaml,
  templateSourceHint,
  specLoading,
  specHint,
  showManifestEditor,
  specProfileOptions,
  filteredSpecOptions,
  specSelectPlaceholder,
  specSelectExtra,
  exposureTypeHint,
  specOptionLabel,
  onPlacementModeChange,
  onFacilityPick,
  onPoolPick,
  onSpecProfileChange,
  onDeploySpecPick,
  syncYamlFromBasics,
  resetManifestYaml,
  ensureReady,
  bootstrap,
  appliedSpecResources,
} = useDeployUnitFormFields(props.model, ctx)

const yamlEditorVisible = ref(false)
const unitFormRef = ref(null)

const yamlRequiredRule = {
  validator: (value, callback) => {
    const yaml = String(value || props.model.workload_spec?.manifest_yaml || '').trim()
    if (yaml) callback()
    else callback('请填写 Workload YAML')
  },
}

defineExpose({
  placementMode,
  appliedSpecResources,
  bootstrap,
  ensureReady,
  resetManifestYaml,
  validate: async () => unitFormRef.value?.validate(),
  scrollToField: async (field) => {
    await nextTick()
    unitFormRef.value?.scrollToField?.(field)
  },
  scrollToFirstError: async () => {
    await nextTick()
    const root = unitFormRef.value?.$el
    const errorItem = root?.querySelector?.('.arco-form-item-status-error')
    if (errorItem) {
      errorItem.scrollIntoView({ behavior: 'smooth', block: 'center' })
      return
    }
    unitFormRef.value?.scrollToField?.('name')
  },
})

const onNameInput = () => {
  emit('name-edit')
  syncYamlFromBasics()
}

const yamlReady = computed(() => Boolean(String(props.model.workload_spec.manifest_yaml || '').trim()))

const openYamlEditor = () => {
  yamlEditorVisible.value = true
}

const kindOptions = computed(() => KIND_BY_PLATFORM[props.model.platform] || [])

const kindExtraHint = computed(() => {
  const hit = kindOptions.value.find((k) => k.value === props.model.kind)
  return hit?.description
    ? `当前：${hit.label} — ${hit.description}`
    : '形态决定工作负载如何编排与调度。'
})

const capacityClassLabel = computed(() => deployUnitCapacityClassLabel(props.model.capacity_class))
const capacityClassHint = computed(() =>
  deployUnitOptionHint(DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS, props.model.capacity_class),
)

const releaseShapeLabel = computed(() => deployUnitReleaseShapeLabel(props.model.release_shape))
const releaseShapeHint = computed(() =>
  deployUnitOptionHint(DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS, props.model.release_shape),
)

const slotRoleLabel = computed(() => deployUnitSlotRoleLabel(props.model.slot_role))

onMounted(() => {
  bootstrap()
})
</script>

<style scoped>
.form-section-head {
  margin: 20px 0 12px;
}

.form-section-head:first-child {
  margin-top: 0;
}

.form-section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid .is-full {
  grid-column: 1 / -1;
}

.release-profile-readonly :deep(.arco-input[disabled]) {
  color: var(--color-text-2);
  -webkit-text-fill-color: var(--color-text-2);
}

.yaml-entry {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.yaml-entry-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex: 1;
}

.yaml-entry-hint {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.yaml-entry-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  flex-shrink: 0;
}

.yaml-modal-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.yaml-modal-hint {
  font-size: 12px;
  color: var(--color-text-3);
}

.yaml-modal-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.option-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.spec-profile-opt {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.4;
}

.spec-profile-opt-title {
  color: var(--color-text-1);
}

.spec-profile-opt-desc {
  font-size: 12px;
  color: var(--color-text-3);
}
</style>

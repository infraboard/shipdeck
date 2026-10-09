<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">{{ heroTitle }}</h1>
            <a-tag :color="editMode ? 'orangered' : 'arcoblue'" size="medium">
              {{ editMode ? '编辑' : '新建' }}
            </a-tag>
            <a-tag v-if="createTypeMeta" color="cyan" size="medium">
              {{ createTypeMeta.title }}
            </a-tag>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="mdeploy.deploy:write">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建部署单元' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div :class="{ 'wizard-layout': showCreateGuide }">
          <div class="form-card page-panel" :class="{ 'wizard-form': showCreateGuide }">
          <a-form :model="form" layout="vertical" class="deploy-unit-form">
            <a-alert
              v-if="showCreateGuide && createGuide?.alert"
              type="info"
              class="wizard-tip"
              :show-icon="true"
            >
              {{ createGuide.alert }}
            </a-alert>
            <a-alert
              v-if="laneSiblingPrefill"
              type="warning"
              class="wizard-tip"
              :show-icon="true"
            >
              正在补齐泳道对端：已预填
              <span class="mono">{{ laneSiblingPrefill.lane_id }}</span>
              /
              <span class="mono">{{ laneSiblingPrefill.slot_role }}</span>
              。确认归属与投放目标后创建即可。
            </a-alert>
            <!-- 基本信息 -->
            <div class="form-section-head">
              <div class="form-section-title">基本信息</div>
              <p class="form-section-desc">
                确定「哪个服务」部署到「哪个环境」；名称用于识别该部署单元。
              </p>
            </div>
            <div class="form-grid">
              <a-form-item
                v-if="isK8sCreate"
                label="环境"
                field="environment_id"
                class="is-full"
                tooltip="运行环境决定 Agent、K8s 设施、部署模版与规格库；创建后一般不可改。"
                :rules="[{ required: true, message: '请选择环境' }]"
              >
                <EnvSelectField
                  v-model="form.environment_id"
                  placeholder="先选部署环境（可用优先）"
                  :disabled="editMode"
                  @change="onEnvChange"
                />
                <template #extra>
                  环境决定可用的 K8s 设施、部署模版与规格库；选定后才可加载规格与模版。
                </template>
              </a-form-item>

              <a-form-item
                v-if="!isK8sCreate"
                label="环境"
                field="environment_id"
                tooltip="部署单元归属的运行环境，与 Agent、发布策略绑定；创建后一般不可更改。"
                :rules="[{ required: true, message: '请选择环境' }]"
              >
                <EnvSelectField
                  v-model="form.environment_id"
                  :disabled="editMode"
                  @change="onEnvChange"
                />
                <template #extra>
                  部署单元归属的运行环境；创建后一般不可更改。
                </template>
              </a-form-item>

              <a-form-item
                label="应用"
                field="app_id"
                tooltip="应用是权限与资源归属边界，其下可包含多个微服务。"
                :rules="[{ required: true, message: '请选择应用' }]"
              >
                <a-select
                  v-model="form.app_id"
                  placeholder="选择所属应用"
                  allow-search
                  allow-clear
                  :loading="appsLoading"
                  :disabled="editMode"
                  @change="onAppChange"
                >
                  <a-option
                    v-for="app in apps"
                    :key="app.id"
                    :value="app.id"
                    :label="app.display_name || app.name"
                  >
                    {{ app.display_name || app.name }}
                    <span class="option-meta">{{ app.name }}</span>
                  </a-option>
                </a-select>
                <template #extra>
                  应用是服务的归属边界，用于权限与资源归属。
                </template>
              </a-form-item>

              <a-form-item
                label="服务"
                field="service_id"
                tooltip="具体要发布的业务服务；一个部署单元通常对应一个服务在一个环境内。"
                :rules="[{ required: true, message: '请选择服务' }]"
              >
                <a-select
                  v-model="form.service_id"
                  placeholder="先选应用后再选服务"
                  allow-search
                  allow-clear
                  :loading="servicesLoading"
                  :disabled="editMode || !form.app_id"
                  @change="onServiceChange"
                >
                  <a-option
                    v-for="svc in services"
                    :key="svc.id"
                    :value="svc.id"
                    :label="svc.display_name || svc.name"
                  >
                    {{ svc.display_name || svc.name }}
                    <span class="option-meta">{{ svc.name }}</span>
                  </a-option>
                </a-select>
                <template #extra>
                  具体要部署的业务服务；语言/技术栈会影响默认部署模版匹配。
                </template>
              </a-form-item>

              <a-form-item
                label="名称"
                field="name"
                tooltip="环境内唯一标识；K8s 下也建议与工作负载名一致，创建后不可改。"
                :rules="[{ required: true, message: '请输入名称' }]"
              >
                <a-input
                  v-model="form.name"
                  placeholder="选择服务后自动填充，可修改"
                  allow-clear
                  :disabled="editMode"
                  @input="onNameManualEdit"
                />
                <template v-if="!editMode" #extra>
                  部署单元在环境内的唯一标识名；默认取服务名，手改后不再随服务覆盖。K8s 下也会用作工作负载名建议。
                </template>
              </a-form-item>

              <a-form-item
                v-if="!createTypeMeta"
                label="平台"
                field="platform"
                tooltip="工作负载投放的运行面：K8s 集群、虚拟机或 AWS 云资源。"
                :rules="[{ required: true, message: '请选择平台' }]"
              >
                <a-select
                  v-model="form.platform"
                  :disabled="editMode"
                  @change="onPlatformChange"
                >
                  <a-option value="k8s">K8s</a-option>
                  <a-option value="vm">虚拟机</a-option>
                  <a-option value="aws">AWS</a-option>
                </a-select>
                <template #extra>
                  运行面类型：容器集群 / 主机 / 云函数与栈。
                </template>
              </a-form-item>

              <a-form-item
                label="形态"
                field="kind"
                tooltip="平台下的工作负载类型，决定 Pipeline 模版与实例同步方式。"
                :rules="[{ required: true, message: '请选择形态' }]"
              >
                <a-select
                  v-model="form.kind"
                  :disabled="editMode || kindLocked"
                  @change="onKindChange"
                >
                  <a-option
                    v-for="item in kindOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    <div class="spec-profile-opt">
                      <span class="spec-profile-opt-title">{{ item.label }}</span>
                      <span v-if="item.description" class="spec-profile-opt-desc">{{ item.description }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  {{ kindExtraHint }}
                </template>
              </a-form-item>

              <a-form-item
                label="描述"
                field="description"
                class="is-full"
                tooltip="仅用于团队识别与协作备注，不影响部署行为。"
              >
                <a-textarea
                  v-model="form.description"
                  placeholder="可选：补充业务背景、负责人或注意事项"
                  :auto-size="{ minRows: 2, maxRows: 4 }"
                  allow-clear
                />
                <template #extra>
                  仅用于展示与协作，不影响实际部署行为。
                </template>
              </a-form-item>
            </div>

            <!-- 发布档案 -->
            <div class="form-section-head">
              <div class="form-section-title">发布档案</div>
              <p class="form-section-desc">
                {{ DEPLOY_UNIT_RELEASE_TOOLTIP }}
              </p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="容量类型"
                field="capacity_class"
                tooltip="标准集群承接主流量；验证集群用于预发/灰度白名单验证，不接生产主流量。"
              >
                <a-select
                  v-model="form.capacity_class"
                  :disabled="editMode"
                  placeholder="选择容量类型"
                  @change="onCapacityClassChange"
                >
                  <a-option
                    v-for="item in DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    <div class="spec-profile-opt">
                      <span class="spec-profile-opt-title">{{ item.label }}</span>
                      <span v-if="item.hint" class="spec-profile-opt-desc">{{ item.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  标准集群承接主流量；验证集群用于预发/灰度白名单验证，不接主流量。
                </template>
              </a-form-item>

              <a-form-item
                label="发布形态"
                field="release_shape"
                tooltip="单槽直发、蓝绿双槽或多槽金丝雀；复杂流程在发布会话内推进。"
              >
                <a-select
                  v-model="form.release_shape"
                  :disabled="editMode"
                  placeholder="选择发布形态"
                  @change="onReleaseShapeChange"
                >
                  <a-option
                    v-for="item in releaseShapeOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    <div class="spec-profile-opt">
                      <span class="spec-profile-opt-title">{{ item.label }}</span>
                      <span v-if="item.hint" class="spec-profile-opt-desc">{{ item.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  单版本、蓝绿双槽或多槽（金丝雀 / 灰度滚动）；验证环境可选预发/灰度白名单验证。
                </template>
              </a-form-item>

              <a-form-item
                v-if="form.release_shape === 'multi_slot'"
                label="放量方式"
                field="intended_session_type"
                tooltip="A/B 双槽开会话时的默认正式方式。默认「灰度滚动」（A/B 对等槽交替：新槽上完整版本，权重 0%→100% 后收旧槽）；如需少流量抽检后升主槽，选「金丝雀」。这是正式发布方式，不是发布阶段的「灰度白名单验证」。"
              >
                <a-radio-group
                  v-model="form.intended_session_type"
                  :disabled="editMode"
                  @change="onIntendedSessionTypeChange"
                >
                  <a-radio value="slot_rollout">灰度滚动（A/B 交替）</a-radio>
                  <a-radio value="canary">金丝雀（验证槽）</a-radio>
                </a-radio-group>
                <template #extra>
                  灰度滚动 = 正式发布方式，A/B 对等槽交替放量，是部署最终状态；金丝雀 = 主版本池 + 验证槽小流量抽检。
                  默认灰度滚动、其次金丝雀；开会话时按此默认，用户仍可在发版单上改选。
                </template>
              </a-form-item>

              <a-form-item
                label="槽位角色"
                field="slot_role"
                tooltip="泳道内逻辑角色；蓝绿为 blue/green，多槽为 slot_a、slot_b…"
              >
                <a-select
                  v-if="form.release_shape !== 'multi_slot'"
                  v-model="form.slot_role"
                  :disabled="editMode"
                  placeholder="选择槽位角色"
                >
                  <a-option
                    v-for="item in slotRoleOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  />
                </a-select>
                <a-select
                  v-else
                  v-model="form.slot_role"
                  :disabled="editMode"
                  placeholder="选择槽位角色"
                  allow-create
                  allow-clear
                >
                  <a-option
                    v-for="item in multiSlotRoleOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  >
                    <div class="spec-profile-opt">
                      <span class="spec-profile-opt-title">{{ item.label }}</span>
                      <span v-if="item.hint" class="spec-profile-opt-desc">{{ item.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  <template v-if="form.intended_session_type === 'canary'">
                    金丝雀两槽不对等：主版本池填 stable，验证槽填 canary。
                  </template>
                  <template v-else>
                    灰度滚动两槽对等、可交替：填 slot_a / slot_b（多槽可续 slot_c…）。
                  </template>
                </template>
              </a-form-item>

              <a-form-item
                v-if="releaseNeedsLane"
                label="泳道 ID"
                field="lane_id"
                tooltip="同一服务+环境下，将多槽单元编为一组；lane + slot_role 唯一标识槽位。"
                :rules="[{ required: !editMode, message: '多槽/蓝绿需填写泳道 ID' }]"
              >
                <a-input
                  v-model="form.lane_id"
                  :disabled="editMode"
                  placeholder="如 order-api-prod-serving"
                  allow-clear
                />
                <template #extra>
                  同一服务+环境下，lane_id + slot_role 唯一标识一个槽位单元。
                </template>
              </a-form-item>

              <TrafficBindingFields
                :model="form"
                :environment-id="form.environment_id"
                :app-id="form.app_id"
                :disabled-provider="editMode"
                show-gateway-ref
                class="is-full"
              />
              <RegistryBindingFields
                :model="form"
                :environment-id="form.environment_id"
                class="is-full"
              />
            </div>

            <!-- K8s 投放目标 -->
            <template v-if="form.platform === 'k8s'">
              <div class="form-section-head">
                <div class="form-section-title">投放目标</div>
                <p class="form-section-desc">
                  指定工作负载落到哪套集群/Namespace；公共设施与同构池二选一。
                </p>
              </div>
              <div class="form-grid">
                <a-form-item label="K8s Namespace" field="target.k8s_namespace">
                  <a-input
                    v-model="form.target.k8s_namespace"
                    placeholder="如 default / prod"
                    allow-clear
                    :disabled="editMode"
                    @change="syncYamlFromBasics"
                  />
                  <template #extra>
                    集群内命名空间；资源将创建到此 Namespace（需已存在或由流水线创建）。
                  </template>
                </a-form-item>

                <a-form-item
                  v-if="!editMode"
                  label="投放方式"
                  field="target.placement_mode"
                  class="is-full"
                  tooltip="指定某一套 Kubernetes 公共设施，或使用同构调度池二选一"
                >
                  <a-radio-group
                    v-model="placementMode"
                    type="button"
                    @change="onPlacementModeChange"
                  >
                    <a-radio value="facility">指定公共设施</a-radio>
                    <a-radio value="pool">同构调度池</a-radio>
                  </a-radio-group>
                  <template #extra>
                    「指定公共设施」钉死某一套集群；「同构调度池」按 pool 在同构集群间调度（生产双活推荐）。二者不可同时填写。
                  </template>
                </a-form-item>

                <a-form-item
                  v-if="editMode || placementMode === 'facility'"
                  label="公共设施"
                  field="target.facility_ref"
                  :rules="placementMode === 'facility' && !editMode
                    ? [{ required: true, message: '请选择公共设施' }]
                    : []"
                >
                  <a-select
                    v-model="form.target.facility_ref"
                    placeholder="选择某一套 Kubernetes 公共设施"
                    allow-clear
                    allow-search
                    :loading="facilityLoading"
                    :disabled="editMode || (!editMode && placementMode !== 'facility')"
                    @change="onFacilityPick"
                  >
                    <a-option
                      v-for="c in facilityOptions"
                      :key="c.id"
                      :value="c.id"
                      :label="c.name"
                    >
                      {{ c.name }}
                      <span v-if="c.pool" class="option-muted">池 {{ c.pool }}</span>
                    </a-option>
                  </a-select>
                  <template #extra>
                    环境内已登记的 K8s 集群/设施（含 kubeconfig 等凭证引用）；选定后部署只打到这一套。
                  </template>
                </a-form-item>

                <a-form-item
                  v-if="editMode || placementMode === 'pool'"
                  label="同构调度池"
                  field="target.facility_pool"
                  :rules="placementMode === 'pool' && !editMode
                    ? [{ required: true, message: '请填写同构调度池' }]
                    : []"
                >
                  <a-select
                    v-if="poolOptions.length"
                    v-model="form.target.facility_pool"
                    placeholder="选择或输入 pool"
                    allow-clear
                    allow-search
                    allow-create
                    :disabled="editMode || (!editMode && placementMode !== 'pool')"
                    @change="onPoolPick"
                  >
                    <a-option v-for="p in poolOptions" :key="p" :value="p">{{ p }}</a-option>
                  </a-select>
                  <a-input
                    v-else
                    v-model="form.target.facility_pool"
                    placeholder="如 default"
                    allow-clear
                    :disabled="editMode || (!editMode && placementMode !== 'pool')"
                    @change="onPoolPick"
                  />
                  <template #extra>
                    与公共设施上的 pool 标签对齐；同环境同 pool 的设施可互换调度，默认常用 default。
                  </template>
                </a-form-item>
              </div>
            </template>

            <!-- VM / AWS 目标 -->
            <template v-else>
              <div class="form-section-head">
                <div class="form-section-title">投放目标</div>
                <p class="form-section-desc">按平台填写投放位置（主机组 / 区域与账号）。</p>
              </div>
              <div class="form-grid">
                <a-form-item v-if="form.platform === 'vm'" label="主机组 Id" field="target.host_group_id">
                  <a-input
                    v-model="form.target.host_group_id"
                    placeholder="HostGroup Id"
                    allow-clear
                    :disabled="editMode"
                  />
                  <template #extra>
                    目标主机组，决定实例落到哪些机器。
                  </template>
                </a-form-item>
                <a-form-item
                  v-if="form.platform === 'vm' || form.platform === 'k8s'"
                  label="目标架构"
                  field="target.cpu_arch"
                  :required="form.platform === 'vm'"
                >
                  <a-select
                    v-model="form.target.cpu_arch"
                    placeholder="选择架构"
                    allow-clear
                    :disabled="editMode"
                  >
                    <a-option value="linux/amd64" label="linux/amd64" />
                    <a-option value="linux/arm64" label="linux/arm64" />
                    <a-option value="multi" label="multi（多架构）" />
                  </a-select>
                  <template #extra>
                    虚拟机部署必填；快速部署时用于筛选匹配架构的应用制品。
                  </template>
                </a-form-item>
                <a-form-item v-if="form.platform === 'aws'" label="Region" field="target.region">
                  <a-input
                    v-model="form.target.region"
                    placeholder="如 ap-southeast-1"
                    allow-clear
                    :disabled="editMode"
                  />
                  <template #extra>
                    AWS 区域，资源将创建在该 Region。
                  </template>
                </a-form-item>
                <a-form-item v-if="form.platform === 'aws'" label="账号引用" field="target.account_ref">
                  <a-input
                    v-model="form.target.account_ref"
                    placeholder="AccountRef"
                    allow-clear
                    :disabled="editMode"
                  />
                  <template #extra>
                    云账号/凭证引用，用于调用目标 AWS 账号。
                  </template>
                </a-form-item>
              </div>
            </template>

            <!-- 工作负载 -->
            <div class="form-section-head">
              <div class="form-section-title">工作负载</div>
              <p class="form-section-desc">
                定义副本与资源规格（配置定义，不会立刻部署）；制品在「快速部署」时再选。规格类型会记在部署单元上，便于成本与容量管理。
              </p>
            </div>
            <div class="form-grid">
              <a-form-item label="期望副本" field="workload_spec.replicas">
                <a-input-number
                  v-model="form.workload_spec.replicas"
                  :min="0"
                  :max="1000"
                  placeholder="如 1 / 2"
                  style="width: 100%"
                  @change="syncYamlFromBasics"
                />
                <template #extra>
                  期望常驻实例数（Deployment 的 replicas）。非生产默认 1、生产默认 2，可按需改。
                </template>
              </a-form-item>
              <a-form-item label="规格类型" field="spec_profile">
                <a-select
                  v-model="form.spec_profile"
                  placeholder="选择通用 / CPU / 内存 / IO"
                  :loading="specLoading"
                  :disabled="!editMode && (!form.environment_id || !specProfileOptions.length)"
                  @change="onSpecProfileChange"
                >
                  <a-option
                    v-for="p in specProfileOptions"
                    :key="p.value"
                    :value="p.value"
                    :label="p.label"
                  >
                    <div class="spec-profile-opt">
                      <span class="spec-profile-opt-title">{{ p.label }}</span>
                      <span v-if="p.description" class="spec-profile-opt-desc">{{ p.description }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  应用资源画像：通用均衡、CPU 计算密集、内存密集或 IO/磁盘密集。会写入部署单元属性，列表/详情可直接看出。
                </template>
              </a-form-item>
              <a-form-item v-if="!editMode" label="部署规格" field="deploy_spec_id">
                <a-select
                  v-model="form.deploy_spec_id"
                  :placeholder="specSelectPlaceholder"
                  allow-clear
                  allow-search
                  :loading="specLoading"
                  :disabled="!form.environment_id || !form.spec_profile"
                  class="spec-select"
                  :trigger-props="{ contentClass: 'deploy-spec-select-dropdown' }"
                  @change="onDeploySpecPick"
                >
                  <a-option
                    v-for="s in filteredSpecOptions"
                    :key="s.id"
                    :value="s.id"
                    :label="specOptionLabel(s)"
                  >
                    <div class="spec-opt">
                      <div class="spec-opt-top">
                        <span class="spec-opt-size">{{ dsSizeLabel(s.size) }}</span>
                        <a-tag v-if="s.is_default" color="arcoblue">默认</a-tag>
                        <span v-if="specSummaryOf(s).costLabel" class="spec-opt-cost">
                          {{ specSummaryOf(s).costLabel }}
                        </span>
                      </div>
                      <div class="spec-opt-chips">
                        <span
                          v-for="(c, i) in specSummaryOf(s).chips"
                          :key="`${s.id}-${i}`"
                          class="spec-opt-chip"
                        >
                          {{ c }}
                        </span>
                      </div>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  {{
                    specHint ||
                    specSelectExtra ||
                    '在已选类型下选尺码（超小～超大）；含 CPU/内存与相对成本。切换类型会自动填入该类型默认规格。'
                  }}
                </template>
              </a-form-item>

              <a-form-item
                v-if="showManifestEditor"
                field="workload_spec.manifest_yaml"
                class="is-full"
                :rules="isK8sCreate ? [{ required: true, message: '请填写 Workload YAML' }] : []"
              >
                <template #label>
                  <span class="yaml-label-row">
                    <span>Workload YAML</span>
                    <a-button type="text" :disabled="!form.workload_spec.manifest_yaml" @click="yamlPreviewVisible = true">
                      预览
                    </a-button>
                  </span>
                </template>
                <div class="yaml-toolbar">
                  <a-button :loading="resolvingYaml" @click="resetManifestYaml">
                    重新解析模版
                  </a-button>
                  <span class="yaml-hint">
                    {{ templateSourceHint || '由环境部署模版按服务语言/技术栈渲染生成' }}
                  </span>
                </div>
                <template #extra>
                  工作负载清单骨架（镜像占位，真正制品在快速部署时注入）。改环境/服务/规格后可点「重新解析模版」刷新。
                </template>
              </a-form-item>
            </div>
            <!-- 访问暴露 -->
            <div class="form-section-head">
              <div class="form-section-title">访问暴露</div>
              <p class="form-section-desc">
                声明服务如何被访问；具体 Service/Ingress 由部署流水线按此期望生成。
              </p>
            </div>
            <div class="form-grid">
              <a-form-item label="访问类型" field="exposure.type">
                <a-select v-model="form.exposure.type" placeholder="选择暴露方式">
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
                <template #extra>
                  {{ exposureTypeHint }}
                </template>
              </a-form-item>
              <a-form-item label="服务端口" field="exposure.port">
                <a-input-number
                  v-model="form.exposure.port"
                  :min="1"
                  :max="65535"
                  style="width: 100%"
                  @change="syncYamlFromBasics"
                />
                <template #extra>
                  Service 对外端口（port）；调用方通常访问此端口。
                </template>
              </a-form-item>
              <a-form-item label="目标端口" field="exposure.target_port">
                <a-input-number
                  v-model="form.exposure.target_port"
                  :min="1"
                  :max="65535"
                  style="width: 100%"
                  @change="syncYamlFromBasics"
                />
                <template #extra>
                  容器内进程监听端口（targetPort / containerPort），需与应用实际监听一致。
                </template>
              </a-form-item>
              <a-form-item label="Hosts" field="exposure.hosts">
                <a-input
                  v-model="form.exposure.hosts"
                  placeholder="api.example.com（多个用逗号分隔）"
                  allow-clear
                />
                <template #extra>
                  Ingress 域名列表；访问类型为 Ingress 时建议填写，否则可留空。
                </template>
              </a-form-item>
              <a-form-item v-if="editMode" label="状态" field="status">
                <a-radio-group v-model="form.status">
                  <a-radio value="active">启用</a-radio>
                  <a-radio value="disabled">停用</a-radio>
                </a-radio-group>
                <template #extra>
                  停用后仍保留配置，但通常不再纳入常规发布。
                </template>
              </a-form-item>
            </div>
          </a-form>

          <a-modal
            v-model:visible="yamlPreviewVisible"
            title="Workload YAML 预览"
            :footer="false"
            width="820px"
            unmount-on-close
          >
            <YamlCodeEditor
              v-if="yamlPreviewVisible"
              :model-value="form.workload_spec.manifest_yaml"
              :min-height="420"
              :disabled="true"
            />
          </a-modal>
          </div>

          <DeployUnitCreateGuideAside
            v-if="showCreateGuide && createGuide"
            :title="createGuide.previewTitle"
            :description="createGuide.previewDesc"
            :steps="createGuide.steps"
            :scenarios="createGuide.scenarios"
          >
            <template #preview>
              <div class="unit-preview">
                <div class="unit-preview-name">{{ form.name?.trim() || '（填写名称后预览）' }}</div>
                <div class="unit-preview-tags">
                  <a-tag size="small">{{ createTypeMeta?.title || form.platform }}</a-tag>
                  <a-tag v-if="form.kind" size="small" color="cyan">{{ form.kind }}</a-tag>
                  <a-tag v-if="form.release_shape" size="small" color="purple">
                    {{ deployUnitReleaseShapeLabel(form.release_shape) }}
                  </a-tag>
                </div>
                <p class="unit-preview-hint">
                  创建后运行态为「待部署」；关联配置并通过快速部署选择制品后才会真正上线。
                </p>
              </div>
            </template>
          </DeployUnitCreateGuideAside>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, defineAsyncComponent, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import EnvSelectField from '@/components/EnvSelectField.vue'
import DeployUnitCreateGuideAside from '@/components/DeployUnitCreateGuideAside.vue'
import TrafficBindingFields from '@/components/TrafficBindingFields.vue'
import RegistryBindingFields from '@/components/RegistryBindingFields.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  buildDefaultDeploymentYaml,
  DEPLOY_UNIT_CAPACITY_CLASS_OPTIONS,
  DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS,
  DEPLOY_UNIT_RELEASE_TOOLTIP,
  DEPLOY_UNIT_SLOT_ROLE_OPTIONS,
  deployUnitReleaseShapeLabel,
  ensureDeployUnitCatalog,
  getDeployUnitCreateGuide,
  getDeployUnitCreateType,
  sanitizeK8sName,
} from '@/utils/deployUnit'
import {
  deployModeFromCreateType,
  dsBuiltinProfiles,
  dsProfileLabel,
  dsSizeLabel,
  ensureDeploySpecCatalog,
  formatSpecSummary,
} from '@/utils/deploySpec'
import { envBlocksDeploy } from '@/utils/environment'

const YamlCodeEditor = defineAsyncComponent(() => import('@/components/YamlCodeEditor.vue'))

const KIND_BY_PLATFORM = {
  k8s: [
    { value: 'deployment', label: 'Deployment', description: '无状态副本集，最常见的无状态服务' },
    { value: 'statefulset', label: 'StatefulSet', description: '有状态：稳定网络标识与持久卷' },
    { value: 'daemonset', label: 'DaemonSet', description: '每节点一份，如日志/监控 Agent' },
    { value: 'job', label: 'Job', description: '一次性批处理任务，跑完即结束' },
    { value: 'cronjob', label: 'CronJob', description: '按 Cron 周期触发的 Job' },
  ],
  vm: [
    { value: 'instance_group', label: '实例组', description: '一组对等实例水平扩展' },
    { value: 'single_host', label: '单主机', description: '单机投放' },
    { value: 'blue_green', label: '蓝绿双组', description: '蓝绿两套实例组切换' },
    { value: 'master_slave', label: '主从 / 主备', description: '主备拓扑' },
    { value: 'docker_compose', label: 'Docker Compose', description: 'Compose 编排一组容器' },
    { value: 'container_group', label: '容器组', description: '主机上的容器组' },
  ],
  aws: [
    { value: 'cfn_stack', label: 'CloudFormation', description: '声明式整栈' },
    { value: 'asg', label: 'Auto Scaling Group', description: '弹性伸缩组' },
    { value: 'ecs_service', label: 'ECS Service', description: 'ECS 服务' },
    { value: 'lambda', label: 'Lambda', description: '无函数' },
  ],
}

const route = useRoute()
const router = useRouter()
const unitId = computed(() => route.params.id)
const editMode = computed(() => route.name === 'DeployUnitEdit')
const createTypeMeta = computed(() => {
  if (editMode.value) return null
  return getDeployUnitCreateType(route.meta?.createType || route.name)
})
const showCreateGuide = computed(() => !editMode.value && !!createTypeMeta.value)
const createGuide = computed(() => getDeployUnitCreateGuide(createTypeMeta.value?.id))
const kindLocked = computed(() => !!createTypeMeta.value?.lockKind)
/** 从详情「补齐对端」带入的 query 预填提示 */
const laneSiblingPrefill = ref(null)
const isK8sCreate = computed(
  () => !editMode.value && (createTypeMeta.value?.platform === 'k8s' || form.value.platform === 'k8s'),
)
const showManifestEditor = computed(() => form.value.platform === 'k8s')

const { goBack } = useFootprintBack(
  editMode.value
    ? { name: 'DeployUnitDetail', params: { id: route.params.id } }
    : { name: 'DeployUnitCreate' },
)

const loading = ref(false)
const submitting = ref(false)
const appsLoading = ref(false)
const servicesLoading = ref(false)
const apps = ref([])
const services = ref([])
const selectedEnv = ref(null)
const facilityLoading = ref(false)
const facilityOptions = ref([])
const placementMode = ref('pool') // facility | pool
const nameAutoFilled = ref(true)
const yamlAutoSync = ref(true)
const yamlDirty = ref(false)
const yamlPreviewVisible = ref(false)
const resolvingYaml = ref(false)
const templateSourceHint = ref('')
const specLoading = ref(false)
const specOptions = ref([])
const specHint = ref('')
const appliedSpecResources = ref(null)
const SOURCE_LABEL = {
  tech_stack: '技术栈模版',
  language: '语言级模版',
  environment_default: '环境默认模版',
  builtin_starter: '内置起步模版',
  explicit: '指定模版',
  none: '无模版',
}

const form = ref({
  name: '',
  description: '',
  app_id: undefined,
  service_id: undefined,
  environment_id: undefined,
  env_name: '',
  platform: 'k8s',
  kind: 'deployment',
  status: 'active',
  spec_profile: 'general',
  deploy_spec_id: undefined,
  annotations: {},
  exposure: {
    type: 'none',
    port: 80,
    target_port: 8080,
    hosts: '',
  },
  target: {
    k8s_namespace: 'default',
    facility_ref: '',
    facility_pool: 'default',
    host_group_id: '',
    cpu_arch: '',
    region: '',
    account_ref: '',
  },
  workload_spec: {
    artifact_ref: '',
    artifact_tag: '',
    replicas: 1,
    manifest_yaml: '',
  },
  capacity_class: 'standard',
  release_shape: 'single',
  slot_role: 'stable',
  intended_session_type: '',
  lane_id: '',
  traffic_provider: '',
  gateway_facility_ref: '',
  registry_facility_ref: '',
  registry_service_name: '',
  registry_namespace_override: '',
  gateway_ref: '',
  backend_ref: '',
  traffic_binding_is_active: false,
})

const RELEASE_SHAPES_BY_CLASS = {
  standard: ['single', 'blue_green', 'multi_slot'],
  validation: ['pre_release', 'gray'],
}

const SLOT_ROLES_BY_SHAPE = {
  single: ['stable'],
  blue_green: ['blue', 'green'],
  pre_release: ['pre_release'],
  gray: ['gray'],
}

const releaseShapeOptions = computed(() => {
  const allowed = RELEASE_SHAPES_BY_CLASS[form.value.capacity_class] || RELEASE_SHAPES_BY_CLASS.standard
  return (DEPLOY_UNIT_RELEASE_SHAPE_OPTIONS || []).filter((o) => allowed.includes(o.value))
})

const slotRoleOptions = computed(() => {
  const shape = form.value.release_shape
  if (shape === 'multi_slot') {
    return multiSlotRoleOptions.value
  }
  const allowed = SLOT_ROLES_BY_SHAPE[shape] || []
  return (DEPLOY_UNIT_SLOT_ROLE_OPTIONS || []).filter((o) => allowed.includes(o.value))
})

// multi_slot 的槽位角色随正式方式语义化：
// - 金丝雀 canary：stable（主版本池）/ canary（验证槽），两槽不对等；
// - 灰度滚动 slot_rollout：slot_a/slot_b/slot_c…（对等、可交替）。
const multiSlotRoleOptions = computed(() => {
  if (form.value.intended_session_type === 'canary') {
    return (DEPLOY_UNIT_SLOT_ROLE_OPTIONS || []).filter(
      (o) => o.value === 'stable' || o.value === 'canary',
    )
  }
  return (DEPLOY_UNIT_SLOT_ROLE_OPTIONS || []).filter((o) => String(o.value).startsWith('slot_'))
})

// 切换正式方式时，把槽位角色归一到该方式的合法默认（金丝雀默认 stable，灰度滚动默认 slot_a）。
const onIntendedSessionTypeChange = () => {
  if (form.value.release_shape !== 'multi_slot') return
  const allowed = multiSlotRoleOptions.value.map((o) => o.value)
  if (!allowed.includes(form.value.slot_role)) {
    form.value.slot_role = allowed[0] || 'slot_a'
  }
}

const releaseNeedsLane = computed(() => form.value.release_shape && form.value.release_shape !== 'single')

const onCapacityClassChange = () => {
  const allowed = RELEASE_SHAPES_BY_CLASS[form.value.capacity_class] || RELEASE_SHAPES_BY_CLASS.standard
  if (!allowed.includes(form.value.release_shape)) {
    form.value.release_shape = allowed[0]
  }
  onReleaseShapeChange()
}

const onReleaseShapeChange = () => {
  if (form.value.release_shape !== 'multi_slot') {
    form.value.intended_session_type = ''
  } else {
    // A/B 双槽：默认「灰度」(A/B 交替)，其次金丝雀；用户可改。
    form.value.intended_session_type = 'slot_rollout'
  }
  if (form.value.release_shape === 'single') {
    form.value.lane_id = ''
    form.value.slot_role = 'stable'
    return
  }
  if (form.value.release_shape === 'multi_slot') {
    if (!String(form.value.slot_role || '').startsWith('slot_')) {
      form.value.slot_role = 'slot_a'
    }
    return
  }
  const allowed = SLOT_ROLES_BY_SHAPE[form.value.release_shape] || []
  if (!allowed.includes(form.value.slot_role)) {
    form.value.slot_role = allowed[0] || 'stable'
  }
}

const poolOptions = computed(() => {
  const set = new Set()
  for (const item of facilityOptions.value) {
    const p = String(item?.pool || '').trim()
    if (p) set.add(p)
  }
  if (!set.has('default')) set.add('default')
  return [...set].sort()
})

const kindOptions = computed(() => {
  const all = KIND_BY_PLATFORM[form.value.platform] || []
  const filter = createTypeMeta.value?.kindFilter
  if (filter?.length) {
    return all.filter((item) => filter.includes(item.value))
  }
  return all
})

const heroTitle = computed(() => {
  if (editMode.value) {
    return form.value.name.trim() || '编辑部署单元'
  }
  return createTypeMeta.value ? `新建${createTypeMeta.value.title}` : '新建部署单元'
})

const heroDesc = computed(() => {
  if (editMode.value) {
    return '更新描述、副本/规格与启停状态；投放目标创建后冻结。制品在快速部署时指定。'
  }
  if (createTypeMeta.value?.platform === 'k8s') {
    return '只定义部署单元（环境、目标、规格、暴露），不会立刻上线；制品在「快速部署」时再选。'
  }
  if (createTypeMeta.value) {
    return `${createTypeMeta.value.description} 创建仅写入配置，真正部署在快速部署时执行。`
  }
  return '选择服务、环境与运行形态，创建部署单元；真正部署在快速部署时执行。'
})

const kindExtraHint = computed(() => {
  if (createTypeMeta.value) {
    return `当前入口已锁定为 ${createTypeMeta.value.title}；形态决定工作负载编排方式（如 Deployment / StatefulSet）。`
  }
  const hit = kindOptions.value.find((k) => k.value === form.value.kind)
  return hit?.description
    ? `当前：${hit.label} — ${hit.description}`
    : '形态决定工作负载如何编排与调度。'
})

const exposureTypeHint = computed(() => {
  const map = {
    none: '不创建 Service，仅适合集群内直连或后续再配暴露。',
    cluster_ip: '集群内 ClusterIP，微服务互调的默认选择。',
    node_port: '通过节点端口从集群外访问，注意安全组与端口冲突。',
    load_balancer: '申请云 LB，适合直接对外；可能产生云费用。',
    ingress: '按域名/路径接入，请同时填写 Hosts。',
    host_port: '占用宿主机端口，多副本时需注意端口冲突。',
  }
  return map[form.value.exposure?.type] || '选择服务如何被访问。'
})

const composeImage = () => {
  // 创建单元不要求制品；YAML 骨架用占位镜像，真正镜像在快速部署时注入
  const ref = String(form.value.workload_spec.artifact_ref || '').trim()
  const tag = String(form.value.workload_spec.artifact_tag || '').trim()
  if (!ref) return 'app:placeholder'
  if (!tag || ref.includes(':')) return ref
  return `${ref}:${tag}`
}

const currentDeployMode = computed(() =>
  deployModeFromCreateType(createTypeMeta.value?.id, form.value.platform),
)

const specSelectPlaceholder = computed(() => {
  if (!form.value.environment_id) return '请先选择环境'
  if (!specLoading.value && !specOptions.value.length) return '该环境暂无规格，请先导入'
  if (!form.value.spec_profile) return '请先选择规格类型'
  if (!filteredSpecOptions.value.length) return '该类型下暂无规格'
  return '已按类型预填默认规格，可改选'
})

const specSelectExtra = computed(() => {
  if (!form.value.environment_id) return '选定环境后加载该部署方式下的规格'
  if (!specLoading.value && !specOptions.value.length) {
    return '请到环境详情 →「部署规格」导入推荐规格后再选'
  }
  if (!form.value.spec_profile) return '先选类型，再选尺码规格'
  return '切换规格类型会自动填入该类型默认规格'
})

const PROFILE_DESC_FALLBACK = {
  general: '均衡配比，适合大多数业务服务',
  cpu: '计算密集：编解码、批处理、高并发计算',
  memory: '内存密集：JVM、缓存、大数据内存计算',
  io: '存储/吞吐密集：日志、文件、本地缓存盘',
}

const mapProfileOption = (p) => ({
  value: p.value,
  label: p.label || dsProfileLabel(p.value),
  description: p.description || PROFILE_DESC_FALLBACK[p.value] || '',
})

const specProfileOptions = computed(() => {
  const builtins = dsBuiltinProfiles().map(mapProfileOption)
  if (editMode.value) return builtins
  const items = specOptions.value || []
  const available = new Set(items.map((s) => String(s.profile || '')))
  const list = builtins.filter((p) => available.has(p.value))
  for (const profile of available) {
    if (!list.some((p) => p.value === profile) && profile) {
      list.push(mapProfileOption({ value: profile, label: dsProfileLabel(profile) }))
    }
  }
  return list.length ? list : builtins
})

const SIZE_ORDER = ['tiny', 'small', 'medium', 'large', 'xlarge']

const filteredSpecOptions = computed(() => {
  const profile = form.value.spec_profile
  if (!profile) return []
  return [...(specOptions.value || [])]
    .filter((s) => String(s.profile || '') === profile)
    .sort((a, b) => {
      if (!!b.is_default !== !!a.is_default) return a.is_default ? -1 : 1
      const ia = SIZE_ORDER.indexOf(a.size)
      const ib = SIZE_ORDER.indexOf(b.size)
      return (ia < 0 ? 99 : ia) - (ib < 0 ? 99 : ib)
    })
})

const specOptionLabel = (s) => {
  const size = s?.size ? dsSizeLabel(s.size) : ''
  const summary = formatSpecSummary(s?.spec, s?.deploy_mode || currentDeployMode.value)
  const name = size || s?.display_name || s?.name || s?.id || '-'
  const res = summary.primary ? ` · ${summary.primary}` : ''
  return `${name}${s?.is_default ? '（默认）' : ''}${res}`
}

const specSummaryOf = (s) => formatSpecSummary(s?.spec, s?.deploy_mode || currentDeployMode.value)

const syncProfileFromSpecId = (specId) => {
  if (!specId) return
  const hit = (specOptions.value || []).find((s) => s.id === specId)
  if (hit?.profile) form.value.spec_profile = hit.profile
}

const pickDefaultSpecInProfile = (profile) => {
  const list = (specOptions.value || []).filter((s) => String(s.profile || '') === profile)
  if (!list.length) return undefined
  return (
    list.find((s) => s.is_default)?.id ||
    list.find((s) => s.size === 'medium')?.id ||
    list[0]?.id
  )
}

const onSpecProfileChange = async (profile) => {
  const next = String(profile || '').trim()
  form.value.spec_profile = next
  if (!next) {
    form.value.deploy_spec_id = undefined
    if (!editMode.value) await resolveAndApplySpec()
    return
  }
  if (editMode.value) return
  const current = (specOptions.value || []).find((s) => s.id === form.value.deploy_spec_id)
  if (!current || String(current.profile || '') !== next) {
    form.value.deploy_spec_id = pickDefaultSpecInProfile(next)
  }
  await onDeploySpecPick()
}

const buildManifestTemplate = () => {
  const res = appliedSpecResources.value || {}
  return buildDefaultDeploymentYaml({
    name: form.value.name || 'app',
    namespace: form.value.target.k8s_namespace || 'default',
    image: composeImage(),
    replicas: form.value.workload_spec.replicas ?? 1,
    containerPort: form.value.exposure.target_port || 8080,
    cpuRequest: res.cpu_request,
    cpuLimit: res.cpu_limit,
    memoryRequest: res.memory_request,
    memoryLimit: res.memory_limit,
  })
}

const applySpecPayload = (specRow, source) => {
  const s = specRow?.spec || {}
  appliedSpecResources.value = { ...s }
  // 期望副本按环境默认（非生产 1 / 生产 2），不随规格 recommended_* 覆盖
  const profileLabel = specRow?.profile ? dsProfileLabel(specRow.profile) : ''
  const sizeLabel = specRow?.size ? dsSizeLabel(specRow.size) : ''
  const title =
    [profileLabel, sizeLabel].filter(Boolean).join(' · ') ||
    specRow.display_name ||
    specRow.name
  const label =
    source === 'explicit'
      ? `规格 · ${title}`
      : source === 'environment_default'
        ? `该类型默认 · ${title}`
        : ''
  specHint.value = label || (source === 'none' ? '该规格类型尚未设默认，可手填' : '')
}

const loadSpecOptions = async (envIdArg) => {
  const envId = String(envIdArg || form.value.environment_id || '').trim()
  if (!envId || editMode.value) {
    specOptions.value = []
    form.value.deploy_spec_id = undefined
    return
  }
  specLoading.value = true
  try {
    const resp = await API.mdeploy.DeploySpecList({
      environment_id: envId,
      deploy_mode: currentDeployMode.value,
      page_size: 200,
      page_number: 1,
    })
    const items = resp?.items || []
    specOptions.value = items
    if (
      form.value.deploy_spec_id &&
      !items.some((s) => s.id === form.value.deploy_spec_id)
    ) {
      form.value.deploy_spec_id = undefined
    }
    syncProfileFromSpecId(form.value.deploy_spec_id)
    if (!form.value.spec_profile) {
      const def = items.find((s) => s.is_default) || items.find((s) => s.profile === 'general')
      form.value.spec_profile = def?.profile || items[0]?.profile || ''
    }
    // 规格类型已定但未选手动规格时，默认填入该类型下推荐档（默认 / medium）
    if (form.value.spec_profile && !form.value.deploy_spec_id) {
      form.value.deploy_spec_id = pickDefaultSpecInProfile(form.value.spec_profile)
    }
  } catch {
    specOptions.value = []
  } finally {
    specLoading.value = false
  }
  if (!editMode.value && form.value.environment_id) {
    await resolveAndApplySpec()
  }
}

const resolveAndApplySpec = async () => {
  if (editMode.value || !form.value.environment_id) {
    appliedSpecResources.value = null
    specHint.value = ''
    return
  }
  try {
    const resolved = await API.mdeploy.ResolveDeploySpec({
      environment_id: form.value.environment_id,
      deploy_mode: currentDeployMode.value,
      profile: form.value.spec_profile || undefined,
      deploy_spec_id: form.value.deploy_spec_id || undefined,
    })
    if (resolved?.spec) {
      if (!form.value.deploy_spec_id && resolved.spec.id) {
        form.value.deploy_spec_id = resolved.spec.id
        if (resolved.spec.profile && !form.value.spec_profile) {
          form.value.spec_profile = resolved.spec.profile
        }
      } else if (resolved.spec.profile) {
        form.value.spec_profile = resolved.spec.profile
      }
      applySpecPayload(resolved.spec, resolved.source)
    } else {
      appliedSpecResources.value = null
      specHint.value = resolved?.message || '尚未设置默认规格'
    }
  } catch {
    appliedSpecResources.value = null
    specHint.value = '规格解析失败'
  }
}

const onDeploySpecPick = async () => {
  await resolveAndApplySpec()
  if (showManifestEditor.value && yamlAutoSync.value) {
    await resolveAndFillYaml(true)
  }
}

const selectedServiceMeta = () => {
  const svc = services.value.find((item) => item.id === form.value.service_id)
  return {
    language: String(svc?.language || '').trim(),
    tech_stack: String(svc?.tech_stack || '').trim(),
  }
}

const buildRenderPayload = (content, contentFormat, templateId) => ({
  environment_id: form.value.environment_id,
  template_id: templateId || undefined,
  content: content || undefined,
  content_format: contentFormat || 'yaml_gotmpl',
  app_id: form.value.app_id,
  service_id: form.value.service_id,
  unit_name: form.value.name || 'app',
  platform: form.value.platform,
  kind: form.value.kind,
  target: {
    k8s_namespace: form.value.target.k8s_namespace || 'default',
    facility_pool: form.value.target.facility_pool,
    facility_ref: form.value.target.facility_ref,
  },
  workload: {
    artifact_ref: form.value.workload_spec.artifact_ref,
    artifact_tag: form.value.workload_spec.artifact_tag,
    replicas: form.value.workload_spec.replicas ?? 1,
  },
  exposure: {
    type: form.value.exposure.type,
    port: form.value.exposure.port,
    target_port: form.value.exposure.target_port || 8080,
  },
  params: {},
  redact: true,
})

const applyLocalYamlFallback = (hint) => {
  form.value.workload_spec.manifest_yaml = buildManifestTemplate()
  templateSourceHint.value = hint
  yamlDirty.value = false
}

const resolveAndFillYaml = async (force = false) => {
  if (!showManifestEditor.value || editMode.value) return
  if (!force && form.value.workload_spec.manifest_yaml?.trim() && !yamlAutoSync.value) return
  if (!form.value.environment_id) {
    applyLocalYamlFallback('本地默认骨架（选择环境后将解析部署模版）')
    if (force) yamlAutoSync.value = true
    return
  }
  resolvingYaml.value = true
  try {
    await resolveAndApplySpec()
    const meta = selectedServiceMeta()
    const resolved = await API.mdeploy.ResolveDeployTemplate({
      environment_id: form.value.environment_id,
      platform: form.value.platform,
      kind: form.value.kind,
      language: meta.language,
      tech_stack: meta.tech_stack,
    })
    const content = resolved?.template?.content || ''
    const format = resolved?.template?.content_format || 'yaml_gotmpl'
    const source = resolved?.source || 'none'
    const tplId =
      source === 'builtin_starter' || source === 'none' ? undefined : resolved?.template?.id
    if (!content) {
      applyLocalYamlFallback(resolved?.message || '无可用模版，请手写 YAML')
      if (force) yamlAutoSync.value = true
      return
    }
    const rendered = await API.mdeploy.RenderDeployTemplate(
      buildRenderPayload(content, format, tplId),
    )
    form.value.workload_spec.manifest_yaml = rendered?.content || content
    const label = SOURCE_LABEL[source] || source
    templateSourceHint.value = resolved?.message ? `${label} · ${resolved.message}` : label
    yamlDirty.value = false
    if (force) yamlAutoSync.value = true
  } catch {
    applyLocalYamlFallback('模版解析失败，已回退本地骨架（可手写）')
    if (force) yamlAutoSync.value = true
  } finally {
    resolvingYaml.value = false
  }
}

const ensureManifestYaml = (force = false) => {
  resolveAndFillYaml(force)
}

const syncYamlFromBasics = () => {
  if (editMode.value || !yamlAutoSync.value || !showManifestEditor.value) return
  resolveAndFillYaml(false)
}

const resetManifestYaml = async () => {
  yamlAutoSync.value = true
  await resolveAndFillYaml(true)
  Message.success('已按当前环境/服务重新解析模版')
}

const onNameManualEdit = () => {
  nameAutoFilled.value = false
  syncYamlFromBasics()
}

const loadFacilities = async (environmentId) => {
  const envId = String(environmentId || '').trim()
  if (!envId) {
    facilityOptions.value = []
    return
  }
  facilityLoading.value = true
  try {
    const resp = await API.cmdb.FacilityList({
      environment_id: envId,
      kind: 'kubernetes',
      page_size: 200,
      page_number: 1,
    })
    facilityOptions.value = (resp?.items || []).filter((i) => i.enabled !== false)
  } catch {
    facilityOptions.value = []
  } finally {
    facilityLoading.value = false
  }
}

const onPlacementModeChange = () => {
  if (placementMode.value === 'facility') {
    form.value.target.facility_pool = ''
  } else {
    form.value.target.facility_ref = ''
    if (!form.value.target.facility_pool) {
      form.value.target.facility_pool = 'default'
    }
  }
}

const onFacilityPick = () => {
  if (form.value.target.facility_ref) {
    placementMode.value = 'facility'
    form.value.target.facility_pool = ''
  }
}

const onPoolPick = () => {
  if (form.value.target.facility_pool) {
    placementMode.value = 'pool'
    form.value.target.facility_ref = ''
  }
}

const applyCreateTypePreset = () => {
  const meta = createTypeMeta.value
  if (!meta || editMode.value) return
  form.value.platform = meta.platform
  form.value.kind = meta.defaultKind
  onPlatformChange(meta.platform)
  if (meta.lockKind) {
    form.value.kind = meta.defaultKind
  }
  if (meta.platform === 'k8s') {
    placementMode.value = 'pool'
    form.value.target.facility_pool = 'default'
    form.value.target.facility_ref = ''
    form.value.target.k8s_namespace = form.value.target.k8s_namespace || 'default'
    ensureManifestYaml(true)
  }
}

const SESSION_TYPE_TO_SHAPE = {
  blue_green: { capacity_class: 'standard', release_shape: 'blue_green' },
  canary: { capacity_class: 'standard', release_shape: 'multi_slot' },
  slot_rollout: { capacity_class: 'standard', release_shape: 'multi_slot' },
  gray: { capacity_class: 'validation', release_shape: 'gray' },
  rolling: { capacity_class: 'standard', release_shape: 'single' },
  sequential: { capacity_class: 'standard', release_shape: 'single' },
}

/** 详情页「补齐对端」跳转：消费 lane_id / slot_role / 归属 query */
const applyLaneSiblingPrefill = async () => {
  if (editMode.value) return
  const q = route.query || {}
  const laneId = String(q.lane_id || '').trim()
  if (!laneId) return

  const sessionType = String(q.session_type || '').trim()
  const mapped = SESSION_TYPE_TO_SHAPE[sessionType]
  const capacity = String(q.capacity_class || mapped?.capacity_class || 'standard').trim()
  const shape = String(q.release_shape || mapped?.release_shape || 'blue_green').trim()
  const slot = String(q.slot_role || '').trim()

  form.value.capacity_class = capacity
  form.value.release_shape = shape
  onReleaseShapeChange()
  if (shape === 'multi_slot') {
    if (sessionType === 'canary') {
      form.value.intended_session_type = 'canary'
    } else if (sessionType === 'slot_rollout') {
      form.value.intended_session_type = 'slot_rollout'
    }
  } else if (shape === 'gray' || sessionType === 'gray') {
    form.value.intended_session_type = 'gray'
  }
  if (slot) {
    form.value.slot_role = slot
  }
  form.value.lane_id = laneId

  const appId = String(q.app_id || '').trim()
  const serviceId = String(q.service_id || '').trim()
  const envId = String(q.environment_id || '').trim()

  if (appId) {
    form.value.app_id = appId
    await loadServices(appId)
    if (serviceId) {
      form.value.service_id = serviceId
      const svc = services.value.find((item) => item.id === serviceId)
      const base = sanitizeK8sName(svc?.name || svc?.display_name || 'unit')
      form.value.name = sanitizeK8sName(`${base}-${slot || 'slot'}`)
      nameAutoFilled.value = true
    }
  }
  if (envId) {
    form.value.environment_id = envId
    // EnvSelectField 异步拉环境；先触发投放/规格加载
    onEnvChange({ id: envId, name: form.value.env_name || '' })
  }

  laneSiblingPrefill.value = {
    lane_id: laneId,
    slot_role: form.value.slot_role,
  }
}

const defaultReplicasForEnv = (env) => {
  if (!env) return 1
  if (env.is_production === true) return 2
  if (env.is_production === false) return 1
  const t = String(env.env_type || env.type || '').toLowerCase()
  return t === 'prod' || t === 'dr' ? 2 : 1
}

const onEnvChange = (env) => {
  selectedEnv.value = env
  form.value.env_name = env?.name || ''
  if (!editMode.value) {
    form.value.target.facility_ref = ''
    if (placementMode.value === 'pool') {
      form.value.target.facility_pool = form.value.target.facility_pool || 'default'
    }
    form.value.workload_spec.replicas = defaultReplicasForEnv(env)
  }
  const envId = env?.id || form.value.environment_id
  loadFacilities(envId)
  if (!editMode.value) {
    loadSpecOptions(envId).then(() => resolveAndApplySpec()).then(() => {
      if (showManifestEditor.value) resolveAndFillYaml(true)
    })
  }
}

const onPlatformChange = (platform) => {
  if (kindLocked.value && createTypeMeta.value?.defaultKind) {
    form.value.kind = createTypeMeta.value.defaultKind
    return
  }
  const options = KIND_BY_PLATFORM[platform] || []
  const filtered = createTypeMeta.value?.kindFilter?.length
    ? options.filter((item) => createTypeMeta.value.kindFilter.includes(item.value))
    : options
  if (!filtered.some((item) => item.value === form.value.kind)) {
    form.value.kind = filtered[0]?.value || 'opaque'
  }
}

const onKindChange = () => {
  if (showManifestEditor.value) ensureManifestYaml(true)
}

watch(
  () => form.value.platform,
  () => {
    if (!editMode.value) onPlatformChange(form.value.platform)
  },
)

watch(
  () => [form.value.environment_id, currentDeployMode.value],
  ([envId]) => {
    if (editMode.value) return
    if (!envId) {
      specOptions.value = []
      form.value.deploy_spec_id = undefined
      return
    }
    loadSpecOptions(envId)
  },
)

const onAppChange = async (appId) => {
  form.value.service_id = undefined
  services.value = []
  if (!appId) return
  await loadServices(appId)
}

const onServiceChange = (serviceId) => {
  const svc = services.value.find((item) => item.id === serviceId)
  if (!svc) return
  if (!editMode.value && nameAutoFilled.value) {
    form.value.name = sanitizeK8sName(svc.name || svc.display_name || '')
  }
  if (!editMode.value && showManifestEditor.value && yamlAutoSync.value) {
    resolveAndFillYaml(true)
  }
}

const loadApps = async () => {
  appsLoading.value = true
  try {
    const resp = await API.flow.ApplicationList({ page_size: 200, page_number: 1 })
    apps.value = resp?.items || []
  } catch {
    apps.value = []
  } finally {
    appsLoading.value = false
  }
}

const loadServices = async (appId) => {
  if (!appId) {
    services.value = []
    return
  }
  servicesLoading.value = true
  try {
    const resp = await API.flow.AppServiceList(appId, { page_size: 200, page_number: 1 })
    services.value = resp?.items || []
  } catch {
    services.value = []
  } finally {
    servicesLoading.value = false
  }
}

const fillForm = (data) => {
  const ref = data.target?.facility_ref || data.target?.cluster_ref || ''
  const pool = data.target?.facility_pool || data.target?.cluster_pool || ''
  placementMode.value = ref ? 'facility' : 'pool'
  form.value = {
    name: data.name || '',
    description: data.description || '',
    app_id: data.app_id,
    service_id: data.service_id,
    environment_id: data.environment_id,
    env_name: data.env_name || '',
    platform: data.platform || 'k8s',
    kind: data.kind || 'deployment',
    status: data.status || 'active',
    spec_profile: data.spec_profile || data.annotations?.['mdeploy.io/deploy_spec_profile'] || 'general',
    deploy_spec_id: data.deploy_spec_id || data.annotations?.['mdeploy.io/deploy_spec_id'] || undefined,
    annotations: { ...(data.annotations || {}) },
    exposure: {
      type: data.exposure?.type || 'none',
      port: data.exposure?.ports?.[0]?.port || 80,
      target_port: data.exposure?.ports?.[0]?.target_port || data.exposure?.ports?.[0]?.port || 8080,
      hosts: (data.exposure?.hosts || []).join(','),
    },
    target: {
      k8s_namespace: data.target?.k8s_namespace || '',
      facility_ref: ref,
      facility_pool: pool,
      host_group_id: data.target?.host_group_id || '',
      cpu_arch: data.target?.cpu_arch || data.target?.extras?.cpu_arch || '',
      region: data.target?.region || '',
      account_ref: data.target?.account_ref || '',
    },
    workload_spec: {
      artifact_ref: data.workload_spec?.artifact_ref || '',
      artifact_tag: data.workload_spec?.artifact_tag || '',
      replicas: data.workload_spec?.replicas ?? 1,
      manifest_yaml:
        data.workload_spec?.kind_spec?.manifest_yaml ||
        data.workload_spec?.kind_spec?.deployment_yaml ||
        '',
    },
    capacity_class: data.capacity_class || 'standard',
    release_shape: data.release_shape || 'single',
    slot_role: data.slot_role || 'stable',
    intended_session_type: data.intended_session_type || '',
    lane_id: data.lane_id || '',
    traffic_provider: data.traffic_binding?.provider || '',
    gateway_facility_ref: data.traffic_binding?.gateway_facility_ref || '',
    registry_facility_ref: data.registry_binding?.registry_facility_ref || '',
    registry_service_name: data.registry_binding?.registry_service_name || '',
    registry_namespace_override: data.registry_binding?.registry_namespace_override || '',
    gateway_ref: data.traffic_binding?.gateway_ref || '',
    backend_ref: data.traffic_binding?.backend_ref || '',
    traffic_binding_is_active: !!data.traffic_binding?.is_active,
  }
  nameAutoFilled.value = false
  yamlAutoSync.value = false
  if (showManifestEditor.value && !form.value.workload_spec.manifest_yaml) {
    ensureManifestYaml(true)
  }
}

const loadDetail = async () => {
  if (!editMode.value) return
  loading.value = true
  try {
    const data = await API.mdeploy.DeployUnitDetail(unitId.value)
    fillForm(data)
    if (data.app_id) await loadServices(data.app_id)
    if (data.environment_id) await loadFacilities(data.environment_id)
  } catch (e) {
    Message.error(e?.message || '加载部署单元失败')
  } finally {
    loading.value = false
  }
}

const buildPayload = () => {
  const target = {}
  if (form.value.platform === 'k8s') {
    if (form.value.target.k8s_namespace) target.k8s_namespace = form.value.target.k8s_namespace
    if (!editMode.value) {
      if (placementMode.value === 'facility') {
        if (form.value.target.facility_ref) {
          target.facility_ref = form.value.target.facility_ref
          target.cluster_ref = form.value.target.facility_ref
        }
      } else if (form.value.target.facility_pool) {
        target.facility_pool = form.value.target.facility_pool
        target.cluster_pool = form.value.target.facility_pool
      }
    } else {
      // 编辑态保持原值（投放目标冻结，一般不会改；仍按单选语义输出）
      if (form.value.target.facility_ref) {
        target.facility_ref = form.value.target.facility_ref
        target.cluster_ref = form.value.target.facility_ref
      } else if (form.value.target.facility_pool) {
        target.facility_pool = form.value.target.facility_pool
        target.cluster_pool = form.value.target.facility_pool
      }
    }
  } else if (form.value.platform === 'vm') {
    if (form.value.target.host_group_id) target.host_group_id = form.value.target.host_group_id
  } else if (form.value.platform === 'aws') {
    if (form.value.target.region) target.region = form.value.target.region
    if (form.value.target.account_ref) target.account_ref = form.value.target.account_ref
  }
  if (form.value.target.cpu_arch) target.cpu_arch = form.value.target.cpu_arch

  const kind_spec = {}
  if (showManifestEditor.value && form.value.workload_spec.manifest_yaml?.trim()) {
    kind_spec.manifest_yaml = form.value.workload_spec.manifest_yaml
    kind_spec.deployment_yaml = form.value.workload_spec.manifest_yaml
  }
  if (appliedSpecResources.value && Object.keys(appliedSpecResources.value).length) {
    kind_spec.resources = { ...appliedSpecResources.value }
  }

  // 制品在「快速部署」时指定；创建不传。编辑保留已有期望态，避免误清空。
  const workload_spec = {
    artifact_ref: editMode.value
      ? (form.value.workload_spec.artifact_ref || undefined)
      : undefined,
    artifact_tag: editMode.value
      ? (form.value.workload_spec.artifact_tag || undefined)
      : undefined,
    replicas:
      form.value.workload_spec.replicas === null || form.value.workload_spec.replicas === undefined
        ? undefined
        : form.value.workload_spec.replicas,
    kind_spec,
  }

  const annotations = { ...(form.value.annotations || {}) }
  // Pipeline 模板在「发起部署」时选择，创建/编辑单元不再写入默认模板 Annotation
  // 规格类型 / 规格 Id 已落库字段，不再写 annotation
  delete annotations['mdeploy.io/deploy_spec_id']
  delete annotations['mdeploy.io/deploy_spec_profile']

  const hosts = String(form.value.exposure.hosts || '')
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  const exposure = {
    enabled: form.value.exposure.type !== 'none',
    type: form.value.exposure.type || 'none',
    ports: form.value.exposure.port
      ? [{
          name: 'http',
          port: form.value.exposure.port,
          target_port: form.value.exposure.target_port || form.value.exposure.port,
          protocol: 'TCP',
        }]
      : [],
    hosts,
  }

  return {
    name: form.value.name.trim(),
    description: form.value.description.trim(),
    app_id: form.value.app_id,
    service_id: form.value.service_id,
    environment_id: form.value.environment_id,
    env_name: form.value.env_name || selectedEnv.value?.name || '',
    platform: form.value.platform,
    kind: form.value.kind,
    spec_profile: String(form.value.spec_profile || 'general').trim(),
    deploy_spec_id: form.value.deploy_spec_id || undefined,
    capacity_class: form.value.capacity_class || 'standard',
    release_shape: form.value.release_shape || 'single',
    slot_role: form.value.slot_role || 'stable',
    intended_session_type:
      form.value.release_shape === 'multi_slot'
        ? form.value.intended_session_type || 'slot_rollout'
        : undefined,
    lane_id: releaseNeedsLane.value ? String(form.value.lane_id || '').trim() : undefined,
    traffic_binding: (form.value.traffic_provider ||
      form.value.gateway_facility_ref ||
      form.value.gateway_ref ||
      form.value.backend_ref)
      ? {
          provider: form.value.traffic_provider || undefined,
          gateway_facility_ref: form.value.gateway_facility_ref || undefined,
          gateway_ref: form.value.gateway_ref || undefined,
          backend_ref: form.value.backend_ref || undefined,
          is_active: !!form.value.traffic_binding_is_active,
        }
      : undefined,
    registry_binding:
      form.value.registry_facility_ref ||
      form.value.registry_service_name ||
      form.value.registry_namespace_override
        ? {
            registry_facility_ref: form.value.registry_facility_ref || undefined,
            registry_service_name: form.value.registry_service_name || undefined,
            registry_namespace_override: form.value.registry_namespace_override || undefined,
          }
        : undefined,
    target,
    workload_spec,
    annotations,
    exposure,
  }
}

const handleSubmit = async () => {
  const payload = buildPayload()
  if (!payload.name) {
    Message.warning('请输入名称')
    return
  }
  if (!editMode.value) {
    if (!payload.app_id || !payload.service_id || !payload.environment_id) {
      Message.warning('请完善应用、服务与环境')
      return
    }
    if (!payload.spec_profile) {
      Message.warning('请选择规格类型（通用 / CPU / 内存 / IO）')
      return
    }
    if (envBlocksDeploy(selectedEnv.value)) {
      Message.warning('当前环境不可用于新建部署')
      return
    }
    if (releaseNeedsLane.value && !payload.lane_id) {
      Message.warning('请填写泳道 ID（蓝绿/多槽/验证槽必填）')
      return
    }
    if (form.value.platform === 'k8s') {
      if (placementMode.value === 'facility' && !payload.target.facility_ref) {
        Message.warning('请选择公共设施，或切换为同构调度池')
        return
      }
      if (placementMode.value === 'pool' && !payload.target.facility_pool) {
        Message.warning('请填写同构调度池，或切换为指定公共设施')
        return
      }
      if (payload.target.facility_ref && payload.target.facility_pool) {
        Message.warning('公共设施与同构调度池只能二选一')
        return
      }
    }
    if (showManifestEditor.value) {
      if (!payload.workload_spec.kind_spec?.manifest_yaml?.trim()) {
        Message.warning('Workload YAML 为空，请先重新解析模版')
        return
      }
    }
  }

  submitting.value = true
  try {
    if (editMode.value) {
      await API.mdeploy.UpdateDeployUnit(unitId.value, {
        description: payload.description,
        status: form.value.status,
        workload_spec: payload.workload_spec,
        annotations: payload.annotations,
        exposure: payload.exposure,
        spec_profile: payload.spec_profile,
        deploy_spec_id: payload.deploy_spec_id,
        traffic_binding: payload.traffic_binding,
      })
      Message.success('已保存')
      goBack()
    } else {
      const created = await API.mdeploy.CreateDeployUnit(payload)
      Message.success('创建成功')
      router.push({ name: 'DeployUnitDetail', params: { id: created.id } })
    }
  } catch (e) {
    Message.error(e?.message || (editMode.value ? '保存失败' : '创建失败'))
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureDeployUnitCatalog()
  await ensureDeploySpecCatalog()
  await loadApps()
  if (editMode.value) {
    await loadDetail()
    return
  }
  if (!createTypeMeta.value) {
    router.replace({ name: 'DeployUnitCreate' })
    return
  }
  applyCreateTypePreset()
  await applyLaneSiblingPrefill()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.wizard-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 20px;
  align-items: start;
  width: 100%;
}

.wizard-form {
  min-width: 0;
}

.wizard-tip {
  margin-bottom: 20px;
  font-size: 13px;
  line-height: 1.6;
}

.unit-preview {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.unit-preview-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  word-break: break-all;
}

.unit-preview-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.unit-preview-hint {
  margin: 10px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.deploy-unit-form :deep(.arco-form-item-extra) {
  line-height: 1.5;
}

.form-section-head {
  margin: 20px 0 12px;
}
.form-section-head:first-child {
  margin-top: 0;
}
.form-section-title {
  margin: 0;
  color: var(--color-text-1);
  font-size: 15px;
  font-weight: 600;
}
.form-section-desc {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.option-meta,
.option-muted {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.spec-profile-opt {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 2px 0;
}
.spec-profile-opt-title {
  font-weight: 600;
  color: var(--color-text-1);
}
.spec-profile-opt-desc {
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.4;
}

.spec-opt {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 2px 0;
  min-width: 0;
}
.spec-opt-top {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.spec-opt-size {
  font-weight: 600;
  color: var(--color-text-1);
}
.spec-opt-cost {
  margin-left: auto;
  font-size: 12px;
  color: rgb(var(--primary-6));
  font-variant-numeric: tabular-nums;
}
.spec-opt-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.spec-opt-chip {
  font-size: 12px;
  line-height: 1.4;
  color: var(--color-text-3);
  padding: 0 6px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
  border-radius: 0;
}

.yaml-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
}

.yaml-label-row {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.yaml-hint {
  color: var(--color-text-3);
  font-size: 12px;
}

@media (max-width: 1100px) {
  .wizard-layout {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>

<style>
/* Select 下拉 teleport 到 body，需非 scoped */
.deploy-spec-select-dropdown {
  min-width: 420px !important;
  max-width: 560px;
}
.deploy-spec-select-dropdown .arco-select-option {
  height: auto !important;
  line-height: 1.4;
  padding: 8px 12px;
}
.deploy-spec-select-dropdown .arco-select-group-title {
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.02em;
  color: var(--color-text-1);
  background: rgba(var(--primary-6), 0.06);
  border-left: 3px solid rgb(var(--primary-6));
  padding: 8px 12px;
  line-height: 1.4;
}
</style>

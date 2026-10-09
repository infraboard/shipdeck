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
              {{ editMode ? '编辑' : cloneMode ? '克隆' : '新建' }}
            </a-tag>
            <a-tag v-if="cloneMode && cloneSourceLabel" size="small" color="cyan">
              来自 {{ cloneSourceLabel }}
            </a-tag>
            <template v-if="editMode && form.name">
              <a-tag size="small" color="gray">{{ form.name }}</a-tag>
              <a-tag size="small" color="arcoblue">{{ envTypeLabel(form.type) }}</a-tag>
              <a-tag size="small" color="purple">{{ envPurposeLabel(form.purpose) }}</a-tag>
            </template>
          </div>
          <p class="detail-hero-desc">{{ heroDesc }}</p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction code="cmdb.env:manage" :block-reason="submitBlockReason">
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                {{ editMode ? '保存更改' : '创建环境' }}
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-alert
            v-if="cloneMode"
            type="info"
            class="clone-tip"
            :show-icon="true"
            :title="cloneTipTitle"
          >
            已预填源环境配置（类型、用途、平台、可见性等）。治理开关按所选类型默认套用，不会照搬源环境的生产级/审批设置。请改环境编码后再创建；不会复制设施、模板与部署单元。
          </a-alert>
          <a-form :model="form" layout="vertical" class="env-form">
            <section class="form-section">
              <div class="form-section-head">
                <h3 class="form-section-title">基础信息</h3>
                <p class="form-section-desc">环境编码与类型创建后不可改；用途与公告可随时调整。</p>
              </div>
              <div class="form-grid">
              <a-form-item
                label="环境编码"
                field="name"
                tooltip="空间内唯一的短标识（如 dev、prod），创建后不可修改，供流水线与发布引用"
                :rules="[{ required: true, message: '请输入环境编码' }]"
              >
                <a-input
                  v-model="form.name"
                  placeholder="如 dev / staging / prod"
                  allow-clear
                  :disabled="editMode"
                />
              </a-form-item>
              <a-form-item
                label="展示名称"
                field="display_name"
                tooltip="给人看的友好名称，可随时修改，不影响系统引用"
              >
                <a-input v-model="form.display_name" placeholder="如 开发环境" allow-clear />
              </a-form-item>
              <a-form-item
                v-if="editMode"
                label="类型"
                field="type"
                tooltip="环境所处的生命周期阶段，创建后不可修改"
              >
                <div class="readonly-field">
                  <a-tag color="arcoblue">{{ envTypeLabel(form.type) }}</a-tag>
                  <span class="readonly-field-hint">{{ form.type }}</span>
                </div>
              </a-form-item>
              <a-form-item
                v-else
                label="类型"
                field="type"
                class="is-full"
                tooltip="环境所处的生命周期阶段，用于区分发布策略与风险级别；创建后不可修改"
                :rules="[{ required: true, message: '请选择类型' }]"
              >
                <div class="purpose-cards">
                  <button
                    v-for="opt in ENV_TYPE_OPTIONS"
                    :key="opt.value"
                    type="button"
                    class="purpose-card"
                    :class="{ 'is-active': form.type === opt.value }"
                    @click="setEnvType(opt.value)"
                  >
                    <span class="purpose-card-label">{{ opt.label }}</span>
                    <span class="purpose-card-hint">{{ opt.value }}</span>
                  </button>
                </div>
              </a-form-item>
              <a-form-item
                label="用途"
                field="purpose"
                class="is-full"
                tooltip="类型下的细分场景；例如测试环境可分为业务测试与压测，便于隔离与筛选"
                :rules="[{ required: true, message: '请选择用途' }]"
              >
                <div class="purpose-cards">
                  <button
                    v-for="opt in purposeOptions"
                    :key="opt.value"
                    type="button"
                    class="purpose-card"
                    :class="{ 'is-active': form.purpose === opt.value }"
                    @click="form.purpose = opt.value"
                  >
                    <span class="purpose-card-label">{{ opt.label }}</span>
                    <span v-if="opt.hint" class="purpose-card-hint">{{ opt.hint }}</span>
                  </button>
                </div>
              </a-form-item>
              <a-form-item
                label="环境公告 (Markdown)"
                field="description"
                class="is-full"
                tooltip="公示用途、准入条件、使用方式、注意事项等；支持 Markdown，详情页会渲染展示"
              >
                <a-textarea
                  v-model="form.description"
                  :placeholder="announcementPlaceholder"
                  :auto-size="{ minRows: 4, maxRows: 10 }"
                  allow-clear
                />
                <template #extra>
                  支持 Markdown（标题、加粗、列表、链接、代码等），用于向团队公示该环境的用法与规范。
                </template>
              </a-form-item>
              <a-form-item
                v-if="editMode"
                label="生命周期状态"
                field="status"
                class="is-full"
                :tooltip="ENV_LIFECYCLE_TOOLTIP"
              >
                <a-select
                  v-model="form.status"
                  placeholder="选择状态"
                  class="status-select"
                  :format-label="formatStatusLabel"
                  :trigger-props="{ contentClass: 'env-status-select-dropdown' }"
                >
                  <a-option
                    v-for="opt in statusOptions"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                  >
                    <div class="status-opt-block">
                      <span class="status-opt-title">{{ opt.label }}</span>
                      <span v-if="opt.hint" class="status-opt-hint">{{ opt.hint }}</span>
                    </div>
                  </a-option>
                </a-select>
                <template #extra>
                  <div v-if="statusExtra" class="lifecycle-extra-current">{{ statusExtra }}</div>
                </template>
              </a-form-item>
            </div>
            <div v-if="editMode" class="lifecycle-guide-wrap">
              <EnvLifecycleGuide :current-status="form.status" />
            </div>
            </section>

            <template v-if="editMode && form.status === 'setup'">
              <section class="form-section form-section-alert">
              <a-alert
                type="info"
                show-icon
                title="筹备中：环境尚未正式服役"
                style="margin-bottom: 16px"
              >
                请完成集群 / 网络 / 凭证 / 准入等准备后，将状态切换为「可用」。筹备期间不可作为正式部署目标；若放弃筹备可直接切到「已关闭」。
              </a-alert>
              </section>
            </template>

            <template v-if="editMode && form.status === 'sunsetting'">
              <section class="form-section">
              <div class="form-section-head">
                <h3 class="form-section-title">即将关闭公告</h3>
                <p class="form-section-desc">过渡期资源尚未释放，用户选择该环境时将看到此公告。</p>
              </div>
              <a-alert
                type="warning"
                show-icon
                title="请填写关闭原因与迁移目标"
                style="margin-bottom: 12px"
              >
                确认关闭后进入「已关闭」，届时禁止部署但资源仍保留。
              </a-alert>
              <div class="form-grid">
                <a-form-item
                  label="关闭公告 (Markdown)"
                  field="deprecation_notice"
                  class="is-full"
                  tooltip="支持 Markdown：标题、列表、加粗、链接、代码块等；选择该环境时会渲染展示"
                  :rules="[{ required: true, message: '请填写关闭公告' }]"
                >
                  <a-textarea
                    v-model="form.deprecation_notice"
                    :placeholder="noticePlaceholder"
                    :auto-size="{ minRows: 4, maxRows: 10 }"
                    allow-clear
                  />
                  <template #extra>
                    支持 Markdown（标题、加粗、列表、链接、代码等），选择该环境时会按 Markdown 渲染。
                  </template>
                </a-form-item>
                <a-form-item
                  label="建议迁移环境"
                  field="migrate_to"
                  tooltip="用户选中本环境时，提示改部署到该目标环境"
                  :rules="[{ required: true, message: '请选择建议迁移环境' }]"
                >
                  <a-select
                    v-model="form.migrate_to"
                    placeholder="选择目标环境"
                    allow-clear
                    allow-search
                    :loading="migrateEnvLoading"
                  >
                    <a-option
                      v-for="item in migrateEnvOptions"
                      :key="item.id"
                      :value="item.id"
                      :label="item.display_name || item.name"
                    >
                      {{ item.display_name || item.name }}
                      <span class="option-muted">{{ item.name }}</span>
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item
                  label="计划关闭时间"
                  field="sunset_at"
                  tooltip="计划进入「已关闭」的时间，便于团队倒排迁移"
                >
                  <a-date-picker
                    v-model="form.sunset_at"
                    show-time
                    format="YYYY-MM-DD HH:mm"
                    value-format="YYYY-MM-DD HH:mm:ss"
                    style="width: 100%"
                    placeholder="选择计划关闭时间"
                    allow-clear
                  />
                </a-form-item>
                <a-form-item
                  label="关闭策略"
                  field="deprecation_policy"
                  tooltip="仅提示：仍可部署；禁止新建：拦截新发布；禁止一切：全面拦截部署"
                >
                  <a-select v-model="form.deprecation_policy" placeholder="选择策略">
                    <a-option
                      v-for="opt in ENV_DEPRECATION_POLICY_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
              </div>
              </section>
            </template>

            <template v-if="editMode && (form.status === 'retired' || form.status === 'archived')">
              <section class="form-section">
              <div class="form-section-head">
                <h3 class="form-section-title">资源释放</h3>
                <p class="form-section-desc">「已关闭」禁止部署但不等同资源销毁；归档前须确认释放状态。</p>
              </div>
              <a-alert
                :type="form.status === 'archived' ? 'error' : 'info'"
                show-icon
                :title="form.status === 'archived'
                  ? '已归档：须确认资源已释放或平台不托管'
                  : '已关闭：逻辑下线，资源默认仍保留'"
                style="margin-bottom: 12px"
              >
                「已关闭」禁止部署但不等同资源销毁。完成回收后将释放状态设为「已释放 / 平台不托管」，方可归档。
              </a-alert>
              <div class="form-grid">
                <a-form-item
                  label="资源释放状态"
                  field="resource_release_status"
                  tooltip="none 未释放；pending 回收中；released 已释放；external 平台不托管"
                  :rules="form.status === 'archived'
                    ? [{ required: true, message: '归档须确认资源释放状态' }]
                    : []"
                >
                  <a-select
                    v-model="form.resource_release_status"
                    placeholder="选择释放状态"
                  >
                    <a-option
                      v-for="opt in ENV_RESOURCE_RELEASE_OPTIONS"
                      :key="opt.value"
                      :value="opt.value"
                    >
                      {{ opt.label }}
                    </a-option>
                  </a-select>
                </a-form-item>
                <a-form-item
                  label="释放备注 / 工单"
                  field="resource_release_note"
                  tooltip="记录回收工单号或处置说明，便于审计"
                >
                  <a-input
                    v-model="form.resource_release_note"
                    placeholder="工单号或备注"
                    allow-clear
                  />
                </a-form-item>
              </div>
              </section>
            </template>

            <section class="form-section">
            <div class="form-section-head">
              <h3 class="form-section-title">可见性</h3>
              <p class="form-section-desc">控制哪些项目空间可将本环境选为部署目标。</p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="公开范围"
                field="visibility"
                class="is-full"
                tooltip="公共：平台内所有项目空间都能选用；私有：仅白名单中的空间可用。归属空间始终可管理该环境"
              >
                <div class="visibility-cards">
                  <button
                    type="button"
                    class="visibility-card"
                    :class="{ 'is-active': form.visibility === 'public' }"
                    @click="form.visibility = 'public'"
                  >
                    <span class="visibility-card-title">公共</span>
                    <span class="visibility-card-desc">平台内所有项目空间均可选用</span>
                  </button>
                  <button
                    type="button"
                    class="visibility-card"
                    :class="{ 'is-active': form.visibility === 'private' }"
                    @click="form.visibility = 'private'"
                  >
                    <span class="visibility-card-title">私有</span>
                    <span class="visibility-card-desc">仅白名单中的空间可用</span>
                  </button>
                </div>
              </a-form-item>
              <a-form-item
                v-if="form.visibility === 'private'"
                label="可用空间"
                field="visible_namespaces"
                class="is-full"
                tooltip="允许使用该环境的项目空间编码列表，可多选；创建空间会自动加入列表"
                :rules="[{ required: true, message: '请至少选择一个空间' }]"
              >
                <a-select
                  v-model="form.visible_namespaces"
                  multiple
                  allow-clear
                  allow-search
                  placeholder="选择可使用该环境的空间"
                >
                  <a-option
                    v-for="ns in namespaceOptions"
                    :key="ns.value"
                    :value="ns.value"
                  >
                    {{ ns.label }}
                  </a-option>
                </a-select>
              </a-form-item>
            </div>
            </section>

            <section class="form-section">
            <div class="form-section-head">
              <h3 class="form-section-title">运行平台</h3>
              <p class="form-section-desc">云厂商、地域与账号密钥，用于资产同步与资源展示。</p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="平台类型"
                field="provider"
                tooltip="环境所在的运行平台，如自建机房、公有云或 Kubernetes 集群"
              >
                <a-select v-model="form.provider" placeholder="选择平台">
                  <a-option
                    v-for="opt in ENV_PROVIDER_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-option>
                </a-select>
              </a-form-item>
              <a-form-item
                label="资源地域列表"
                field="resource_regions"
                class="is-full"
                tooltip="本环境云资源所在地域编码列表；资产同步时从此列表选择。腾讯云轻量示例：ap-shanghai、ap-beijing（勿用 cn-beijing）"
              >
                <a-select
                  v-model="form.resource_regions"
                  multiple
                  allow-create
                  allow-clear
                  allow-search
                  placeholder="输入后回车添加，如 ap-shanghai"
                />
              </a-form-item>
              <a-form-item
                label="主地域"
                field="region"
                tooltip="默认/主地域；留空则取资源地域列表第一项。列表与资源详情展示用"
              >
                <a-input v-model="form.region" placeholder="可选，默认取列表首项" allow-clear />
              </a-form-item>
              <a-form-item
                label="可用区"
                field="zone"
                tooltip="更细粒度的可用区或机房分区，如 cn-hangzhou-a；可选填"
              >
                <a-input v-model="form.zone" placeholder="如 cn-hangzhou-a" allow-clear />
              </a-form-item>
              <a-form-item
                label="云账号 / 项目 ID"
                field="account_id"
                tooltip="环境级云账号明文标识（非密钥）"
              >
                <a-input v-model="form.account_id" placeholder="云账号或项目标识（非密钥）" allow-clear />
              </a-form-item>
              <a-form-item
                label="云账号密钥"
                field="cloud_account_secret_id"
                class="is-full"
                :class="{ 'is-focus-target': focusCloudSecret }"
                tooltip="本环境资产同步等云 API 所用密钥；在运维「密钥管理」维护，环境只存引用不落明文"
              >
                <div ref="cloudSecretFieldRef" class="cloud-secret-field">
                  <a-select
                    ref="cloudSecretSelectRef"
                    v-model="form.cloud_account_secret_id"
                    placeholder="选择云账号密钥"
                    allow-clear
                    allow-search
                    :loading="secretLoading"
                  >
                    <a-option
                      v-for="item in cloudSecretOptions"
                      :key="item.id"
                      :value="item.id"
                      :label="item.secret_name"
                    >
                      {{ item.secret_name }}
                      <span class="option-muted">
                        {{ secretSecurityLevelLabel(item.security_level) }}
                        · {{ item.secret_desc || item.id }}
                      </span>
                    </a-option>
                  </a-select>
                </div>
                <template #extra>
                  用于本环境资产同步，不在 Job / 流水线参数里另选。没有合适的？先去
                  <router-link
                    :to="{ name: 'OpsSecretCreate', query: { kind: 'cloud_account' } }"
                    target="_blank"
                  >
                    密钥管理创建云账号密钥
                  </router-link>
                  ，再回来关联。
                </template>
              </a-form-item>
              <a-form-item
                label="VPC / 网络 ID"
                field="vpc_id"
                tooltip="预留对接网络资产，填写专有网络或 VPC 标识，便于后续绑定"
              >
                <a-input v-model="form.vpc_id" placeholder="预留对接网络资产" allow-clear />
              </a-form-item>
              <a-form-item label="控制台地址" field="console_url" tooltip="云控制台或运维门户链接">
                <a-input v-model="form.console_url" placeholder="https://..." allow-clear />
              </a-form-item>
            </div>
            </section>

            <section class="form-section">
            <div class="form-section-head">
              <h3 class="form-section-title">治理与责任人</h3>
              <p class="form-section-desc">
                负责人与审批策略；治理开关随环境类型联动
                <template v-if="governancePreset.hint">（{{ governancePreset.hint }}）</template>。
              </p>
            </div>
            <div class="form-grid">
              <a-form-item
                label="负责人"
                field="owners"
                tooltip="从用户列表多选，最多 3 人；列表第一位为主负责人，用于问题升级与变更沟通"
              >
                <a-select
                  v-model="form.owners"
                  placeholder="用户名"
                  multiple
                  allow-search
                  allow-clear
                  :max-tag-count="3"
                  :loading="usersLoading"
                  @change="onOwnersChange"
                >
                  <a-option
                    v-for="user in users"
                    :key="user.id"
                    :value="user.user_name"
                    :label="user.nick_name || user.user_name"
                    :disabled="isOwnerOptionDisabled(user.user_name)"
                  >
                    {{ user.nick_name || user.user_name }}
                    <span class="option-muted">({{ user.user_name }})</span>
                  </a-option>
                </a-select>
                <template #extra>最多 3 人，第一位为主负责人</template>
              </a-form-item>
              <a-form-item
                label="负责团队"
                field="owner_team"
                tooltip="运维或业务归属团队名称，便于组织协作"
              >
                <a-input v-model="form.owner_team" placeholder="团队名称" allow-clear />
              </a-form-item>
              <a-form-item
                label="排序"
                field="sort_order"
                tooltip="列表展示顺序，数字越小越靠前；同类环境可用 10、20、30 预留插入空间"
              >
                <a-input-number v-model="form.sort_order" :min="0" style="width: 100%" />
              </a-form-item>
              <div
                class="governance-panel is-full"
                :class="{ 'has-approval': form.require_approval }"
              >
                <div class="governance-switches">
                  <div class="governance-switch">
                    <div class="governance-switch-main">
                      <span class="governance-switch-label">生产级</span>
                      <span class="governance-switch-desc">
                        {{
                          governancePreset.lock_production
                            ? '生产 / 灾备类型强制开启，影响发布策略'
                            : '标记后发布流程通常更严格；开发 / 测试一般保持关闭'
                        }}
                      </span>
                    </div>
                    <a-switch
                      v-model="form.is_production"
                      :disabled="governanceProductionLocked"
                    />
                  </div>
                  <div class="governance-switch">
                    <div class="governance-switch-main">
                      <span class="governance-switch-label">部署需审批</span>
                      <span class="governance-switch-desc">
                        {{
                          form.type === 'dev' || form.type === 'test'
                            ? '开发 / 测试默认可直发；需要门禁时再打开'
                            : '向该环境发起部署须审批通过'
                        }}
                      </span>
                    </div>
                    <a-switch v-model="form.require_approval" />
                  </div>
                  <div class="governance-switch">
                    <div class="governance-switch-main">
                      <span class="governance-switch-label">允许调试</span>
                      <span class="governance-switch-desc">
                        {{
                          form.is_production || form.type === 'prod' || form.type === 'dr' || form.type === 'pre'
                            ? '生产级建议关闭以降低风险'
                            : '开发 / 测试默认可调试'
                        }}
                      </span>
                    </div>
                    <a-switch v-model="form.allow_debug" />
                  </div>
                  <div class="governance-switch">
                    <div class="governance-switch-main">
                      <span class="governance-switch-label">Shipdeck 自身环境</span>
                      <span class="governance-switch-desc">
                        只有承载平台自己服务的那个环境才打开。打开后本环境的网关算「内部」（可以和平台同集群）；
                        其余环境一律按「外部」处理 —— 网关必须登记成宿主/节点/域名这类可达地址，不能是集群内地址。
                      </span>
                    </div>
                    <a-switch v-model="form.is_platform_env" />
                  </div>
                </div>
                <div v-if="form.require_approval" class="governance-approval">
                  <a-form-item
                    class="is-full"
                    label="审批角色"
                    tooltip="可准入发版阶段的空间角色；留空则默认 ns_admin / biz_ops"
                  >
                    <a-select
                      v-model="form.approver_roles"
                      multiple
                      allow-clear
                      placeholder="留空使用默认审批角色"
                      :options="ENV_SOD_ROLE_OPTIONS"
                    />
                  </a-form-item>
                  <a-form-item
                    class="is-full"
                    label="执行角色"
                    tooltip="可打开执行面（Session/Program）的空间角色；留空则默认 biz_dev / biz_ops / ns_admin"
                  >
                    <a-select
                      v-model="form.executor_roles"
                      multiple
                      allow-clear
                      placeholder="留空使用默认执行角色"
                      :options="ENV_SOD_ROLE_OPTIONS"
                    />
                  </a-form-item>
                  <a-alert
                    v-if="sodRoleOverlap.length"
                    type="warning"
                    class="sod-overlap-alert"
                    :show-icon="true"
                  >
                    审批与执行角色有交集：{{ sodRoleOverlap.join('、') }}。
                    若空间开启「核心服务 SoD 互斥」，含 critical 服务的发版会在启动/准入/去发布时被拦截。
                    建议审批与执行拆到不同角色集。
                  </a-alert>
                  <div class="governance-switch is-nested">
                    <div class="governance-switch-main">
                      <span class="governance-switch-label">禁止创建人自批</span>
                      <span class="governance-switch-desc">发版单创建人不可自己通过准入</span>
                    </div>
                    <a-switch v-model="form.forbid_self_approve" />
                  </div>
                </div>
              </div>
            </div>
            </section>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import EnvLifecycleGuide from '@/components/EnvLifecycleGuide.vue'
import {
  ENV_DEPRECATION_POLICY_OPTIONS,
  ENV_LIFECYCLE_TOOLTIP,
  ENV_PROVIDER_OPTIONS,
  ENV_RESOURCE_RELEASE_OPTIONS,
  ENV_SOD_ROLE_OPTIONS,
  ENV_TYPE_OPTIONS,
  ensureEnvironmentCatalog,
  envAllowedStatusOptions,
  envGovernanceDefaultsForType,
  envPurposeLabel,
  envPurposeOptionsForType,
  envStatusHint,
  envTypeLabel,
  normalizeEnvStatus,
} from '@/utils/environment'
import { SYSTEM_NS_CODE } from '@/utils/namespace'
import { ensureSecretCatalog, secretSecurityLevelLabel } from '@/utils/secret'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'EnvManage' })

const loading = ref(false)
const submitting = ref(false)
const usersLoading = ref(false)
const migrateEnvLoading = ref(false)
const secretLoading = ref(false)
const users = ref([])
const namespaceOptions = ref([])
const migrateEnvOptions = ref([])
const cloudSecretOptions = ref([])
const cloudSecretFieldRef = ref(null)
const cloudSecretSelectRef = ref(null)
const focusCloudSecret = ref(false)
const loadedStatus = ref('active')
const cloneSourceLabel = ref('')
const envId = computed(() => route.params.id)
const editMode = computed(() => !!envId.value)
const cloneFromId = computed(() => {
  if (editMode.value) return ''
  return String(route.query.clone || '').trim()
})
const cloneMode = computed(() => !!cloneFromId.value)

/** 合并 resource_regions 与主地域，去空去重 */
const normalizeResourceRegions = (list, primary) => {
  const out = []
  const seen = new Set()
  const push = (v) => {
    const s = String(v || '').trim()
    if (!s || seen.has(s)) return
    seen.add(s)
    out.push(s)
  }
  ;(Array.isArray(list) ? list : []).forEach(push)
  push(primary)
  return out
}

const statusOptions = computed(() => envAllowedStatusOptions(loadedStatus.value))

const formatStatusLabel = (data) => data?.label || ''

const statusExtra = computed(() => {
  const hint = envStatusHint(form.value.status)
  if (form.value.status === loadedStatus.value) {
    return hint ? `当前：${hint}` : ''
  }
  return hint
    ? `将变更为：${hint}（合法路径：筹备中→可用→即将关闭→已关闭→已归档）`
    : '合法路径：筹备中→可用→即将关闭→已关闭→已归档'
})

const announcementPlaceholder = [
  '支持 Markdown，公示环境用法，例如：',
  '## 用途',
  '生产发布与灰度发布',
  '## 准入',
  '- 须走变更审批',
  '- 禁止直接调试',
].join('\n')

const noticePlaceholder = [
  '支持 Markdown，例如：',
  '**原因**：机房迁移',
  '- 影响：新建部署请改用目标环境',
  '- 截止：见下方计划关闭时间',
].join('\n')

const form = ref({
  name: '',
  display_name: '',
  type: 'dev',
  purpose: 'general',
  status: 'active',
  description: '',
  deprecation_notice: '',
  migrate_to: undefined,
  sunset_at: undefined,
  deprecation_policy: 'warn',
  resource_release_status: 'none',
  resource_release_note: '',
  visibility: 'private',
  visible_namespaces: [],
  provider: 'idc',
  resource_regions: ['ap-shanghai'],
  region: 'ap-shanghai',
  zone: '',
  account_id: '',
  cloud_account_secret_id: undefined,
  vpc_id: '',
  console_url: '',
  owners: [],
  owner_team: '',
  sort_order: 0,
  is_production: false,
  is_platform_env: false,
  require_approval: false,
  approver_roles: [],
  executor_roles: [],
  forbid_self_approve: true,
  allow_debug: true,
})

const purposeOptions = computed(() => envPurposeOptionsForType(form.value.type))

/** 与后端 environment.DefaultApproverRoles / DefaultExecutorRoles 对齐（留空时） */
const DEFAULT_APPROVER_ROLES = ['ns_admin', 'biz_ops']
const DEFAULT_EXECUTOR_ROLES = ['biz_dev', 'biz_ops', 'ns_admin']

const sodRoleOverlap = computed(() => {
  if (!form.value.require_approval) return []
  const approvers = (form.value.approver_roles || []).length
    ? form.value.approver_roles
    : DEFAULT_APPROVER_ROLES
  const executors = (form.value.executor_roles || []).length
    ? form.value.executor_roles
    : DEFAULT_EXECUTOR_ROLES
  const set = new Set(approvers.map((r) => String(r).trim()).filter(Boolean))
  const out = []
  const seen = new Set()
  for (const r of executors) {
    const v = String(r).trim()
    if (!v || !set.has(v) || seen.has(v)) continue
    seen.add(v)
    out.push(v)
  }
  return out
})

const governancePreset = computed(() => envGovernanceDefaultsForType(form.value.type))

/** 生产 / 灾备：生产级开关锁定；编辑页若源数据已是生产级类型同样锁定 */
const governanceProductionLocked = computed(() => {
  if (governancePreset.value.lock_production) return true
  return editMode.value && (form.value.type === 'prod' || form.value.type === 'dr')
})

const submitBlockReason = computed(() => {
  if (!editMode.value && !form.value.name?.trim()) return '请填写环境编码'
  if (!form.value.type) return '请选择环境类型'
  if (!form.value.purpose) return '请选择用途'
  if (form.value.visibility === 'private' && !(form.value.visible_namespaces || []).length) {
    return '私有环境请至少选择一个可用空间'
  }
  if (editMode.value && form.value.status === 'sunsetting') {
    if (!form.value.deprecation_notice?.trim()) return '即将关闭状态请填写关闭公告'
    if (!form.value.migrate_to) return '即将关闭状态请选择建议迁移环境'
  }
  if (editMode.value && form.value.status === 'archived') {
    const rel = form.value.resource_release_status
    if (rel !== 'released' && rel !== 'external') {
      return '归档前请将资源释放状态设为「已释放」或「平台不托管」'
    }
  }
  return ''
})

const setEnvType = (value) => {
  if (form.value.type === value) return
  form.value.type = value
  onTypeChange()
}

const applyGovernanceDefaults = () => {
  const preset = envGovernanceDefaultsForType(form.value.type)
  form.value.is_production = preset.is_production
  form.value.require_approval = preset.require_approval
  form.value.allow_debug = preset.allow_debug
}

const onTypeChange = () => {
  const allowed = purposeOptions.value.map((o) => o.value)
  if (!allowed.includes(form.value.purpose)) {
    form.value.purpose = 'general'
  }
  // 新建 / 克隆：切换类型时按 catalog 重套治理默认
  if (!editMode.value) {
    applyGovernanceDefaults()
  }
}

const heroTitle = computed(() => {
  if (editMode.value) return form.value.display_name || form.value.name || '编辑环境'
  if (cloneMode.value) return '克隆环境'
  return '新建环境'
})

const heroDesc = computed(() => {
  if (editMode.value) return '更新环境公告、生命周期与运行平台配置'
  if (cloneMode.value) {
    return cloneSourceLabel.value
      ? `基于「${cloneSourceLabel.value}」预填表单；改编码后创建新环境`
      : '基于源环境预填表单；改编码后创建新环境'
  }
  return '定义部署目标环境，创建后默认为「筹备中」，完成准备后再切可用'
})

const cloneTipTitle = computed(() =>
  cloneSourceLabel.value ? `已从「${cloneSourceLabel.value}」填充` : '已从源环境填充',
)
const toApiSunsetAt = (value) => {
  if (!value) return null
  const date = new Date(String(value).replace(/-/g, '/'))
  if (Number.isNaN(date.getTime())) return null
  return date.toISOString()
}

const fromApiSunsetAt = (value) => {
  if (!value) return undefined
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return undefined
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

const normalizeOwners = (list) => {
  const seen = new Set()
  const out = []
  for (const item of list || []) {
    const name = String(item || '').trim()
    if (!name || seen.has(name)) continue
    seen.add(name)
    out.push(name)
    if (out.length >= 3) break
  }
  return out
}

const onOwnersChange = (val) => {
  const next = normalizeOwners(val)
  if ((val || []).length > 3) {
    Message.warning('负责人最多选择 3 人')
  }
  form.value.owners = next
}

const isOwnerOptionDisabled = (userName) => {
  const selected = form.value.owners || []
  return selected.length >= 3 && !selected.includes(userName)
}

const fillForm = (data) => {
  const owners = normalizeOwners(
    data.owners?.length ? data.owners : data.owner ? [data.owner] : [],
  )
  form.value = {
    name: data.name || '',
    display_name: data.display_name || '',
    type: data.type || 'dev',
    purpose: data.purpose || 'general',
    status: normalizeEnvStatus(data.status || 'active'),
    description: data.description || '',
    deprecation_notice: data.deprecation_notice || '',
    migrate_to: data.migrate_to || undefined,
    sunset_at: fromApiSunsetAt(data.sunset_at),
    deprecation_policy: data.deprecation_policy || 'warn',
    resource_release_status: data.resource_release_status || 'none',
    resource_release_note: data.resource_release_note || '',
    visibility: data.visibility || 'private',
    visible_namespaces: [...(data.visible_namespaces || [])],
    provider: data.provider || 'idc',
    resource_regions: normalizeResourceRegions(data.resource_regions, data.region),
    region: data.region || '',
    zone: data.zone || '',
    account_id: data.account_id || '',
    cloud_account_secret_id: data.cloud_account_secret_id || undefined,
    vpc_id: data.vpc_id || '',
    console_url: data.console_url || '',
    owners,
    owner_team: data.owner_team || '',
    sort_order: data.sort_order || 0,
    is_production: !!data.is_production,
    is_platform_env: !!data.is_platform_env,
    require_approval: !!data.require_approval,
    approver_roles: [...(data.approver_roles || [])],
    executor_roles: [...(data.executor_roles || [])],
    forbid_self_approve: data.forbid_self_approve !== false,
    allow_debug: data.allow_debug !== false,
  }
  loadedStatus.value = form.value.status
  if (envGovernanceDefaultsForType(form.value.type).lock_production) {
    form.value.is_production = true
  }
}

/** 克隆：复制可复用配置，清空唯一标识与生命周期终态字段 */
const fillFormFromClone = (data) => {
  fillForm(data || {})
  const srcName = String(data?.name || '').trim()
  const srcTitle = String(data?.display_name || srcName || '').trim()
  cloneSourceLabel.value = srcTitle || srcName || '源环境'
  form.value.name = srcName ? `${srcName}-copy` : ''
  form.value.display_name = srcTitle ? `${srcTitle}（副本）` : ''
  form.value.status = 'setup'
  form.value.deprecation_notice = ''
  form.value.migrate_to = undefined
  form.value.sunset_at = undefined
  form.value.deprecation_policy = 'warn'
  form.value.resource_release_status = 'none'
  form.value.resource_release_note = ''
  loadedStatus.value = 'setup'
  // 治理按类型默认，不沿用源环境脏数据（如开发却标生产级）
  applyGovernanceDefaults()
}

const loadDetail = async () => {
  if (!editMode.value) return
  try {
    loading.value = true
    const data = await API.cmdb.EnvironmentDetail(envId.value)
    fillForm(data || {})
  } finally {
    loading.value = false
  }
}

const loadCloneSource = async () => {
  if (!cloneMode.value) return
  try {
    loading.value = true
    const data = await API.cmdb.EnvironmentDetail(cloneFromId.value)
    fillFormFromClone(data || {})
  } catch (e) {
    cloneSourceLabel.value = ''
    Message.error(e?.message || '加载源环境失败，请手动填写')
  } finally {
    loading.value = false
  }
}

const buildPayload = () => {
  const regions = normalizeResourceRegions(form.value.resource_regions, form.value.region)
  const region = form.value.region.trim() || regions[0] || ''
  const payload = {
    display_name: form.value.display_name.trim(),
    purpose: form.value.purpose || 'general',
    description: form.value.description.trim(),
    deprecation_notice: form.value.deprecation_notice.trim(),
    migrate_to: form.value.migrate_to || '',
    sunset_at: toApiSunsetAt(form.value.sunset_at),
    deprecation_policy: form.value.deprecation_policy || 'warn',
    resource_release_status: form.value.resource_release_status || 'none',
    resource_release_note: form.value.resource_release_note.trim(),
    visibility: form.value.visibility,
    visible_namespaces:
      form.value.visibility === 'private' ? [...form.value.visible_namespaces] : [],
    provider: form.value.provider,
    resource_regions: regions,
    region,
    zone: form.value.zone.trim(),
    account_id: form.value.account_id.trim(),
    cloud_account_secret_id: form.value.cloud_account_secret_id || '',
    vpc_id: form.value.vpc_id.trim(),
    console_url: form.value.console_url.trim(),
    owners: normalizeOwners(form.value.owners),
    owner_team: form.value.owner_team.trim(),
    sort_order: Number(form.value.sort_order) || 0,
    is_production: !!form.value.is_production,
    is_platform_env: !!form.value.is_platform_env,
    require_approval: !!form.value.require_approval,
    approver_roles: form.value.require_approval
      ? [...(form.value.approver_roles || [])]
      : [],
    executor_roles: form.value.require_approval
      ? [...(form.value.executor_roles || [])]
      : [],
    forbid_self_approve: form.value.require_approval
      ? form.value.forbid_self_approve !== false
      : true,
    allow_debug: !!form.value.allow_debug,
  }
  if (!editMode.value) {
    payload.name = form.value.name.trim()
    payload.type = form.value.type
  } else {
    payload.status = form.value.status
  }
  return payload
}

const loadCloudSecrets = async () => {
  secretLoading.value = true
  try {
    const resp = await API.flow.SecretList({
      page_size: 200,
      page_number: 1,
      namespace: SYSTEM_NS_CODE,
      label_kind: 'cloud_account',
      domain: 'ops',
    })
    const items = resp?.items || []
    // 已关联但尚未迁到 ops 的历史密钥：补进选项，避免编辑页空白
    const linkedId = form.value.cloud_account_secret_id
    if (linkedId && !items.some((s) => s.id === linkedId)) {
      try {
        const linked = await API.flow.SecretDetail(linkedId)
        if (linked) items.unshift(linked)
      } catch {
        /* ignore */
      }
    }
    cloudSecretOptions.value = items
  } catch {
    cloudSecretOptions.value = []
  } finally {
    secretLoading.value = false
  }
}

const loadUsers = async () => {
  try {
    usersLoading.value = true
    const resp = await API.mcenter.UserList({ page_size: 1000, page_number: 1 })
    users.value = resp?.items || []
  } catch {
    users.value = []
  } finally {
    usersLoading.value = false
  }
}

const loadNamespaces = async () => {
  try {
    const resp = await API.mcenter.NamespaceList({ page_size: 200, page_number: 1 })
    namespaceOptions.value = (resp?.items || [])
      .map((item) => ({
        value: item.code,
        label: item.name ? `${item.name}（${item.code}）` : item.code,
      }))
      .filter((item) => item.value)
  } catch {
    namespaceOptions.value = []
  }
}

const loadMigrateEnvOptions = async () => {
  if (!editMode.value) return
  try {
    migrateEnvLoading.value = true
    const resp = await API.cmdb.EnvironmentList({ page_size: 200, page_number: 1 })
    migrateEnvOptions.value = (resp?.items || []).filter(
      (item) => item.id !== envId.value && item.status !== 'archived',
    )
  } catch {
    migrateEnvOptions.value = []
  } finally {
    migrateEnvLoading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) {
    Message.error(submitBlockReason.value)
    return
  }
  try {
    submitting.value = true
    const payload = buildPayload()
    if (editMode.value) {
      await API.cmdb.UpdateEnvironment(envId.value, payload)
      Message.success('已保存')
      router.replace({ name: 'EnvDetail', params: { id: envId.value } })
    } else {
      const created = await API.cmdb.CreateEnvironment(payload)
      Message.success('环境已创建')
      router.replace({ name: 'EnvDetail', params: { id: created.id } })
    }
  } finally {
    submitting.value = false
  }
}

const focusCloudAccountSecretField = async () => {
  if (route.query.focus !== 'cloud_account_secret') return
  focusCloudSecret.value = true
  await nextTick()
  const el = cloudSecretFieldRef.value
  if (el?.scrollIntoView) {
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }
  Message.info('请在下方选择并关联云账号密钥')
  // 打开下拉，让用户立刻知道要选什么
  await nextTick()
  const select = cloudSecretSelectRef.value
  if (select?.focus) select.focus()
  // Arco Select 常见：触发内部 input 点击打开面板
  const trigger = el?.querySelector?.('.arco-select-view, .arco-select')
  trigger?.click?.()
  window.setTimeout(() => {
    focusCloudSecret.value = false
  }, 4000)
}

onMounted(async () => {
  await Promise.all([ensureEnvironmentCatalog(), ensureSecretCatalog()])
  await Promise.all([loadNamespaces(), loadUsers(), loadMigrateEnvOptions()])
  if (editMode.value) {
    await loadDetail()
  } else if (cloneMode.value) {
    await loadCloneSource()
  } else {
    applyGovernanceDefaults()
  }
  await loadCloudSecrets()
  await focusCloudAccountSecretField()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}
.clone-tip {
  margin-bottom: 20px;
}

.form-card {
  padding: 0;
  overflow: hidden;
}

.env-form {
  display: flex;
  flex-direction: column;
}

.form-section {
  padding: 20px 24px;
  border-bottom: 1px solid var(--color-border-2);
}

.form-section:last-child {
  border-bottom: none;
}

.form-section-alert {
  padding-top: 0;
  border-bottom: none;
}

.form-section-head {
  margin-bottom: 16px;
}

.form-section-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.form-section-desc {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.purpose-cards {
  display: flex;
  flex-direction: row;
  flex-wrap: wrap;
  gap: 10px;
}

.purpose-card {
  flex: 1 1 0;
  min-width: 140px;
  max-width: 220px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 12px 14px;
  text-align: left;
  border: 1px solid var(--color-border-2);
  background: #fff;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.purpose-card:hover {
  border-color: rgb(var(--primary-6));
}

.purpose-card.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
  box-shadow: 0 0 0 1px rgb(var(--primary-6));
}

.purpose-card-label {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.purpose-card-hint {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.visibility-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.visibility-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 14px 16px;
  text-align: left;
  border: 1px solid var(--color-border-2);
  background: #fff;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.visibility-card:hover {
  border-color: rgb(var(--primary-6));
}

.visibility-card.is-active {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.04);
  box-shadow: 0 0 0 1px rgb(var(--primary-6));
}

.visibility-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.visibility-card-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.governance-panel {
  margin-top: 8px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.governance-switches {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.governance-switch {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 16px;
  border-bottom: 1px solid var(--color-border-2);
}

.governance-switches .governance-switch:last-child {
  border-bottom: none;
}

.governance-panel.has-approval .governance-switches .governance-switch:last-child {
  border-bottom: 1px solid var(--color-border-2);
}

.governance-approval {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 18px 16px 10px;
  background: var(--color-bg-2);
}
.sod-overlap-alert {
  margin: 0 0 12px;
}

.governance-approval :deep(.arco-form-item) {
  margin-bottom: 16px;
}

.governance-approval :deep(.arco-form-item-label-col) {
  margin-bottom: 6px;
}

.governance-switch.is-nested {
  margin: 4px 0 4px;
  padding: 14px 0 6px;
  border-bottom: none;
  border-top: 1px solid var(--color-border-2);
}

.governance-switch-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.governance-switch-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text-1);
}

.governance-switch-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.readonly-field {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 32px;
}

.readonly-field-hint {
  font-size: 12px;
  color: var(--color-text-3);
  font-family: var(--font-family-mono, ui-monospace, monospace);
}

.form-hint {
  grid-column: 1 / -1;
  margin: 0 0 16px;
  padding: 12px 14px;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-2);
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.form-hint a,
.form-hint .hint-link {
  color: rgb(var(--primary-6));
  cursor: pointer;
  text-decoration: none;
}
.form-hint .hint-link:hover,
.form-hint a:hover {
  text-decoration: underline;
}

.form-grid :deep(.is-full) {
  grid-column: 1 / -1;
}

.option-muted {
  margin-left: 6px;
  color: var(--color-text-3);
  font-size: 12px;
}

.cloud-secret-field {
  width: 100%;
}

.form-grid :deep(.is-focus-target) {
  padding: 10px 12px;
  margin: 0 -12px 8px;
  border: 1px solid rgb(var(--primary-6));
  background: rgba(var(--primary-6), 0.06);
  transition: background 0.3s ease, border-color 0.3s ease;
}

.status-opt-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 2px 0;
  line-height: 1.45;
}

.status-opt-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.status-opt-hint {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-3);
}

.lifecycle-extra-current {
  color: var(--color-text-2);
}

.lifecycle-guide-wrap {
  width: 100%;
  max-width: 100%;
  min-width: 0;
  margin: 4px 24px 0;
  padding-bottom: 4px;
  box-sizing: border-box;
}

@media (max-width: 768px) {
  .form-grid {
    grid-template-columns: 1fr;
  }

  .purpose-cards {
    flex-direction: column;
  }

  .purpose-card {
    max-width: none;
  }

  .visibility-cards {
    grid-template-columns: 1fr;
  }

  .form-section {
    padding: 16px;
  }
}
</style>

<style>
/* 下拉层 teleport 到 body，需非 scoped */
.env-status-select-dropdown .arco-select-option {
  align-items: flex-start;
  height: auto;
  min-height: 36px;
  line-height: 1.45;
  padding: 10px 12px;
}

.env-status-select-dropdown .arco-select-option-content {
  overflow: visible;
  white-space: normal;
  text-overflow: unset;
}

.env-status-select-dropdown .arco-select-option-selected .status-opt-title,
.env-status-select-dropdown .arco-select-option-active .status-opt-title {
  color: rgb(var(--primary-6));
}
</style>

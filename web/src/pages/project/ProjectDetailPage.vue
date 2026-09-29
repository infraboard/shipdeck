<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading" class="detail-spin">
      <template v-if="detail">
        <section class="detail-hero">
          <a-button type="text" class="detail-hero-back" @click="goBack">
            <template #icon><icon-left /></template>
          </a-button>
          <div class="detail-hero-main">
            <div class="detail-hero-title-row">
              <h1 class="detail-hero-title">{{ detail.name }}</h1>
              <a-tag :color="detail.enabled ? 'green' : 'gray'" size="medium">
                {{ detail.enabled ? '已启用' : '已禁用' }}
              </a-tag>
              <a-tag v-if="namespaceSystemTag(detail.code)" color="orangered" size="medium">
                {{ namespaceSystemTag(detail.code) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.description || '暂无描述' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <PermAction code="mcenter.namespace:manage">
              <template #default="{ disabled }">
                <a-button type="primary" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line" @change="handleTabChange">
              <a-tab-pane key="basic" title="基础信息">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <h3 class="detail-block-title">基本信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">ID</div>
                          <div class="detail-field-value">{{ detail.id }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">名称</div>
                          <div class="detail-field-value">{{ detail.name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">编码</div>
                          <div class="detail-field-value">{{ detail.code }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">标签</div>
                          <div class="detail-field-value">
                            <a-space v-if="Object.keys(visibleLabels).length" wrap>
                              <a-tag
                                v-for="(value, key) in visibleLabels"
                                :key="key"
                                size="small"
                                color="arcoblue"
                              >
                                {{ key }}={{ value }}
                              </a-tag>
                            </a-space>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.description }">
                            {{ detail.description || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">归属与状态</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">负责人</div>
                          <div class="detail-field-value">
                            {{
                              detail.owner?.nick_name ||
                              detail.owner?.user_name ||
                              detail.owner_user_id ||
                              '-'
                            }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">空间管理员</div>
                          <div class="detail-field-value">
                            <a-space v-if="nsAdminMembers.length" wrap>
                              <a-tag
                                v-for="m in nsAdminMembers"
                                :key="m.user_id"
                                size="small"
                                color="purple"
                              >
                                {{ m.user?.nick_name || m.user?.user_name || m.user_id }}
                              </a-tag>
                            </a-space>
                            <span v-else class="is-muted">
                              未额外委托（负责人默认可管；也可绑「空间管理员」给同事）
                            </span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">启用状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="detail.enabled ? 'success' : 'default'"
                              :text="detail.enabled ? '已启用' : '已禁用'"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">图标</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.icon }">
                            {{ detail.icon || '-' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">父空间 ID</div>
                          <div class="detail-field-value">
                            {{ detail.parent_id || 0 }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">审计信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.created_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新人</div>
                          <div class="detail-field-value">{{ detail.update_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.updated_at) }}</div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <div class="delivery-card-head">
                        <div>
                          <h3 class="detail-block-title">交付配置</h3>
                          <p class="delivery-card-desc">
                            构建 / 发版策略独立维护：路径建议、准入与 CI 默认不在本页编辑。
                          </p>
                        </div>
                        <a-button type="outline" size="small" @click="activeTab = 'delivery'">
                          前往交付配置
                        </a-button>
                      </div>
                      <div class="basic-delivery-preview">
                        <span class="delivery-chip" :class="{ 'is-on': buildPolicyConfigured }">
                          构建 {{ buildPolicyConfigured ? '已配' : '待配' }}
                        </span>
                        <span class="delivery-chip" :class="{ 'is-on': releasePolicyConfigured }">
                          发版 {{ releasePolicyConfigured ? '已配' : '待配' }}
                        </span>
                        <span class="delivery-chip" :class="{ 'is-on': true }">
                          质量 {{ qualityPolicyCustom ? '加严' : '沿用系统' }}
                        </span>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="members">
                <template #title>
                  <span class="tab-title-with-badge">
                    项目成员
                    <a-badge
                      v-if="canReviewAccess && pendingAccessCount > 0"
                      :count="pendingAccessCount"
                      :max-count="99"
                      class="tab-pending-badge"
                    />
                  </span>
                </template>
                <div class="detail-tab-panel members-panel">
                  <DetailTabOverviewShell
                    title="项目成员"
                    :subtitle="membersSubtitle"
                  >
                    <template #actions>
                      <a-button
                        v-if="canManageMembers"
                        type="primary"
                        :loading="optionsLoading"
                        @click="openAddModal"
                      >
                        <template #icon><icon-plus /></template>
                        添加用户
                      </a-button>
                      <a-button
                        v-else-if="canCreateAccess"
                        type="primary"
                        @click="goApplyAccess"
                      >
                        申请权限
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="成员" :value="members.length" highlight />
                      <DetailTabMetricChip label="空间管理员" :value="nsAdminMembers.length" />
                      <DetailTabMetricChip
                        label="待审批"
                        :value="canReviewAccess ? pendingAccessCount : 0"
                      />
                      <DetailTabMetricChip label="临时授权" :value="temporaryMemberCount" />
                    </template>
                  </DetailTabOverviewShell>

                  <div
                    v-if="canReviewAccess && (pendingAccessCount > 0 || pendingListLoading || pendingRequests.length)"
                    class="members-pending-panel"
                  >
                    <div class="members-pending-head">
                      <span class="members-pending-title">
                        待审批权限申请
                        <a-badge
                          v-if="pendingAccessCount > 0"
                          :count="pendingAccessCount"
                          :max-count="99"
                          class="btn-inline-badge"
                        />
                      </span>
                      <a-button type="text" size="small" :loading="pendingListLoading" @click="loadPendingRequests">
                        刷新
                      </a-button>
                    </div>
                    <a-spin :loading="pendingListLoading">
                      <div v-if="pendingRequests.length" class="members-pending-list">
                        <div
                          v-for="item in pendingRequests"
                          :key="item.id"
                          class="members-pending-item"
                        >
                          <div class="members-pending-main">
                            <div class="members-pending-who">
                              {{ item.applicant_nick_name || item.applicant_name || '申请人' }}
                              申请「{{ item.target_role_display_name || item.target_role_name || '角色' }}」
                              <a-tag v-if="item.grant_type === 'temporary'" size="small" color="orangered">
                                临时
                              </a-tag>
                            </div>
                            <div v-if="item.reason" class="members-pending-reason">{{ item.reason }}</div>
                          </div>
                          <a-space>
                            <a-button type="text" status="success" size="small" @click="openReview(item, 'approve')">
                              同意
                            </a-button>
                            <a-button type="text" status="danger" size="small" @click="openReview(item, 'reject')">
                              拒绝
                            </a-button>
                          </a-space>
                        </div>
                      </div>
                      <a-empty v-else description="暂无待审申请，新申请会出现在这里" />
                    </a-spin>
                  </div>

                  <a-spin :loading="membersLoading" class="table-spin">
                    <div class="list-table-wrap">
                      <a-table
                        :columns="memberColumns"
                        :data="members"
                        :pagination="false"
                        :table-layout-fixed="true"
                        row-key="id"
                      >
                        <template #user="{ record }">
                          <div class="member-user-cell">
                            <div class="member-user-main">
                              <span class="primary-text">
                                {{
                                  record.user?.nick_name ||
                                  record.user?.user_name ||
                                  record.user_id
                                }}
                              </span>
                              <a-tag
                                v-if="record.user_id === detail.owner_user_id"
                                size="small"
                                color="orangered"
                              >
                                负责人
                              </a-tag>
                              <a-tag
                                v-if="memberHasRole(record, 'ns_admin')"
                                size="small"
                                color="purple"
                              >
                                空间管理员
                              </a-tag>
                            </div>
                            <span
                              v-if="record.user?.nick_name && record.user?.user_name"
                              class="muted-text"
                            >
                              {{ record.user.user_name }}
                            </span>
                          </div>
                        </template>

                        <template #role="{ record }">
                          <a-space v-if="record.roles?.length" wrap>
                            <a-tag
                              v-for="role in record.roles"
                              :key="role.id"
                              size="small"
                              :color="memberRoleTagColor(role.name)"
                            >
                              {{ role.display_name || role.name }}
                            </a-tag>
                          </a-space>
                          <span v-else class="is-muted">-</span>
                        </template>

                        <template #enabled="{ record }">
                          <a-badge
                            :status="record.enabled ? 'success' : 'default'"
                            :text="record.enabled ? '已启用' : '已禁用'"
                          />
                        </template>

                        <template #expired_at="{ record }">
                          <span v-if="!record.expired_at" class="is-muted">永久</span>
                          <a-tag v-else-if="isExpired(record.expired_at)" size="small" color="red">
                            已过期
                          </a-tag>
                          <span v-else>{{ formatTime(record.expired_at) }}</span>
                        </template>

                        <template #actions="{ record }">
                          <div v-if="canManageMembers" class="actions-cell">
                            <a-space :size="4">
                              <a-button
                                v-if="canToggleNsAdmin(record)"
                                type="text"
                                size="small"
                                @click="toggleNsAdmin(record)"
                              >
                                {{ memberHasRole(record, 'ns_admin') ? '取消管理员' : '设为管理员' }}
                              </a-button>
                              <a-button type="text" size="small" @click="openEditModal(record)">
                                调整角色
                              </a-button>
                              <a-tooltip
                                v-if="record.user_id === detail.owner_user_id"
                                content="不能移除空间负责人，请先转让负责人"
                              >
                                <span>
                                  <a-button type="text" size="small" status="danger" disabled>
                                    移除
                                  </a-button>
                                </span>
                              </a-tooltip>
                              <a-button
                                v-else
                                type="text"
                                size="small"
                                status="danger"
                                @click="confirmRemove(record)"
                              >
                                移除
                              </a-button>
                            </a-space>
                          </div>
                          <span v-else class="is-muted">-</span>
                        </template>

                        <template #empty>
                          <a-empty description="暂无空间用户">
                            <a-button
                              v-if="canManageMembers"
                              type="primary"
                              @click="openAddModal"
                            >
                              <template #icon><icon-plus /></template>
                              添加第一个用户
                            </a-button>
                          </a-empty>
                        </template>
                      </a-table>
                    </div>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="credentials" title="项目凭证">
                <div class="detail-tab-panel members-panel">
                  <DetailTabOverviewShell
                    title="项目凭证"
                    subtitle="身份（Service Account / API Key）与数据密钥同页管理：Key 调开放 API；交付/运维密钥按域注入流水线或部署配置。库内 Key 仅存哈希，Secret 加密存储。"
                  >
                    <template #actions>
                      <PermAction code="mcenter.service_account:manage">
                        <template #default="{ disabled }">
                          <a-button
                            type="primary"
                            :disabled="disabled"
                            @click="goCreateSA"
                          >
                            <template #icon><icon-plus /></template>
                            新建服务账号
                          </a-button>
                        </template>
                      </PermAction>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="服务账号"
                        :value="serviceAccounts.length"
                        highlight
                      />
                      <DetailTabMetricChip label="已启用" :value="enabledSaCount" />
                      <DetailTabMetricChip label="已停用" :value="disabledSaCount" />
                      <DetailTabMetricChip
                        label="管理权限"
                        :value="canManageSA ? '有' : '无'"
                      />
                    </template>
                  </DetailTabOverviewShell>

                  <a-alert type="info" show-icon class="cred-alert" style="margin-bottom: 12px">
                    <div class="ns-mle-row">
                      <div>
                        <strong>空间级强制密封（可选）</strong>
                        <p class="cred-section-lead" style="margin: 4px 0 0">
                          开启后，本空间 API Key 调用
                          <code>POST /secret/{'{id}'}/resolve</code>
                          必须带 <code>Accept-Sealed: jwe</code>（默认关闭，避免打断存量 CI）。
                        </p>
                      </div>
                      <a-tooltip
                        :content="nsForceSealBlockReason"
                        :disabled="!nsForceSealBlockReason"
                      >
                        <span>
                          <a-switch
                            :model-value="nsForceSealed"
                            :disabled="!!nsForceSealBlockReason"
                            :loading="nsForceSealSaving"
                            @change="onNsForceSealChange"
                          />
                        </span>
                      </a-tooltip>
                    </div>
                  </a-alert>

                  <section class="cred-section">
                    <div class="cred-section-head">
                      <h3 class="detail-block-title">身份凭证</h3>
                      <p class="cred-section-lead">
                        服务账号 + API Key（scopes ⊆ 角色能力）。点名称进入 Key 列表；可同步为交付/运维密钥后注入。
                      </p>
                    </div>
                    <a-spin :loading="saLoading" class="table-spin">
                      <div class="list-table-wrap">
                        <a-table
                          :columns="saColumns"
                          :data="serviceAccounts"
                          :pagination="false"
                          :table-layout-fixed="true"
                          row-key="id"
                        >
                          <template #name="{ record }">
                            <div class="member-user-cell">
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="goAPIKeys(record)"
                              >
                                {{ record.display_name || record.user_name }}
                              </a>
                              <span class="muted-text">{{ record.user_name }}</span>
                            </div>
                          </template>
                          <template #enabled="{ record }">
                            <a-badge
                              :status="record.enabled ? 'success' : 'default'"
                              :text="record.enabled ? '启用' : '禁用'"
                            />
                          </template>
                          <template #actions="{ record }">
                            <div v-if="canManageSA" class="actions-cell">
                              <a-button type="text" size="small" @click="goAPIKeys(record)">
                                <template #icon><icon-safe /></template>
                                API Key
                              </a-button>
                              <a-dropdown trigger="click" position="br">
                                <a-button
                                  type="text"
                                  size="small"
                                  class="actions-more-trigger"
                                  title="更多"
                                >
                                  <template #icon><icon-more-vertical /></template>
                                </a-button>
                                <template #content>
                                  <a-doption
                                    class="actions-more-item"
                                    @click="toggleSA(record)"
                                  >
                                    <icon-poweroff />
                                    {{ record.enabled ? '禁用' : '启用' }}
                                  </a-doption>
                                  <a-doption
                                    class="actions-more-item actions-more-danger"
                                    @click="confirmDeleteSA(record)"
                                  >
                                    <icon-delete />
                                    删除
                                  </a-doption>
                                </template>
                              </a-dropdown>
                            </div>
                            <span v-else class="is-muted">-</span>
                          </template>
                          <template #empty>
                            <a-empty description="暂无服务账号">
                              <PermAction code="mcenter.service_account:manage">
                                <template #default="{ disabled }">
                                  <a-button
                                    type="primary"
                                    :disabled="disabled"
                                    @click="goCreateSA"
                                  >
                                    <template #icon><icon-plus /></template>
                                    创建第一个服务账号
                                  </a-button>
                                </template>
                              </PermAction>
                            </a-empty>
                          </template>
                        </a-table>
                      </div>
                    </a-spin>
                  </section>

                  <section class="cred-section">
                    <div class="cred-section-head">
                      <h3 class="detail-block-title">数据密钥</h3>
                      <p class="cred-section-lead">
                        与身份分库分域：Job 用交付密钥，部署配置 / 设施用运维密钥；统一
                        <code>${secret:name}</code>。
                      </p>
                    </div>
                    <div class="cred-hub-grid">
                      <div class="cred-hub-card">
                        <div class="cred-hub-card-title">交付密钥</div>
                        <p class="cred-hub-card-desc">
                          domain=delivery，供 Job / 流水线参数引用。
                        </p>
                        <a-button type="outline" @click="goProjectSecrets('delivery')">
                          打开交付密钥
                        </a-button>
                      </div>
                      <div class="cred-hub-card">
                        <div class="cred-hub-card-title">运维密钥</div>
                        <p class="cred-hub-card-desc">
                          domain=ops，供应用配置、公共设施、部署模板槽位引用。
                        </p>
                        <a-button type="outline" @click="goProjectSecrets('ops')">
                          打开运维密钥
                        </a-button>
                      </div>
                    </div>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="delivery" title="交付配置">
                <div class="detail-tab-panel">
                  <DetailTabOverviewShell
                    title="交付配置"
                    subtitle="空间级 CI / CD / 质量策略入口。构建管流水线默认；发版管路径与审批；质量默认沿用系统，可空间加严。服务 language、Dockerfile 仍在应用服务页。"
                  >
                    <template #actions>
                      <a-space wrap>
                        <a-button :loading="deliveryLoading" @click="loadDeliveryPolicies">
                          <template #icon><icon-refresh /></template>
                          刷新
                        </a-button>
                        <a-button aria-label="查看本空间近 7 天部署统计" @click="goSpaceDeployStats">
                          {{ statsChipLabel }}
                        </a-button>
                        <PermAction code="mcenter.namespace:manage">
                          <template #default="{ disabled, reason }">
                            <a-tooltip
                              v-if="disabled"
                              :content="reason || '无权限配置'"
                            >
                              <span class="disabled-btn-wrap">
                                <a-button type="primary" :disabled="true">
                                  {{ deliveryPrimaryCta.label }}
                                </a-button>
                              </span>
                            </a-tooltip>
                            <a-button
                              v-else
                              type="primary"
                              @click="deliveryPrimaryCta.run"
                            >
                              {{ deliveryPrimaryCta.label }}
                            </a-button>
                          </template>
                        </PermAction>
                      </a-space>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip label="构建策略" :value="buildPolicySummary" highlight>
                        <template #icon><icon-code /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="发版策略" :value="releasePolicySummary">
                        <template #icon><icon-apps /></template>
                      </DetailTabMetricChip>
                      <DetailTabMetricChip label="质量门禁" :value="qualityPolicySummary">
                        <template #icon><icon-safe /></template>
                      </DetailTabMetricChip>
                      <DetailTabStatusPanel label="完整度">
                        <a-tag :color="deliveryCompleteness.color" size="small">
                          {{ deliveryCompleteness.label }}
                        </a-tag>
                        <span v-if="deliveryCompleteness.hint" class="delivery-status-hint">
                          {{ deliveryCompleteness.hint }}
                        </span>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <a-alert
                    v-if="deliveryLoadWarning"
                    type="warning"
                    show-icon
                    closable
                    class="delivery-load-warn"
                  >
                    {{ deliveryLoadWarning }}
                  </a-alert>

                  <a-spin :loading="deliveryLoading && !deliveryLoaded" class="delivery-spin">
                    <section class="cred-section">
                      <div class="cred-section-head">
                        <h3 class="detail-block-title">策略入口</h3>
                        <p class="cred-section-lead">
                          与基础信息分离维护。未配置时发版仍可用内置默认；配置后新建发版与「套用建议路径」优先回落此处。
                        </p>
                      </div>

                      <div class="delivery-hub-grid">
                        <article class="delivery-hub-card">
                          <div class="delivery-hub-card-top">
                            <div class="delivery-hub-icon" aria-hidden="true">
                              <icon-code />
                            </div>
                            <a-tag
                              size="small"
                              :color="buildPolicyConfigured ? 'green' : 'orangered'"
                            >
                              {{ buildPolicyConfigured ? '已配置' : '待配置' }}
                            </a-tag>
                          </div>
                          <h3 class="delivery-hub-title">构建策略</h3>
                          <p class="delivery-hub-desc">
                            默认构建模板、Agent 标签与制品约定；流水线可参考，不覆盖服务字段。
                          </p>
                          <dl class="delivery-hub-facts">
                            <div class="delivery-hub-fact">
                              <dt>默认模板</dt>
                              <dd :class="{ 'is-muted': !buildPolicy?.default_build_template_id }">
                                {{ buildTemplateLabel }}
                              </dd>
                            </div>
                            <div class="delivery-hub-fact">
                              <dt>制品约定</dt>
                              <dd
                                :class="{
                                  'is-muted': !buildPolicy?.default_artifact_registry_hint,
                                }"
                              >
                                {{ buildPolicy?.default_artifact_registry_hint || '未配置' }}
                              </dd>
                            </div>
                          </dl>
                          <div v-if="buildAgentChips.length" class="delivery-chip-row">
                            <span
                              v-for="chip in buildAgentChips"
                              :key="chip"
                              class="delivery-chip"
                            >
                              {{ chip }}
                            </span>
                          </div>
                          <div v-else class="delivery-chip-row is-empty">
                            <span class="is-muted">尚未设置 Agent 标签</span>
                          </div>
                          <div class="delivery-hub-actions">
                            <PermAction code="mcenter.namespace:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限编辑'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="outline" :disabled="true">编辑</a-button>
                                  </span>
                                </a-tooltip>
                                <a-button
                                  v-else
                                  :type="buildPolicyConfigured ? 'outline' : 'primary'"
                                  @click="goBuildPolicyEdit"
                                >
                                  {{ buildPolicyConfigured ? '编辑构建策略' : '去配置构建策略' }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </article>

                        <article class="delivery-hub-card is-release">
                          <div class="delivery-hub-card-top">
                            <div class="delivery-hub-icon is-release" aria-hidden="true">
                              <icon-apps />
                            </div>
                            <a-tag
                              size="small"
                              :color="releasePolicyConfigured ? 'green' : 'orangered'"
                            >
                              {{ releasePolicyConfigured ? '已配置' : '待配置' }}
                            </a-tag>
                          </div>
                          <h3 class="delivery-hub-title">发版策略</h3>
                          <p class="delivery-hub-desc">
                            路径建议、晋升模板、变更约束、SoD、准入 Provider 与出站通知。
                          </p>
                          <div class="delivery-path-preview">
                            <div class="delivery-path-preview-label">
                              建议路径 · {{ releasePathProfileLabel }}
                            </div>
                            <div class="delivery-path-preview-flow">
                              <template
                                v-for="(station, idx) in releasePathStations"
                                :key="`${station}-${idx}`"
                              >
                                <span class="delivery-path-node">{{ station }}</span>
                                <span
                                  v-if="idx < releasePathStations.length - 1"
                                  class="delivery-path-arrow"
                                >→</span>
                              </template>
                            </div>
                          </div>
                          <dl class="delivery-hub-facts">
                            <div class="delivery-hub-fact">
                              <dt>晋升模板</dt>
                              <dd
                                :class="{
                                  'is-muted': !releasePolicy?.default_promote_template_id,
                                }"
                              >
                                {{ releasePromoteTemplateLabel }}
                              </dd>
                            </div>
                            <div class="delivery-hub-fact">
                              <dt>准入</dt>
                              <dd>{{ releaseProviderLabel }}</dd>
                            </div>
                            <div class="delivery-hub-fact">
                              <dt>发布阶段</dt>
                              <dd>{{ releasePhaseSummary }}</dd>
                            </div>
                            <div class="delivery-hub-fact">
                              <dt>回归账号</dt>
                              <dd :class="{ 'is-muted': !verifyAccountNames }">
                                {{ verifyAccountNames || '未绑定' }}
                              </dd>
                            </div>
                          </dl>
                          <div class="delivery-chip-row">
                            <span
                              v-for="tag in releaseFeatureChips"
                              :key="tag.key"
                              class="delivery-chip"
                              :class="{ 'is-on': tag.on }"
                            >
                              {{ tag.label }}
                            </span>
                          </div>
                          <div class="delivery-hub-actions">
                            <PermAction code="mcenter.namespace:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限编辑'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="outline" :disabled="true">编辑</a-button>
                                  </span>
                                </a-tooltip>
                                <a-button
                                  v-else
                                  :type="releasePolicyConfigured ? 'outline' : 'primary'"
                                  @click="goReleasePolicyEdit"
                                >
                                  {{ releasePolicyConfigured ? '编辑发版策略' : '去配置发版策略' }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </article>

                        <article class="delivery-hub-card is-quality">
                          <div class="delivery-hub-card-top">
                            <div class="delivery-hub-icon is-quality" aria-hidden="true">
                              <icon-safe />
                            </div>
                            <a-tag
                              size="small"
                              :color="qualityPolicyCustom ? 'orangered' : 'green'"
                            >
                              {{ qualityPolicyCustom ? '空间加严' : '沿用系统' }}
                            </a-tag>
                          </div>
                          <h3 class="delivery-hub-title">质量门禁</h3>
                          <p class="delivery-hub-desc">
                            证据阈值默认跟系统四档。空间可 clone 后仅加严。观测走应用制品 · 质量分析，本卡不画图。
                          </p>
                          <dl class="delivery-hub-facts">
                            <div class="delivery-hub-fact">
                              <dt>模式</dt>
                              <dd>{{ qualityPolicySummary }}</dd>
                            </div>
                            <div class="delivery-hub-fact">
                              <dt>覆盖档位</dt>
                              <dd :class="{ 'is-muted': !qualityOverrideCount }">
                                {{
                                  qualityPolicyCustom
                                    ? `${qualityOverrideCount} 档`
                                    : '无（沿用系统）'
                                }}
                              </dd>
                            </div>
                          </dl>
                          <div class="delivery-chip-row">
                            <span
                              class="delivery-chip"
                              :class="{ 'is-on': !qualityPolicyCustom }"
                            >
                              系统基线
                            </span>
                            <span
                              class="delivery-chip"
                              :class="{ 'is-on': qualityPolicyCustom }"
                            >
                              空间加严
                            </span>
                          </div>
                          <div class="delivery-hub-actions">
                            <a-space :size="8">
                              <a-button @click="goQualityAnalytics">质量分析</a-button>
                              <PermAction code="mcenter.namespace:manage">
                                <template #default="{ disabled, reason }">
                                  <a-tooltip v-if="disabled" :content="reason || '无权限编辑'">
                                    <span class="disabled-btn-wrap">
                                      <a-button type="outline" :disabled="true">编辑</a-button>
                                    </span>
                                  </a-tooltip>
                                  <a-button
                                    v-else
                                    :type="qualityPolicyCustom ? 'outline' : 'primary'"
                                    @click="goQualityPolicyEdit"
                                  >
                                    {{ qualityPolicyCustom ? '编辑质量门禁' : '配置质量门禁' }}
                                  </a-button>
                                </template>
                              </PermAction>
                            </a-space>
                          </div>
                        </article>
                      </div>
                    </section>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="deploy-stats" title="部署统计">
                <div class="detail-tab-panel">
                  <DeployStatsPanel
                    v-if="activeTab === 'deploy-stats'"
                    mode="space"
                    v-model:environment-id="statsEnvId"
                  />
                </div>
              </a-tab-pane>

              <a-tab-pane key="ai" title="AI / 助手">
                <div class="detail-tab-panel ai-tab">
                  <DetailTabOverviewShell
                    title="AI / 助手"
                    subtitle="两条互不抢额度的路径：页内助手用你的登录身份与平台模型；项目智能体用空间 Key + 本机 Agent（Cursor / Copilot / Codex 等）。运维知识两边共用。"
                  >
                    <template #actions>
                      <a-button :loading="aiLoading" @click="loadAiSettings">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </template>
                    <template #metrics>
                      <DetailTabMetricChip
                        label="页内大模型"
                        :value="aiLlmEnabledLabel"
                        highlight
                        clickable
                        aria-label="查看页内助手配置"
                        @click="scrollToAiSection('ai-web')"
                      />
                      <DetailTabMetricChip
                        label="项目智能体"
                        :value="aiIdeMetricLabel"
                        clickable
                        aria-label="查看项目智能体"
                        @click="scrollToAiSection('ai-ide')"
                      />
                      <DetailTabMetricChip
                        label="运维知识"
                        :value="aiKnowledgeCount"
                        clickable
                        aria-label="查看运维知识"
                        @click="scrollToAiSection('ai-knowledge')"
                      />
                      <DetailTabMetricChip
                        label="AI 规范"
                        :value="aiResourceOverlayCount"
                        clickable
                        aria-label="查看空间 AI 资源"
                        @click="scrollToAiSection('ai-resources')"
                      />
                      <DetailTabStatusPanel
                        label="建议下一步"
                        clickable
                        :aria-label="
                          canReviewExecution && pendingExecutionCount > 0
                            ? '去处理执行审批'
                            : '查看先选场景'
                        "
                        @click="onAiNextClick"
                      >
                        <a-tag
                          v-if="canReviewExecution && pendingExecutionCount > 0"
                          size="small"
                          color="orangered"
                        >
                          {{ pendingExecutionCount }} 笔执行待批
                        </a-tag>
                        <a-tag v-else size="small" color="arcoblue">
                          {{ aiTabNextLabel }}
                        </a-tag>
                      </DetailTabStatusPanel>
                    </template>
                  </DetailTabOverviewShell>

                  <a-alert
                    v-if="aiLoadWarning"
                    type="warning"
                    show-icon
                    class="delivery-load-warn"
                  >
                    {{ aiLoadWarning }}
                  </a-alert>

                  <a-alert
                    v-else-if="canReviewExecution && pendingExecutionCount > 0"
                    type="warning"
                    show-icon
                    class="delivery-load-warn ai-onboarding-alert"
                  >
                    <div class="ai-onboarding-body">
                      <div class="ai-onboarding-text">
                        <strong>有 {{ pendingExecutionCount }} 笔高危 API 执行待审批</strong>
                        <span>与是否 AI 无关；批准后调用方须带 ticket 重放。</span>
                      </div>
                      <a-button size="small" type="primary" @click="goExecutionApprovals">
                        去处理
                      </a-button>
                    </div>
                  </a-alert>

                  <a-alert
                    v-else-if="aiOnboarding"
                    :type="aiOnboarding.type"
                    show-icon
                    class="delivery-load-warn ai-onboarding-alert"
                  >
                    <div class="ai-onboarding-body">
                      <div class="ai-onboarding-text">
                        <strong>{{ aiOnboarding.title }}</strong>
                        <span>{{ aiOnboarding.desc }}</span>
                      </div>
                      <a-space v-if="aiOnboarding.actions?.length" wrap>
                        <a-button
                          v-for="(act, idx) in aiOnboarding.actions"
                          :key="act.label"
                          size="small"
                          :type="idx === 0 ? 'primary' : 'outline'"
                          @click="act.run"
                        >
                          {{ act.label }}
                        </a-button>
                      </a-space>
                    </div>
                  </a-alert>

                  <a-spin :loading="aiLoading && !aiLoaded" class="delivery-spin">
                    <section id="ai-path" class="detail-block ai-path-section">
                      <h3 class="detail-block-title">先选场景</h3>
                      <p class="ai-section-lead">
                        人在 Web 看失败页 / 发布页 → 走<strong>页内助手</strong>。人已在 Cursor / Copilot / Codex 等 Agent 里干活 → 走<strong>项目智能体</strong>。可两条都开，配置互不影响。
                      </p>
                      <div class="ai-path-grid">
                        <article class="ai-path-card">
                          <div class="ai-path-card-head">
                            <span class="ai-path-index">1</span>
                            <div>
                              <div class="ai-path-card-title">页内助手</div>
                              <a-tag size="small" :color="aiLlmEnabled ? 'green' : 'orangered'">
                                {{ aiLlmEnabled ? '大模型已启用' : '待启用大模型' }}
                              </a-tag>
                            </div>
                          </div>
                          <p class="ai-path-card-desc">
                            右上角「助手」、流水线失败页等。身份 = 当前登录用户；模型费走平台配额。
                          </p>
                          <ol class="ai-path-steps">
                            <li>配置本空间大模型（或确认平台默认已开）</li>
                            <li>可选：收紧助手用量</li>
                            <li>可选：补运维知识，回答更贴团队</li>
                          </ol>
                          <div class="ai-path-card-actions">
                            <a-button type="outline" @click="scrollToAiSection('ai-web')">
                              查看配置
                            </a-button>
                            <PermAction code="ai.quota:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="primary" :disabled="true">
                                      {{ aiLlmEnabled ? '编辑大模型' : '配置大模型' }}
                                    </a-button>
                                  </span>
                                </a-tooltip>
                                <a-button v-else type="primary" @click="goAiLlmEdit">
                                  {{ aiLlmEnabled ? '编辑大模型' : '配置大模型' }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </article>

                        <article class="ai-path-card is-ide">
                          <div class="ai-path-card-head">
                            <span class="ai-path-index">2</span>
                            <div>
                              <div class="ai-path-card-title">项目智能体</div>
                              <a-tag size="small" :color="aiIdeReady ? 'green' : 'orangered'">
                                {{ aiIdeStatusLabel }}
                              </a-tag>
                            </div>
                          </div>
                          <p class="ai-path-card-desc">
                            模型在 Cursor / Copilot / Codex 等本机客户端；平台只提供机器身份与工具面。Key 放本机，不占页内额度。
                          </p>
                          <ol class="ai-path-steps">
                            <li>开通只读智能体</li>
                            <li>进入智能体签发 Key</li>
                            <li>按工作台里的客户端引导接入</li>
                          </ol>
                          <div class="ai-path-card-actions">
                            <a-button type="outline" @click="scrollToAiSection('ai-ide')">
                              查看智能体
                            </a-button>
                            <PermAction code="mcenter.service_account:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="primary" :disabled="true">
                                      {{ aiIdePrimaryLabel }}
                                    </a-button>
                                  </span>
                                </a-tooltip>
                                <a-button v-else type="primary" @click="goAiIdePrimary">
                                  {{ aiIdePrimaryLabel }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </article>
                      </div>
                    </section>

                    <section id="ai-web" class="detail-block ai-config-section">
                      <div class="ai-section-head">
                        <div>
                          <h3 class="detail-block-title">页内助手</h3>
                          <p class="ai-section-lead">
                            只服务 Web 里的「助手」对话。改这里<strong>不影响</strong>项目智能体（Cursor / Copilot / Codex 等）。
                          </p>
                        </div>
                      </div>
                      <div class="ai-config-grid">
                        <div class="ai-config-row">
                          <div class="ai-config-main">
                            <div class="ai-config-title-row">
                              <span class="ai-config-title">大模型</span>
                              <a-tag size="small" :color="aiLlmOverride ? 'green' : 'gray'">
                                {{ aiLlmSourceLabel }}
                              </a-tag>
                            </div>
                            <dl class="ai-config-facts">
                              <div>
                                <dt>启用</dt>
                                <dd>{{ aiLlmEnabledLabel }}</dd>
                              </div>
                              <div>
                                <dt>模型</dt>
                                <dd :class="{ 'is-muted': !aiLlmView?.effective?.model }">
                                  {{ aiLlmView?.effective?.model || '—' }}
                                </dd>
                              </div>
                              <div class="ai-config-fact-wide">
                                <dt>服务地址</dt>
                                <dd
                                  class="ai-url-dd"
                                  :class="{ 'is-muted': !aiLlmView?.effective?.base_url }"
                                >
                                  {{ aiLlmView?.effective?.base_url || '—' }}
                                </dd>
                              </div>
                            </dl>
                          </div>
                          <div class="ai-config-actions">
                            <PermAction code="ai.quota:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限编辑'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="outline" :disabled="true">编辑</a-button>
                                  </span>
                                </a-tooltip>
                                <a-button
                                  v-else
                                  :type="aiLlmEnabled ? 'outline' : 'primary'"
                                  @click="goAiLlmEdit"
                                >
                                  {{ aiLlmEnabled ? '编辑' : '配置大模型' }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </div>

                        <div class="ai-config-row">
                          <div class="ai-config-main">
                            <div class="ai-config-title-row">
                              <span class="ai-config-title">助手用量</span>
                              <a-tag size="small" :color="aiQuotaOverride ? 'green' : 'gray'">
                                {{ aiQuotaOverride ? '已覆盖' : '平台默认' }}
                              </a-tag>
                            </div>
                            <p class="ai-config-hint">
                              限制页内助手频率与并发；超限退回规则回答。与项目智能体无关。
                            </p>
                            <dl class="ai-config-facts">
                              <div>
                                <dt>每分钟</dt>
                                <dd>{{ aiQuotaFact('space_rpm') }}</dd>
                              </div>
                              <div>
                                <dt>每日用量</dt>
                                <dd>{{ aiQuotaFact('space_daily_tokens') }}</dd>
                              </div>
                              <div>
                                <dt>并发</dt>
                                <dd>
                                  空间 {{ aiQuotaFact('max_inflight_per_space') }} /
                                  用户 {{ aiQuotaFact('max_inflight_per_user') }}
                                </dd>
                              </div>
                            </dl>
                          </div>
                          <div class="ai-config-actions">
                            <PermAction code="ai.quota:manage">
                              <template #default="{ disabled, reason }">
                                <a-tooltip v-if="disabled" :content="reason || '无权限编辑'">
                                  <span class="disabled-btn-wrap">
                                    <a-button type="outline" :disabled="true">编辑</a-button>
                                  </span>
                                </a-tooltip>
                                <a-button v-else type="outline" @click="goAiQuotaEdit">
                                  {{ aiQuotaOverride ? '编辑配额' : '配置配额' }}
                                </a-button>
                              </template>
                            </PermAction>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section id="ai-ide" class="detail-block ai-config-section">
                      <div class="ai-section-head">
                        <div>
                          <h3 class="detail-block-title">项目智能体</h3>
                          <p class="ai-section-lead">
                            给 Cursor / Copilot / Codex 等本机客户端用的机器身份。先开只读，需要时再升档；点进智能体后签发 Key 并看接入引导。
                          </p>
                        </div>
                        <a-space wrap>
                          <a-button
                            v-if="aiIdeReady || (canReviewExecution && pendingExecutionCount > 0)"
                            type="outline"
                            @click="goExecutionApprovals"
                          >
                            执行审批<span v-if="canReviewExecution && pendingExecutionCount > 0">
                              ({{ pendingExecutionCount }})</span>
                          </a-button>
                          <template v-if="aiIdeReady">
                            <a-button type="outline" @click="goAiAgentOpsLog">操作记录</a-button>
                            <a-button
                              type="outline"
                              :loading="saLoading || aiAgentOpsLoading"
                              @click="refreshAiIdeSection"
                            >
                              <template #icon><icon-refresh /></template>
                              刷新
                            </a-button>
                          </template>
                          <PermAction code="mcenter.service_account:manage">
                            <template #default="{ disabled, reason }">
                              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                <span class="disabled-btn-wrap">
                                  <a-button type="primary" :disabled="true">
                                    {{ aiBotCreateLabel }}
                                  </a-button>
                                </span>
                              </a-tooltip>
                              <a-button v-else type="primary" @click="goCreateAiBot">
                                <template #icon><icon-plus /></template>
                                {{ aiBotCreateLabel }}
                              </a-button>
                            </template>
                          </PermAction>
                        </a-space>
                      </div>

                      <div v-if="!aiIdeReady" class="ai-ide-empty-hint">
                        <strong>还没有智能体。</strong>
                        <span>开通后进入该智能体：签发 Key → 按客户端引导接到本机。</span>
                      </div>
                      <div v-else class="ai-ide-summary">
                        <span>{{ aiAgentAccounts.length }} 个智能体</span>
                        <span class="ai-ide-sep">·</span>
                        <span>档位 {{ aiIdeTierSummary }}</span>
                        <span class="ai-ide-sep">·</span>
                        <span>Key {{ aiReaderKeyCount }}</span>
                        <span class="ai-ide-sep">·</span>
                        <span>{{ aiIdeNextStep }}</span>
                      </div>

                      <div class="ai-config-row ai-ide-policy-row">
                        <div class="ai-config-main">
                          <div class="ai-config-title-row">
                            <span class="ai-config-title">允许的智能体档位</span>
                            <a-tag size="small" :color="aiAgentPolicy?.unrestricted ? 'gray' : 'green'">
                              {{ aiAgentPolicy?.unrestricted ? '不限制' : '已限制' }}
                            </a-tag>
                          </div>
                          <p class="ai-config-hint">{{ aiAgentPolicyLabel }}</p>
                        </div>
                        <div class="ai-config-actions">
                          <PermAction code="mcenter.service_account:manage">
                            <template #default="{ disabled, reason }">
                              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                <span class="disabled-btn-wrap">
                                  <a-button type="outline" :disabled="true">编辑策略</a-button>
                                </span>
                              </a-tooltip>
                              <a-button v-else type="outline" @click="goAiAgentPolicyEdit">
                                编辑策略
                              </a-button>
                            </template>
                          </PermAction>
                        </div>
                      </div>

                      <a-spin :loading="saLoading" class="table-spin">
                        <div class="list-table-wrap">
                          <a-table
                            :columns="aiBotColumns"
                            :data="aiAgentAccounts"
                            :pagination="false"
                            :table-layout-fixed="true"
                            row-key="id"
                            size="small"
                          >
                            <template #name="{ record }">
                              <div class="member-user-cell">
                                <a
                                  class="primary-link"
                                  href="javascript:;"
                                  @click.prevent="goAPIKeys(record)"
                                >
                                  {{ record.display_name || record.user_name }}
                                </a>
                                <div class="ai-bot-meta">
                                  <a-tag
                                    v-if="record.agent_client"
                                    size="small"
                                    color="purple"
                                  >
                                    {{ agentClientLabel(record.agent_client) }}
                                  </a-tag>
                                  <span class="muted-text">{{ record.user_name }}</span>
                                </div>
                              </div>
                            </template>
                            <template #purpose="{ record }">
                              <a-space size="mini">
                                <a-tag size="small" color="arcoblue">
                                  {{ aiBotPurpose(record).tier }}
                                </a-tag>
                                <span>{{ aiBotPurpose(record).label }}</span>
                              </a-space>
                            </template>
                            <template #keys="{ record }">
                              <span class="tabular-nums">{{ Number(record.api_key_count) || 0 }}</span>
                            </template>
                            <template #enabled="{ record }">
                              <a-badge
                                :status="record.enabled !== false ? 'success' : 'default'"
                                :text="record.enabled !== false ? '启用' : '禁用'"
                              />
                            </template>
                            <template #actions="{ record }">
                              <div class="actions-cell">
                                <a-button type="text" size="small" @click="goAPIKeys(record)">
                                  <template #icon><icon-safe /></template>
                                  进入
                                </a-button>
                                <a-button
                                  v-if="canManageSA"
                                  type="text"
                                  size="small"
                                  @click="goEditAiBot(record)"
                                >
                                  <template #icon><icon-edit /></template>
                                  调整能力
                                </a-button>
                                <a-dropdown
                                  v-if="canManageSA"
                                  trigger="click"
                                  position="br"
                                >
                                  <a-button
                                    type="text"
                                    size="small"
                                    class="actions-more-trigger"
                                    title="更多"
                                  >
                                    <template #icon><icon-more-vertical /></template>
                                  </a-button>
                                  <template #content>
                                    <a-doption
                                      class="actions-more-item"
                                      @click="toggleSA(record)"
                                    >
                                      <icon-poweroff />
                                      {{ record.enabled !== false ? '禁用' : '启用' }}
                                    </a-doption>
                                    <a-doption
                                      class="actions-more-item actions-more-danger"
                                      @click="confirmDeleteSA(record)"
                                    >
                                      <icon-delete />
                                      删除
                                    </a-doption>
                                  </template>
                                </a-dropdown>
                              </div>
                            </template>
                            <template #empty>
                              <a-empty description="还没有项目智能体">
                                <PermAction code="mcenter.service_account:manage">
                                  <template #default="{ disabled, reason }">
                                    <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                      <span class="disabled-btn-wrap">
                                        <a-button type="primary" :disabled="true">
                                          创建第一个只读智能体
                                        </a-button>
                                      </span>
                                    </a-tooltip>
                                    <a-button v-else type="primary" @click="goCreateAiBot">
                                      <template #icon><icon-plus /></template>
                                      创建第一个只读智能体
                                    </a-button>
                                  </template>
                                </PermAction>
                              </a-empty>
                            </template>
                          </a-table>
                        </div>
                      </a-spin>

                      <div v-if="aiIdeReady" class="ai-agent-recent">
                        <div class="ai-agent-recent-head">
                          <span class="ai-agent-recent-title">最近服务账号操作</span>
                          <a-button type="text" size="mini" @click="goAiAgentOpsLog">
                            查看全部
                          </a-button>
                        </div>
                        <a-spin :loading="aiAgentOpsLoading">
                          <ul v-if="aiAgentRecentOps.length" class="ai-agent-recent-list">
                            <li v-for="ev in aiAgentRecentOps" :key="ev.id || ev.time">
                              <a
                                v-if="canOpenAiAgentEvent(ev)"
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="openAiAgentEvent(ev)"
                              >
                                {{ formatAiAgentEventLine(ev) }}
                              </a>
                              <span v-else>{{ formatAiAgentEventLine(ev) }}</span>
                            </li>
                          </ul>
                          <p v-else class="ai-agent-recent-empty">
                            暂无记录。智能体签发 Key、MCP 写操作等会出现在这里。
                          </p>
                        </a-spin>
                      </div>
                    </section>

                    <section id="ai-resources" class="detail-block ai-config-section">
                      <div class="ai-section-head">
                        <div>
                          <h3 class="detail-block-title">空间共享资源</h3>
                          <p class="ai-section-lead">
                            角色基线默认继承；本项目按作业角色写覆盖。接上 MCP 后可说「我是研发，安装研发套装」。
                          </p>
                        </div>
                        <a-space wrap>
                          <a-button type="outline" @click="planExportRef?.openPlan()">
                            预览安装计划
                          </a-button>
                          <a-button type="outline" @click="planExportRef?.openExport()">
                            导出片段
                          </a-button>
                          <a-button type="outline" @click="goAiResourceList">管理</a-button>
                          <PermAction code="ai.resource:manage">
                            <template #default="{ disabled, reason }">
                              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                <span class="disabled-btn-wrap">
                                  <a-button type="primary" :disabled="true">覆盖</a-button>
                                </span>
                              </a-tooltip>
                              <a-button v-else type="primary" @click="goAiResourceCreate">
                                覆盖
                              </a-button>
                            </template>
                          </PermAction>
                        </a-space>
                      </div>
                      <div class="ai-knowledge-strip">
                        <div class="ai-knowledge-stats">
                          <div class="ai-knowledge-stat">
                            <span class="ai-knowledge-num">{{ aiResourceBaselineCount }}</span>
                            <span class="ai-knowledge-label">继承</span>
                          </div>
                          <div class="ai-knowledge-stat">
                            <span class="ai-knowledge-num">{{ aiResourceOverlayCount }}</span>
                            <span class="ai-knowledge-label">本项目</span>
                          </div>
                        </div>
                        <div class="ai-knowledge-body">
                          <p class="ai-knowledge-tip">
                            {{
                              aiResourceOverlayCount > 0
                                ? '已有项目覆盖，检索时同名条目以本空间为准。'
                                : '尚未覆盖：空空间也会搜到研发/测试/运维角色基线。'
                            }}
                          </p>
                          <div v-if="aiSpaceUsagePrompts.length" class="ai-nl-phrases">
                            <span class="ai-nl-phrases-label">接上 MCP 后可说</span>
                            <a-button
                              v-for="p in aiSpaceUsagePrompts"
                              :key="p"
                              size="small"
                              type="outline"
                              @click="copyAiSpacePhrase(p)"
                            >
                              {{ p }}
                            </a-button>
                          </div>
                          <ul v-if="aiResourcePreview.length" class="ai-knowledge-list">
                            <li
                              v-for="item in aiResourcePreview"
                              :key="item.id"
                              class="ai-knowledge-item"
                            >
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="goAiResourceOpen(item)"
                              >
                                {{ item.title }}
                              </a>
                              <a-tag v-if="item.kind === 'knowledge'" size="small">运维知识</a-tag>
                              <a-tag v-else-if="item.overridden" size="small" color="purple">覆盖</a-tag>
                              <a-tag
                                v-if="item.consume && item.consume !== 'live'"
                                size="small"
                                color="arcoblue"
                              >
                                {{ aiConsumeLabel(item.consume) }}
                              </a-tag>
                              <a-tag v-if="item.enabled === false" size="small" color="orangered">
                                已停用
                              </a-tag>
                              <a-tag v-if="item.grant_hint" size="small" color="orangered">
                                {{ aiGrantHintLabel(item.grant_hint) }}
                              </a-tag>
                              <span class="ai-knowledge-surface">{{ item.audience }}</span>
                            </li>
                          </ul>
                        </div>
                      </div>
                    </section>

                    <section id="ai-knowledge" class="detail-block ai-config-section">
                      <div class="ai-section-head">
                        <div>
                          <h3 class="detail-block-title">运维知识（共用）</h3>
                          <p class="ai-section-lead">
                            页内助手与项目智能体拉语境时都会带上。先写 1～2 条高频处置即可，不挡起步。
                          </p>
                        </div>
                        <a-space wrap>
                          <a-button type="outline" @click="goAiKnowledgeList">管理条目</a-button>
                          <PermAction code="ai.knowledge:manage">
                            <template #default="{ disabled, reason }">
                              <a-tooltip v-if="disabled" :content="reason || '无权限'">
                                <span class="disabled-btn-wrap">
                                  <a-button type="primary" :disabled="true">新建</a-button>
                                </span>
                              </a-tooltip>
                              <a-button v-else type="primary" @click="goAiKnowledgeCreate">
                                新建
                              </a-button>
                            </template>
                          </PermAction>
                        </a-space>
                      </div>
                      <div class="ai-knowledge-strip">
                        <div class="ai-knowledge-stats">
                          <div class="ai-knowledge-stat">
                            <span class="ai-knowledge-num">{{ aiKnowledgeCount }}</span>
                            <span class="ai-knowledge-label">条目</span>
                          </div>
                          <div class="ai-knowledge-stat">
                            <span class="ai-knowledge-num">{{ aiKnowledgeEnabledCount }}</span>
                            <span class="ai-knowledge-label">启用中</span>
                          </div>
                        </div>
                        <div class="ai-knowledge-body">
                          <p class="ai-knowledge-tip">
                            {{
                            aiKnowledgeCount > 0
                              ? '已有知识可被页内与项目智能体引用。'
                              : '尚无条目：可在发版 / 构建失败等高频场景各写一条。'
                            }}
                          </p>
                          <ul v-if="aiKnowledgePreview.length" class="ai-knowledge-list">
                            <li
                              v-for="item in aiKnowledgePreview"
                              :key="item.id"
                              class="ai-knowledge-item"
                            >
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="goAiKnowledgeEdit(item)"
                              >
                                {{ item.title }}
                              </a>
                              <a-tag
                                v-if="item.enabled === false"
                                size="small"
                                color="gray"
                              >
                                已停用
                              </a-tag>
                              <span
                                v-else-if="item.surfaces?.length"
                                class="ai-knowledge-surface"
                              >
                                {{ item.surfaces.slice(0, 2).join(' · ') }}
                              </span>
                            </li>
                          </ul>
                        </div>
                      </div>
                    </section>
                  </a-spin>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <OperationLogPanel
                    :namespace-id="String(detail?.id || route.params.id || '')"
                    :space-code="detail?.code || ''"
                    show-overview-header
                    kind-filterable
                    overview-title="操作记录"
                    overview-subtitle="空间治理审计：基础信息与成员、项目凭证、构建/发版/质量策略。展开行可查看配置差异。"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>

      <a-empty v-else-if="!loading" description="项目空间不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="memberModalVisible"
      :title="memberModalMode === 'edit' ? '调整角色' : '添加用户'"
      :footer="false"
      unmount-on-close
      :width="640"
      class="member-role-modal"
      @cancel="closeMemberModal"
    >
      <a-form :model="memberForm" layout="vertical" class="member-modal-form">
        <a-form-item v-if="memberModalMode === 'add'" label="用户" required>
          <a-select
            v-model="memberForm.user_id"
            placeholder="请选择用户"
            allow-search
            :loading="optionsLoading"
          >
            <a-option
              v-for="u in availableUsers"
              :key="u.id"
              :value="u.id"
              :label="u.nick_name || u.user_name"
            >
              {{ u.nick_name || u.user_name }}
              <span class="option-tag">{{ u.user_name }}</span>
            </a-option>
          </a-select>
        </a-form-item>

        <a-form-item v-else label="用户">
          <a-input :model-value="editingMemberLabel" disabled />
        </a-form-item>

        <a-form-item label="空间角色" required class="member-role-item">
          <p class="member-role-lead">
            委托治理勾选「空间管理员」；仅发布运维用「业务运维」。负责人归属不因角色绑定而改变。
          </p>
          <a-spin :loading="optionsLoading">
            <div v-if="roleOptions.length" class="member-role-grid">
              <button
                v-for="r in roleOptions"
                :key="r.id"
                type="button"
                class="member-role-card"
                :class="{ 'is-active': memberForm.role_ids.includes(r.id) }"
                @click="toggleMemberRole(r.id)"
              >
                <div class="member-role-card-head">
                  <a-checkbox
                    :model-value="memberForm.role_ids.includes(r.id)"
                    @click.stop
                    @change="() => toggleMemberRole(r.id)"
                  />
                  <span class="member-role-card-title">{{ r.display_name || r.name }}</span>
                  <a-tag v-if="r.name === 'member'" size="small" color="arcoblue">推荐起步</a-tag>
                  <a-tag v-else-if="r.name === 'ns_admin'" size="small" color="purple">治理</a-tag>
                </div>
                <code class="member-role-card-code">{{ r.name }}</code>
                <p class="member-role-card-desc">
                  {{ r.description || memberRoleFallbackDesc(r.name) }}
                </p>
              </button>
            </div>
            <a-empty v-else description="暂无可用空间角色" />
          </a-spin>
          <div class="member-role-summary">
            <span class="member-role-summary-label">已选</span>
            <template v-if="selectedMemberRoles.length">
              <a-tag
                v-for="role in selectedMemberRoles"
                :key="role.id"
                size="small"
                color="arcoblue"
                closable
                @close="toggleMemberRole(role.id)"
              >
                {{ role.display_name || role.name }}
              </a-tag>
            </template>
            <span v-else class="is-muted">尚未选择</span>
          </div>
        </a-form-item>

        <a-form-item label="启用">
          <div class="enabled-row">
            <a-tooltip
              :content="editingIsOwner ? '不能停用空间负责人的授权，请先转让负责人' : ''"
              :disabled="!editingIsOwner"
            >
              <span>
                <a-switch v-model="memberForm.enabled" :disabled="editingIsOwner" />
              </span>
            </a-tooltip>
            <span class="enabled-hint">
              {{
                editingIsOwner
                  ? '负责人授权不可停用'
                  : memberForm.enabled
                    ? '启用后立即纳入本空间鉴权'
                    : '停用后该成员授权不再生效'
              }}
            </span>
          </div>
        </a-form-item>

        <a-form-item label="有效期">
          <div class="grant-cards">
            <button
              type="button"
              class="grant-card"
              :class="{ 'is-active': !memberForm.has_expiry }"
              @click="memberForm.has_expiry = false; handleExpiryModeChange()"
            >
              <span class="grant-card-title">永久有效</span>
            </button>
            <button
              type="button"
              class="grant-card"
              :class="{ 'is-active': memberForm.has_expiry }"
              @click="memberForm.has_expiry = true"
            >
              <span class="grant-card-title">指定到期</span>
            </button>
          </div>
        </a-form-item>

        <a-form-item v-if="memberForm.has_expiry" label="到期时间" required>
          <a-date-picker
            v-model="memberForm.expired_at"
            show-time
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%"
          />
        </a-form-item>
      </a-form>
      <ModalSubmitFooter
        :ok-text="memberModalMode === 'edit' ? '保存' : '添加'"
        :loading="memberSubmitting"
        :block-reason="memberBlockReason"
        @cancel="closeMemberModal"
        @ok="handleMemberSubmitManual"
      />
    </a-modal>

    <AccessReviewModal
      v-model:visible="reviewVisible"
      :record="reviewRecord"
      :action="reviewAction"
      @done="onReviewDone"
    />

    <SpaceAiPlanExportDrawers ref="planExportRef" :namespace-code="detail?.code || ''" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconEdit, IconPlus, IconSafe, IconMoreVertical, IconDelete, IconPoweroff, IconCode, IconApps, IconRefresh, IconRobot, IconBook } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import DeployStatsPanel from '@/components/DeployStatsPanel.vue'
import PermAction from '@/components/PermAction.vue'
import AccessReviewModal from '@/components/AccessReviewModal.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import SpaceAiPlanExportDrawers from '@/components/SpaceAiPlanExportDrawers.vue'
import DetailTabOverviewShell from '@/components/shared/DetailTabOverviewShell.vue'
import DetailTabMetricChip from '@/components/shared/DetailTabMetricChip.vue'
import DetailTabStatusPanel from '@/components/shared/DetailTabStatusPanel.vue'
import token from '@/stores/token'
import app from '@/stores/app'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useTabAnchor } from '@/composables/useTabAnchor'
import { hasPerm, accessRequestRoute } from '@/utils/perm'
import { namespaceSystemTag, visibleNamespaceLabels } from '@/utils/namespace'
import { usePendingAccessRequests } from '@/composables/usePendingAccessRequests'
import { usePendingExecutionApprovals } from '@/composables/usePendingExecutionApprovals'
import { useAuthzStore } from '@/stores/authz'
import { agentHighestPurpose, agentRoleMeta, agentClientLabel, ensureAiCatalog, AI_AGENT_PURPOSE_OPTIONS, AI_SPACE_USAGE_PROMPTS, AI_CONSUME_OPTIONS, AI_GRANT_HINT_OPTIONS } from '@/utils/aiCatalog'
import { isAiAgentAccount } from '@/utils/agentClientGuides'
import {
  canOpenEventResource,
  ensureEventCatalog,
  eventOperator,
  eventResourceRoute,
  eventSummary,
  eventTypeLabel,
  formatEventTime,
  resolveEventOperatorLabels,
} from '@/utils/operationLog'

import {
  applicationReleaseApprovalProviderLabel,
  applicationReleasePathProfileLabel,
  applicationReleasePhaseLabel,
  ensureApplicationReleaseCatalog,
} from '@/utils/applicationRelease'
import { ensureDeployStatsCatalog, formatCount } from '@/utils/deployStats'

const route = useRoute()
const router = useRouter()
const { goBack } = useFootprintBack({ name: 'ProjectList' })
const loading = ref(false)
const detail = ref(null)
const planExportRef = ref(null)
const visibleLabels = computed(() => visibleNamespaceLabels(detail.value?.labels))
const { activeTab } = useTabAnchor(['basic', 'members', 'credentials', 'delivery', 'deploy-stats', 'ai', 'events'], {
  legacyTabMap: { service_accounts: 'credentials', deploy: 'delivery' },
})
const statsEnvId = ref('')

const deliveryLoading = ref(false)
const deliveryLoaded = ref(false)
const deliveryLoadWarning = ref('')
const stats7dDeploys = ref(null)
const statsChipLabel = computed(() => {
  if (stats7dDeploys.value == null) return '部署统计 · 去统计'
  return `最近 7 天部署 ${formatCount(stats7dDeploys.value)} · 去统计`
})
const releasePolicy = ref(null)
const buildPolicy = ref(null)
const qualityPolicy = ref(null)
const buildTemplateNameMap = ref(new Map())
const promoteTemplateNameMap = ref(new Map())

const aiLoading = ref(false)
const aiLoaded = ref(false)
const aiLoadWarning = ref('')
const aiQuotaView = ref(null)
const aiAgentPolicy = ref(null)
const aiLlmView = ref(null)
const aiKnowledgeItems = ref([])
const aiResourceItems = ref([])
const aiAgentRecentOps = ref([])
const aiAgentOpsLoading = ref(false)

const buildAgentChips = computed(() => {
  const labels = buildPolicy.value?.default_agent_labels
  return Array.isArray(labels) ? labels.filter(Boolean).slice(0, 8) : []
})
const buildPolicyConfigured = computed(
  () =>
    !!(
      buildPolicy.value?.default_build_template_id ||
      (buildPolicy.value?.default_agent_labels || []).length ||
      buildPolicy.value?.default_runner_hint ||
      buildPolicy.value?.default_artifact_registry_hint ||
      buildPolicy.value?.default_build_timeout_sec
    ),
)
const releasePolicyConfigured = computed(
  () =>
    !!(
      releasePolicy.value?.default_promote_template_id ||
      (releasePolicy.value?.allowed_change_ref_patterns || []).length ||
      releasePolicy.value?.require_critical_sod_disjoint ||
      releasePolicy.value?.allow_auto_batch_remediation ||
      releasePolicy.value?.approval_provider === 'webhook' ||
      releasePolicy.value?.notify_webhook_url ||
      releasePolicy.value?.default_path_profile ||
      (releasePolicy.value?.standard_path_types || []).length ||
      (releasePolicy.value?.hotfix_path_types || []).length ||
      (releasePolicy.value?.verify_accounts || []).length
    ),
)
const buildPolicySummary = computed(() => (buildPolicyConfigured.value ? '已配置' : '未配置'))
const releasePolicySummary = computed(() => (releasePolicyConfigured.value ? '已配置' : '未配置'))
const qualityPolicyCustom = computed(() => qualityPolicy.value?.mode === 'custom')
const qualityOverrideCount = computed(() => Number(qualityPolicy.value?.override_count || 0))
const qualityPolicySummary = computed(() => {
  if (qualityPolicyCustom.value) {
    const n = qualityOverrideCount.value
    return n > 0 ? `加严 ${n} 档` : '空间加严'
  }
  return '沿用系统'
})
const releasePhaseSummary = computed(() => {
  const plans = releasePolicy.value?.release_phase_plans || []
  const text = (envType, fallback) => {
    const row = plans.find((item) => item.env_type === envType)
    const phases = row?.phases?.length ? row.phases : fallback
    return phases.map((phase) => applicationReleasePhaseLabel(phase)).join(' → ')
  }
  return `生产：${text('prod', ['pre', 'gray', 'formal'])}；开发 / 测试：${text('test', ['formal'])}`
})
const verifyAccountNames = computed(() => {
  const names = (releasePolicy.value?.verify_accounts || [])
    .map((item) => String(item?.name || '').trim())
    .filter(Boolean)
  return [...new Set(names)].join('、')
})
const releaseProviderLabel = computed(() =>
  applicationReleaseApprovalProviderLabel(releasePolicy.value?.approval_provider || 'builtin'),
)
const releasePathProfileLabel = computed(() => {
  const raw = String(releasePolicy.value?.default_path_profile || '').trim()
  if (!raw) return 'standard（默认）'
  return applicationReleasePathProfileLabel(raw)
})
const releasePathStations = computed(() => {
  const profile = String(releasePolicy.value?.default_path_profile || 'standard')
    .trim()
    .toLowerCase()
  const custom =
    profile === 'hotfix'
      ? releasePolicy.value?.hotfix_path_types
      : releasePolicy.value?.standard_path_types
  if (Array.isArray(custom) && custom.length) return custom.map(String)
  if (profile === 'hotfix') return ['test', 'prod']
  return ['dev', 'test', 'staging', 'prod', 'dr']
})
const releaseFeatureChips = computed(() => {
  const p = releasePolicy.value
  const patternCount = (p?.allowed_change_ref_patterns || []).length
  return [
    { key: 'sod', label: p?.require_critical_sod_disjoint ? 'SoD 开' : 'SoD 关', on: !!p?.require_critical_sod_disjoint },
    { key: 'batch', label: p?.allow_auto_batch_remediation ? '自动合批' : '合批关', on: !!p?.allow_auto_batch_remediation },
    { key: 'ref', label: patternCount ? `变更约束 ${patternCount}` : '无变更约束', on: patternCount > 0 },
    { key: 'notify', label: p?.notify_webhook_url ? '通知开' : '通知关', on: !!p?.notify_webhook_url },
  ]
})
const buildTemplateLabel = computed(() => {
  const id = String(buildPolicy.value?.default_build_template_id || '').trim()
  if (!id) return '未配置'
  return buildTemplateNameMap.value.get(id) || id
})
const releasePromoteTemplateLabel = computed(() => {
  const id = String(releasePolicy.value?.default_promote_template_id || '').trim()
  if (!id) return '未配置'
  return promoteTemplateNameMap.value.get(id) || id
})
const deliveryCompleteness = computed(() => {
  const b = buildPolicyConfigured.value
  const r = releasePolicyConfigured.value
  const qHint = qualityPolicyCustom.value ? ' · 质量已加严' : ''
  if (b && r) return { label: '策略已配', color: 'green', hint: qHint.replace(/^ · /, '') }
  if (!b && !r) return { label: '待完善', color: 'orangered', hint: '可先配发版路径与晋升' }
  if (!b) return { label: '构建待配', color: 'orangered', hint: `发版已可用${qHint}` }
  return { label: '发版待配', color: 'orangered', hint: `构建已可用${qHint}` }
})

const loadDeliveryPolicies = async () => {
  if (!detail.value?.code) return
  deliveryLoading.value = true
  deliveryLoadWarning.value = ''
  try {
    await ensureApplicationReleaseCatalog()
    const ns = detail.value.code
    const results = await Promise.allSettled([
      API.mdeploy.SpaceReleasePolicyDescribe({ namespace: ns }),
      API.flow.SpaceBuildPolicyDescribe({ namespace: ns }),
      API.flow.SpaceQualityPolicyDescribe({ namespace: ns }),
      API.flow.PipelineTemplateList({ page_number: 1, page_size: 200 }),
      (async () => {
        await ensureDeployStatsCatalog()
        return API.mdeploy.DeployStatsSpace({ window: '7d' }, { skipErrorMessage: true })
      })(),
    ])
    const warnings = []
    if (results[0].status === 'fulfilled') {
      releasePolicy.value = results[0].value || null
    } else {
      releasePolicy.value = null
      warnings.push('发版策略加载失败')
    }
    if (results[1].status === 'fulfilled') {
      buildPolicy.value = results[1].value || null
    } else {
      buildPolicy.value = null
      warnings.push('构建策略加载失败')
    }
    if (results[2].status === 'fulfilled') {
      qualityPolicy.value = results[2].value || null
    } else {
      qualityPolicy.value = null
      warnings.push('质量门禁加载失败')
    }
    const nameMap = new Map()
    if (results[3].status === 'fulfilled') {
      for (const tpl of results[3].value?.items || []) {
        if (tpl?.id) nameMap.set(tpl.id, tpl.name || tpl.id)
      }
    }
    buildTemplateNameMap.value = nameMap
    promoteTemplateNameMap.value = nameMap
    if (results[4].status === 'fulfilled') {
      const payload = results[4].value || {}
      const summary = payload.summary || payload.data?.summary || {}
      const n = Number(summary.forward_terminal)
      stats7dDeploys.value = Number.isFinite(n) ? n : 0
    } else {
      stats7dDeploys.value = null
    }
    deliveryLoaded.value = true
    if (warnings.length) {
      deliveryLoadWarning.value = `${warnings.join('；')}（权限不足或网络异常时其余项仍可查看）`
    }
  } catch {
    Message.error('加载交付配置失败')
  } finally {
    deliveryLoading.value = false
  }
}

const goReleasePolicyEdit = () => {
  router.push({ name: 'ProjectReleasePolicyEdit', params: { id: route.params.id } })
}
const goBuildPolicyEdit = () => {
  router.push({ name: 'ProjectBuildPolicyEdit', params: { id: route.params.id } })
}
const goQualityPolicyEdit = () => {
  router.push({ name: 'ProjectQualityPolicyEdit', params: { id: route.params.id } })
}
const goQualityAnalytics = () => {
  router.push({ name: 'ArtifactAnalytics' })
}
const goSpaceDeployStats = async () => {
  const query = { ...route.query, tab: 'deploy-stats', window: '7d' }
  await router.replace({ query })
  activeTab.value = 'deploy-stats'
}
const goAiQuotaEdit = () => {
  router.push({ name: 'ProjectAiQuotaEdit', params: { id: route.params.id } })
}
const goAiAgentPolicyEdit = () => {
  router.push({ name: 'ProjectAiAgentPolicyEdit', params: { id: route.params.id } })
}
const goAiLlmEdit = () => {
  router.push({ name: 'ProjectAiLlmEdit', params: { id: route.params.id } })
}
const goAiKnowledgeList = () => {
  router.push({ name: 'ProjectAiKnowledgeList', params: { id: route.params.id } })
}
const goAiResourceList = () => {
  router.push({ name: 'ProjectAiResourceList', params: { id: route.params.id } })
}
const goAiResourceCreate = () => {
  router.push({ name: 'ProjectAiResourceCreate', params: { id: route.params.id } })
}
const goAiResourceOpen = (item) => {
  if (item?.kind === 'knowledge') {
    goAiKnowledgeEdit(item)
    return
  }
  if (item?.overridden || item?.owner_scope === 'namespace') {
    router.push({
      name: 'ProjectAiResourceEdit',
      params: { id: route.params.id, rid: item.overlay_id || item.id },
    })
    return
  }
  router.push({
    name: 'ProjectAiResourceView',
    params: { id: route.params.id, rid: item.baseline_id || item.id },
  })
}
const goAiKnowledgeCreate = () => {
  router.push({ name: 'ProjectAiKnowledgeCreate', params: { id: route.params.id } })
}
const goAiKnowledgeEdit = (record) => {
  if (!record?.id) return
  router.push({
    name: 'ProjectAiKnowledgeEdit',
    params: { id: route.params.id, entryId: record.id },
  })
}

/** 项目智能体：ai_* 用途角色或命名启发式 */
const isAiReaderAccount = (record) => isAiAgentAccount(record)

const aiAgentAccounts = computed(() =>
  (serviceAccounts.value || []).filter((s) => isAiReaderAccount(s)),
)
const aiReaderAccounts = computed(() =>
  aiAgentAccounts.value.filter((s) => s.enabled !== false),
)
const aiReaderKeyCount = computed(() =>
  aiAgentAccounts.value.reduce((n, s) => n + (Number(s.api_key_count) || 0), 0),
)

const TIER_RANK = { L0: 0, L1: 1, L2: 2, L2r: 3, Lt: 4, L3: 5, Ld: 6, Lx: 7 }


const aiIdeHighestTier = computed(() => {
  let best = null
  for (const acc of aiReaderAccounts.value) {
    const p = aiBotPurpose(acc)
    if (!best || (TIER_RANK[p.tier] ?? -1) > (TIER_RANK[best.tier] ?? -1)) {
      best = p
    }
  }
  return best
})

const aiIdeTierSummary = computed(() => {
  const counts = {}
  for (const acc of aiReaderAccounts.value) {
    const t = aiBotPurpose(acc).tier
    counts[t] = (counts[t] || 0) + 1
  }
  const order = ['L0', 'L1', 'L2', 'L2r', 'Lt', 'L3', 'Ld', 'Lx', '—']
  const parts = order.filter((k) => counts[k]).map((k) => `${k}×${counts[k]}`)
  return parts.length ? parts.join(' · ') : '未开通'
})

const aiIdeReady = computed(() => aiReaderAccounts.value.length > 0)
const aiAgentPolicyLabel = computed(() => {
  const pol = aiAgentPolicy.value
  if (!pol || pol.unrestricted) return '不限制，可开通 L0～L3 / 自定义。AI Debug 仅系统管理员可绑。'
  const labels = (AI_AGENT_PURPOSE_OPTIONS || [])
    .filter((p) => (pol.allowed_purposes || []).includes(p.value))
    .map((p) => p.label || p.value)
  return labels.length ? `允许：${labels.join(' · ')}` : '已限制'
})
const aiIdeStatusLabel = computed(() => {
  if (!aiIdeReady.value) return '待开通'
  const h = aiIdeHighestTier.value
  if (h?.tier === 'L0') return '已有只读智能体'
  if (h?.tier) return `最高 ${h.tier}`
  return '已开通'
})
const aiIdeMetricLabel = computed(() =>
  aiAgentAccounts.value.length
    ? `${aiAgentAccounts.value.length} 个`
    : '未开通',
)
const aiIdeNextStep = computed(() => {
  if (!aiIdeReady.value) return '点右上角开通'
  if (aiReaderKeyCount.value <= 0) return '进入智能体签发 Key'
  return '进入智能体看接入引导'
})
const aiIdePrimaryLabel = computed(() =>
  aiIdeReady.value ? '进入智能体' : '开通智能体',
)
const aiBotCreateLabel = computed(() =>
  aiAgentAccounts.value.length ? '再开一类智能体' : '开通只读智能体',
)

const aiTabNextLabel = computed(() => {
  if (!aiLlmEnabled.value && !aiIdeReady.value) return '任选一条路径起步'
  if (!aiLlmEnabled.value) return '可配页内大模型'
  if (!aiIdeReady.value) return '可开项目智能体'
  if (aiKnowledgeCount.value === 0) return '可选补知识'
  return '两路可用'
})

const scrollToAiSection = (id) => {
  const el = typeof document !== 'undefined' ? document.getElementById(id) : null
  if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
  if (id && route.hash !== `#${id}`) {
    router.replace({ hash: `#${id}` }).catch(() => {})
  }
}

const AI_HASH_SECTIONS = new Set(['ai-path', 'ai-web', 'ai-ide', 'ai-knowledge'])

const honorAiHash = () => {
  if (activeTab.value !== 'ai') return
  const hash = String(route.hash || '').replace(/^#/, '')
  if (!AI_HASH_SECTIONS.has(hash)) return
  nextTick(() => {
    requestAnimationFrame(() => {
      const el = typeof document !== 'undefined' ? document.getElementById(hash) : null
      if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    })
  })
}

const aiBotColumns = [
  { title: '名称', slotName: 'name', width: 260 },
  { title: '档位', slotName: 'purpose', width: 180 },
  { title: 'API Key', slotName: 'keys', width: 88, align: 'right' },
  { title: '状态', slotName: 'enabled', width: 88, align: 'center' },
  { title: '操作', slotName: 'actions', width: 200, align: 'center' },
]

const aiBotPurpose = (record) => {
  const names = (record?.roles || [])
    .map((r) => r?.name || (typeof r === 'string' ? r : ''))
    .filter(Boolean)
  if (!names.length) return { tier: '—', label: '待归类' }
  if (names.length === 1) {
    const meta = agentRoleMeta(names[0])
    if (meta.tier) return { tier: meta.tier, label: meta.label || names[0] }
    return { tier: 'Lx', label: '自定义' }
  }
  const highest = agentHighestPurpose(names)
  if (highest?.tier) {
    return {
      tier: highest.tier,
      label: `${highest.label || highest.tier}（组合）`,
    }
  }
  return { tier: 'Lx', label: '自定义' }
}

const goCreateAiBot = () => {
  if (!detail.value?.id) return
  router.push({
    name: 'ServiceAccountCreate',
    params: { id: detail.value.id },
    query: { purpose: 'ai_agent' },
  })
}

const goEditAiBot = (record) => {
  if (!detail.value?.id || !record?.id) return
  router.push({
    name: 'ServiceAccountEdit',
    params: { id: detail.value.id, saId: record.id },
    query: { purpose: 'ai_agent' },
  })
}

const goExecutionApprovals = () => {
  if (!detail.value?.id) return
  router.push({
    name: 'ProjectExecutionApprovals',
    params: { id: detail.value.id },
    query: { status: 'pending' },
  })
}

const aiLlmEnabled = computed(() => !!aiLlmView.value?.effective?.enabled)

/** 空态下一步：按缺口提示，双路径可并行起步 */
const aiOnboarding = computed(() => {
  const llmOk = aiLlmEnabled.value
  const ideOk = aiIdeReady.value
  if (!llmOk && !ideOk) {
    return {
      type: 'info',
      title: '还没接上任何路径。',
      desc: '页内助手先启用大模型；项目智能体先开通（默认 L0 只读）。下方「先选场景」有说明。',
      actions: [
        { label: '配置大模型', run: goAiLlmEdit },
        { label: '开通智能体', run: goAiIdePrimary },
      ],
    }
  }
  if (!llmOk) {
    return {
      type: 'info',
      title: '页内助手还不能对话：',
      desc: '请先为本空间启用大模型（或确认平台默认已启用）。',
      actions: [{ label: '去配置大模型', run: goAiLlmEdit }],
    }
  }
  if (!ideOk) {
    return {
      type: 'info',
      title: '要用 Cursor / Copilot / Codex？',
      desc: '开通项目智能体，进入后签发 API Key，再按该页引导接到本机客户端。',
      actions: [{ label: '开通智能体', run: goAiIdePrimary }],
    }
  }
  if (aiLoaded.value && aiKnowledgeCount.value === 0) {
    return {
      type: 'info',
      title: '可选：补运维知识',
      desc: '写几条本空间常见故障处置，页内与智能体回答会更贴团队习惯。',
      actions: [{ label: '新建知识', run: goAiKnowledgeCreate }],
    }
  }
  return null
})

const goCredentialsTab = () => {
  activeTab.value = 'credentials'
}

const goAiAgentOpsLog = () => {
  app.value.current_system = 'DevelopSystem'
  router.push({
    name: 'OperationLogList',
    query: {
      actor_kind: 'service_account',
      ...(detail.value?.code ? { space_code: detail.value.code } : {}),
    },
  })
}

const loadAiAgentRecentOps = async () => {
  const code = detail.value?.code
  if (!code) {
    aiAgentRecentOps.value = []
    return
  }
  aiAgentOpsLoading.value = true
  try {
    await ensureEventCatalog().catch(() => {})
    const resp = await API.flow.EventList({
      page_number: 1,
      page_size: 5,
      order_by: 'DESC',
      actor_kind: 'service_account',
      space_code: code,
    })
    aiAgentRecentOps.value = resp?.items || []
    await resolveEventOperatorLabels(aiAgentRecentOps.value)
  } catch {
    aiAgentRecentOps.value = []
  } finally {
    aiAgentOpsLoading.value = false
  }
}

const formatAiAgentEventLine = (ev) => {
  const when = formatEventTime(ev?.time || ev?.created_at)
  const who = eventOperator(ev)
  const action = eventTypeLabel(ev?.type)
  const name = ev?.resource_name || eventSummary(ev)
  return `${when} · ${who} · ${action} · ${name}`
}

const canOpenAiAgentEvent = (ev) => canOpenEventResource(ev)

const openAiAgentEvent = (ev) => {
  const loc = eventResourceRoute(ev)
  if (loc) router.push(loc)
}

const refreshAiIdeSection = async () => {
  await Promise.all([loadServiceAccounts(), loadAiAgentRecentOps()])
}

const goAiIdePrimary = () => {
  if (!detail.value?.id) return
  const first = aiReaderAccounts.value[0]
  if (first?.id) {
    goAPIKeys(first)
    return
  }
  router.push({
    name: 'ServiceAccountCreate',
    params: { id: detail.value.id },
    query: { purpose: 'ai_agent' },
  })
}

const aiQuotaOverride = computed(() => aiQuotaView.value?.source === 'override')
const aiLlmOverride = computed(() => {
  const m = aiLlmView.value?.mode || aiLlmView.value?.source
  return m && m !== 'platform_default' && m !== 'platform'
})
const aiLlmEnabledLabel = computed(() =>
  aiLlmView.value?.effective?.enabled ? '已启用' : '未启用',
)
const aiQuotaSourceLabel = computed(() => (aiQuotaOverride.value ? '空间覆盖' : '平台默认'))
const aiLlmSourceLabel = computed(() => {
  const m = aiLlmView.value?.mode || aiLlmView.value?.source
  if (m === 'provider_ref') return '选用平台模型'
  if (m === 'custom' || m === 'override') return '空间自定义'
  return '平台默认'
})
const aiKnowledgeCount = computed(() => (aiKnowledgeItems.value || []).length)
const aiKnowledgeEnabledCount = computed(
  () => (aiKnowledgeItems.value || []).filter((e) => e && e.enabled !== false).length,
)
const aiKnowledgePreview = computed(() =>
  (aiKnowledgeItems.value || []).slice(0, 3).map((e) => ({
    id: e.id,
    title: e.title || e.id,
    surfaces: e.surfaces || [],
    enabled: e.enabled !== false,
  })),
)
const aiResourceBaselineCount = computed(
  () =>
    (aiResourceItems.value || []).filter(
      (e) => e && e.owner_scope === 'role' && !e.overridden,
    ).length,
)
const aiResourceOverlayCount = computed(
  () =>
    (aiResourceItems.value || []).filter(
      (e) => e && e.kind !== 'knowledge' && (e.overridden || e.owner_scope === 'namespace'),
    ).length,
)
const aiResourcePreview = computed(() => (aiResourceItems.value || []).slice(0, 4))
const aiSpaceUsagePrompts = computed(() => (AI_SPACE_USAGE_PROMPTS || []).filter(Boolean))
const aiConsumeLabel = (v) =>
  (AI_CONSUME_OPTIONS || []).find((o) => o.value === v)?.label || v || ''
const aiGrantHintLabel = (v) =>
  (AI_GRANT_HINT_OPTIONS || []).find((o) => o.value === v)?.label || v || ''
const copyAiSpacePhrase = async (text) => {
  try {
    await navigator.clipboard.writeText(String(text || ''))
    Message.success('已复制，粘贴到已接入 MCP 的 Agent 对话即可')
  } catch {
    Message.error('复制失败')
  }
}
const aiQuotaFact = (key) => {
  const v = aiQuotaView.value?.effective?.[key]
  if (v == null || Number(v) === 0) return '不限'
  return String(v)
}

const loadAiSettings = async () => {
  const code = detail.value?.code
  if (!code) return
  aiLoading.value = true
  aiLoadWarning.value = ''
  const warnings = []
  try {
    try {
      await ensureAiCatalog()
    } catch {
      /* catalog optional for metrics; tier labels degrade */
    }
    try {
      aiQuotaView.value = await API.ai.GetSpaceQuota(code)
    } catch {
      aiQuotaView.value = null
      warnings.push('配额')
    }
    try {
      aiAgentPolicy.value = await API.ai.GetAgentPolicy(code)
    } catch {
      aiAgentPolicy.value = null
      warnings.push('智能体档位')
    }
    try {
      aiLlmView.value = await API.ai.GetSpaceLLM(code)
    } catch {
      aiLlmView.value = null
      warnings.push('大模型')
    }
    try {
      const resp = await API.ai.ListKnowledge({ namespace: code })
      aiKnowledgeItems.value = resp?.items || []
    } catch {
      aiKnowledgeItems.value = []
      warnings.push('Runbook')
    }
    try {
      const resp = await API.ai.ListAIResources({ namespace: code })
      aiResourceItems.value = resp?.items || []
    } catch {
      aiResourceItems.value = []
      warnings.push('AI 规范')
    }
    // IDE 卡依赖服务账号列表（与「项目凭证」同源）
    await loadServiceAccounts()
    await loadAiAgentRecentOps()
    await refreshPendingExecution()
    aiLoaded.value = true
    if (warnings.length) {
      aiLoadWarning.value = `${warnings.join('、')}加载失败（权限不足或网络异常）`
    }
    honorAiHash()
  } finally {
    aiLoading.value = false
  }
}

const deliveryPrimaryCta = computed(() => {
  if (!releasePolicyConfigured.value) {
    return { label: '配置发版策略', run: goReleasePolicyEdit }
  }
  if (!buildPolicyConfigured.value) {
    return { label: '配置构建策略', run: goBuildPolicyEdit }
  }
  return { label: '编辑发版策略', run: goReleasePolicyEdit }
})
const { count: pendingAccessCount, refresh: refreshPendingAccess } = usePendingAccessRequests()
const {
  count: pendingExecutionCount,
  refresh: refreshPendingExecution,
  canReview: canReviewExecutionFn,
} = usePendingExecutionApprovals()
const authzStore = useAuthzStore()
const canReviewAccess = computed(() => authzStore.canReviewAccess())
const canReviewExecution = computed(() => canReviewExecutionFn())
const canCreateAccess = computed(() => authzStore.canCreateAccessRequest())

const onAiNextClick = () => {
  if (canReviewExecution.value && pendingExecutionCount.value > 0) {
    goExecutionApprovals()
    return
  }
  if (!aiLlmEnabled.value) {
    scrollToAiSection('ai-path')
    return
  }
  if (!aiIdeReady.value) {
    scrollToAiSection('ai-ide')
    return
  }
  if (aiKnowledgeCount.value === 0) {
    scrollToAiSection('ai-knowledge')
    return
  }
  scrollToAiSection('ai-path')
}

const pendingListLoading = ref(false)
const pendingRequests = ref([])

const membersSubtitle = computed(() => {
  if (canReviewAccess.value || canManageMembers.value) {
    return '管理本空间成员与角色；可将「空间管理员」委托给同事代管成员与审批。有待审申请时在下方处理。'
  }
  if (canCreateAccess.value) {
    return '你当前不能管理成员。需要更多权限时，可申请「空间管理员」或其它空间角色。'
  }
  return '你当前不能管理成员。请联系空间负责人或空间管理员在本页为你绑定角色。'
})

const temporaryMemberCount = computed(
  () => (members.value || []).filter((m) => !!m.expired_at && !isExpired(m.expired_at)).length,
)
const expiredMemberCount = computed(
  () => (members.value || []).filter((m) => !!m.expired_at && isExpired(m.expired_at)).length,
)

const nsAdminMembers = computed(() =>
  (members.value || []).filter((m) => memberHasRole(m, 'ns_admin')),
)

const memberHasRole = (record, roleName) =>
  !!(record?.roles || []).some((r) => r?.name === roleName)

const memberRoleTagColor = (name) => {
  if (name === 'ns_admin') return 'purple'
  if (name === 'biz_ops') return 'green'
  if (name === 'biz_dev') return 'arcoblue'
  if (name === 'biz_test') return 'cyan'
  if (name === 'member') return 'gray'
  return 'arcoblue'
}

/** 负责人也可挂 ns_admin 徽章以外的「设为」按钮：负责人不需要一键（归属已足够） */
const canToggleNsAdmin = (record) => {
  if (!canManageMembers.value || !record) return false
  if (Number(record.user_id) === Number(detail.value?.owner_user_id)) return false
  return true
}

const resolveNsAdminRoleId = async () => {
  if (!roleOptions.value.length) await loadMemberOptions()
  const hit = (roleOptions.value || []).find((r) => r.name === 'ns_admin')
  return hit?.id
}

const toggleNsAdmin = async (record) => {
  if (!canToggleNsAdmin(record)) return
  const nsAdminId = await resolveNsAdminRoleId()
  if (!nsAdminId) {
    Message.warning('未找到「空间管理员」角色，请确认服务已同步内置角色')
    return
  }
  const currentIds = record.role_ids?.length
    ? [...record.role_ids]
    : (record.roles || []).map((r) => r.id).filter(Boolean)
  const has = currentIds.some((id) => Number(id) === Number(nsAdminId))
  const nextIds = has
    ? currentIds.filter((id) => Number(id) !== Number(nsAdminId))
    : [...currentIds, nsAdminId]
  if (!nextIds.length) {
    Message.warning('取消后至少保留一个空间角色，请用「调整角色」处理')
    return
  }
  const name = record.user?.nick_name || record.user?.user_name || record.user_id
  Modal.confirm({
    title: has ? '取消空间管理员' : '设为空间管理员',
    content: has
      ? `确认取消「${name}」的空间管理员委托？其将不再能管理成员与审批。`
      : `确认将「${name}」设为空间管理员？可代管成员、审批申请与服务账号，不能转让负责人。`,
    onOk: async () => {
      await API.mcenter.UpdateNamespaceMember(detail.value.id, {
        id: record.id,
        role_ids: nextIds,
        enabled: record.enabled !== false,
        expired_at: record.expired_at || null,
      })
      Message.success(has ? '已取消空间管理员' : '已设为空间管理员')
      await loadMembers()
    },
  })
}

const goApplyAccess = () => {
  router.push(accessRequestRoute())
}
const reviewVisible = ref(false)
const reviewAction = ref('approve')
const reviewRecord = ref(null)

const loadPendingRequests = async () => {
  if (!canReviewAccess.value) {
    pendingRequests.value = []
    return
  }
  try {
    pendingListLoading.value = true
    const ns = detail.value?.code || token.value?.namespace_name
    const data = await API.mcenter.AccessRequestList({
      status: 'pending',
      namespace: ns,
      page_number: 1,
      page_size: 50,
    })
    pendingRequests.value = data?.items || []
    await refreshPendingAccess()
  } catch {
    pendingRequests.value = []
  } finally {
    pendingListLoading.value = false
  }
}

const openReview = (record, action) => {
  reviewRecord.value = record
  reviewAction.value = action
  reviewVisible.value = true
}

const onReviewDone = async () => {
  await Promise.all([loadPendingRequests(), loadMembers(), refreshPendingAccess()])
}

const membersLoading = ref(false)
const membersLoaded = ref(false)
const members = ref([])
const optionsLoading = ref(false)
const userOptions = ref([])
const roleOptions = ref([])
const defaultMemberRoleId = ref(0)

const memberModalVisible = ref(false)
const memberModalMode = ref('add')
const memberSubmitting = ref(false)
const editingMemberId = ref(null)
const editingMemberUserId = ref(null)
const editingMemberLabel = ref('')

const memberForm = ref({
  user_id: undefined,
  role_ids: [],
  enabled: true,
  has_expiry: false,
  expired_at: undefined,
})

const editingIsOwner = computed(
  () =>
    memberModalMode.value === 'edit' &&
    Number(editingMemberUserId.value) === Number(detail.value?.owner_user_id),
)

const selectedMemberRoles = computed(() =>
  (roleOptions.value || []).filter((r) => memberForm.value.role_ids?.includes(r.id)),
)

const MEMBER_ROLE_FALLBACK = {
  member: '基础空间成员，可浏览本空间资源。',
  ns_admin: '空间治理：成员、服务账号与空间配置（非负责人转让）。',
  biz_dev: '业务开发：应用、流水线与交付相关能力。',
  biz_ops: '业务运维：发布、环境与运维执行相关能力。',
}

const memberRoleFallbackDesc = (name) =>
  MEMBER_ROLE_FALLBACK[name] || '空间角色，能力由角色权限矩阵决定。'

const toggleMemberRole = (roleId) => {
  const ids = memberForm.value.role_ids || []
  const next = ids.includes(roleId) ? ids.filter((id) => id !== roleId) : [...ids, roleId]
  memberForm.value.role_ids = next
}

const memberBlockReason = computed(() => {
  if (memberModalMode.value === 'add' && !memberForm.value.user_id) return '请选择用户'
  if (!memberForm.value.role_ids?.length) return '请至少选择一个空间角色'
  if (memberForm.value.has_expiry && !memberForm.value.expired_at) return '请选择到期时间'
  return ''
})

const enabledSaCount = computed(
  () => (serviceAccounts.value || []).filter((s) => s.enabled !== false).length,
)
const disabledSaCount = computed(
  () => (serviceAccounts.value || []).filter((s) => s.enabled === false).length,
)

const memberColumns = [
  { title: '用户', slotName: 'user', width: 200 },
  { title: '角色', slotName: 'role', width: 200 },
  { title: '状态', slotName: 'enabled', width: 100, align: 'center' },
  { title: '有效期', slotName: 'expired_at', width: 170 },
  { title: '操作', slotName: 'actions', width: 280, align: 'center' },
]

const saLoading = ref(false)
const saLoaded = ref(false)
const serviceAccounts = ref([])
const saColumns = [
  { title: '名称', slotName: 'name', width: 220 },
  { title: '描述', dataIndex: 'description', ellipsis: true, tooltip: true },
  { title: '状态', slotName: 'enabled', width: 100, align: 'center' },
  { title: '操作', slotName: 'actions', width: 140, align: 'center' },
]

const canManageMembers = computed(() => {
  if (!detail.value) return false
  if (authzStore.isAdmin || authzStore.isNamespaceOwner) return true
  return hasPerm('mcenter.namespace:member_manage')
})

const canManageSA = computed(() => {
  if (!detail.value) return false
  if (token.value?.is_admin) return true
  return hasPerm('mcenter.service_account:manage')
})

const nsForceSealed = computed(() => {
  const v = detail.value?.extras?.force_sealed_sensitive
  return v === 'true' || v === '1'
})
const nsForceSealSaving = ref(false)
const nsForceSealBlockReason = computed(() => {
  if (!detail.value) return '项目未加载'
  if (authzStore.isAdmin || authzStore.isNamespaceOwner || hasPerm('mcenter.namespace:manage')) {
    return ''
  }
  return '需要项目管理权限才能修改空间密封策略'
})

const onNsForceSealChange = async (checked) => {
  if (nsForceSealBlockReason.value) {
    Message.warning(nsForceSealBlockReason.value)
    return
  }
  const d = detail.value
  if (!d?.id) return
  const extras = { ...(d.extras || {}) }
  if (checked) {
    extras.force_sealed_sensitive = 'true'
  } else {
    delete extras.force_sealed_sensitive
  }
  try {
    nsForceSealSaving.value = true
    const updated = await API.mcenter.UpdateNamespace({
      id: d.id,
      code: d.code,
      name: d.name,
      description: d.description || '',
      labels: d.labels || {},
      icon: d.icon || '',
      owner_user_id: d.owner_user_id,
      enabled: d.enabled !== false,
      create_by: d.create_by,
      extras,
    })
    detail.value = updated || { ...d, extras }
    Message.success(checked ? '已开启空间级强制密封' : '已关闭空间级强制密封')
  } finally {
    nsForceSealSaving.value = false
  }
}

const availableUsers = computed(() => {
  const joined = new Set(members.value.map((item) => Number(item.user_id)))
  return userOptions.value.filter((u) => !joined.has(Number(u.id)))
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const isExpired = (time) => {
  if (!time) return false
  return new Date(time).getTime() <= Date.now()
}

const toApiExpiredAt = (value) => {
  if (!value) return null
  const date = new Date(String(value).replace(/-/g, '/'))
  if (Number.isNaN(date.getTime())) return null
  return date.toISOString()
}

const fromApiExpiredAt = (value) => {
  if (!value) return undefined
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return undefined
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

const goEdit = () => {
  router.push({ name: 'ProjectEdit', params: { id: route.params.id } })
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.mcenter.NamespaceDetail(route.params.id)
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

const loadMembers = async () => {
  if (!detail.value?.id) return
  try {
    membersLoading.value = true
    const resp = await API.mcenter.NamespaceMemberList(detail.value.id)
    members.value = resp?.items || []
    membersLoaded.value = true
  } catch {
    members.value = []
  } finally {
    membersLoading.value = false
  }
}

const loadMemberOptions = async () => {
  if (!detail.value?.id) return
  try {
    optionsLoading.value = true
    const resp = await API.mcenter.NamespaceMemberOptions(detail.value.id)
    userOptions.value = resp?.users || []
    roleOptions.value = resp?.roles || []
    defaultMemberRoleId.value = resp?.default_role_id || 0
  } catch {
    userOptions.value = []
    roleOptions.value = []
    defaultMemberRoleId.value = 0
  } finally {
    optionsLoading.value = false
  }
}

const loadServiceAccounts = async () => {
  if (!detail.value?.id) return
  try {
    saLoading.value = true
    const resp = await API.mcenter.ServiceAccountList(detail.value.id, {
      page_size: 100,
      page_number: 1,
    })
    serviceAccounts.value = resp?.items || []
    saLoaded.value = true
  } catch {
    serviceAccounts.value = []
  } finally {
    saLoading.value = false
  }
}

const handleTabChange = (key) => {
  if (key === 'members') {
    refreshPendingAccess()
    if (!membersLoaded.value) loadMembers()
    if (canReviewAccess.value) loadPendingRequests()
  }
  if (key === 'credentials' && !saLoaded.value) loadServiceAccounts()
  if (key === 'delivery' && !deliveryLoaded.value) loadDeliveryPolicies()
  if (key === 'ai' && !aiLoaded.value) loadAiSettings()
  else if (key === 'ai' && !saLoaded.value) loadServiceAccounts()
}

watch(activeTab, (key) => {
  if (key === 'members') {
    refreshPendingAccess()
    if (!membersLoaded.value) loadMembers()
    if (canReviewAccess.value) loadPendingRequests()
  }
  if (key === 'credentials' && !saLoaded.value) loadServiceAccounts()
  if (key === 'delivery' && !deliveryLoaded.value) loadDeliveryPolicies()
  if (key === 'ai' && !aiLoaded.value) loadAiSettings()
  else if (key === 'ai' && !saLoaded.value) loadServiceAccounts()
  if (key === 'ai') honorAiHash()
})

watch(
  () => route.hash,
  () => {
    if (activeTab.value === 'ai') honorAiHash()
  },
)

const resetMemberForm = () => {
  memberForm.value = {
    user_id: undefined,
    role_ids: [],
    enabled: true,
    has_expiry: false,
    expired_at: undefined,
  }
  editingMemberId.value = null
  editingMemberUserId.value = null
  editingMemberLabel.value = ''
}

const handleExpiryModeChange = () => {
  if (!memberForm.value.has_expiry) {
    memberForm.value.expired_at = undefined
  }
}

const openAddModal = async () => {
  if (!canManageMembers.value) {
    Message.warning('需要空间负责人、空间管理员或成员管理权限才能添加用户')
    return
  }
  memberModalMode.value = 'add'
  resetMemberForm()
  await loadMemberOptions()
  if (!roleOptions.value.length) {
    Message.warning('暂无可用的空间角色，请先在角色管理中创建空间角色')
    return
  }
  if (defaultMemberRoleId.value) {
    memberForm.value.role_ids = [defaultMemberRoleId.value]
  }
  memberModalVisible.value = true
}

const openEditModal = async (record) => {
  if (!canManageMembers.value) return
  memberModalMode.value = 'edit'
  editingMemberId.value = record.id
  editingMemberUserId.value = record.user_id
  editingMemberLabel.value =
    record.user?.nick_name || record.user?.user_name || String(record.user_id)
  memberForm.value = {
    user_id: record.user_id,
    role_ids: record.role_ids?.length
      ? [...record.role_ids]
      : record.roles?.map((r) => r.id) || [],
    enabled: record.enabled !== false,
    has_expiry: !!record.expired_at,
    expired_at: fromApiExpiredAt(record.expired_at),
  }
  await loadMemberOptions()
  memberModalVisible.value = true
}

const closeMemberModal = () => {
  memberModalVisible.value = false
  resetMemberForm()
}

const handleMemberSubmit = async () => {
  if (memberBlockReason.value) {
    Message.error(memberBlockReason.value)
    return false
  }

  const payload = {
    role_ids: memberForm.value.role_ids,
    enabled: memberForm.value.enabled,
    expired_at: memberForm.value.has_expiry
      ? toApiExpiredAt(memberForm.value.expired_at)
      : null,
  }

  try {
    memberSubmitting.value = true
    if (memberModalMode.value === 'edit') {
      await API.mcenter.UpdateNamespaceMember(detail.value.id, {
        id: editingMemberId.value,
        ...payload,
      })
      Message.success('角色已更新')
    } else {
      await API.mcenter.AddNamespaceMember(detail.value.id, {
        user_id: memberForm.value.user_id,
        ...payload,
      })
      Message.success('用户已添加到空间')
    }
    closeMemberModal()
    await loadMembers()
    return true
  } catch {
    return false
  } finally {
    memberSubmitting.value = false
  }
}

const handleMemberSubmitManual = async () => {
  await handleMemberSubmit()
}

const confirmRemove = (record) => {
  if (record.user_id === detail.value?.owner_user_id) {
    Message.warning('不能移除空间负责人，请先在编辑空间中转让负责人')
    return
  }
  const name = record.user?.user_name || record.user_id
  Modal.warning({
    title: '移除用户',
    content: `确定将「${name}」移出当前空间吗？移除后该用户将失去本空间授权。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.DeleteNamespaceMember(detail.value.id, record.id)
      Message.success('已移除')
      await loadMembers()
    },
  })
}

const goCreateSA = () => {
  if (!canManageSA.value || !detail.value?.id) return
  router.push({
    name: 'ServiceAccountCreate',
    params: { id: detail.value.id },
  })
}

const toggleSA = (record) => {
  const next = !record.enabled
  Modal.warning({
    title: next ? '启用服务账号' : '禁用服务账号',
    content: next
      ? `确认启用「${record.display_name || record.user_name}」？`
      : `禁用后将吊销其全部 API Key，确认？`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.UpdateServiceAccount(detail.value.id, record.id, { enabled: next })
      Message.success(next ? '已启用' : '已禁用')
      await loadServiceAccounts()
    },
  })
}

const confirmDeleteSA = (record) => {
  Modal.warning({
    title: '删除服务账号',
    content: `确认删除「${record.display_name || record.user_name}」？将吊销全部 Key 并移除授权。`,
    hideCancel: false,
    onOk: async () => {
      await API.mcenter.DeleteServiceAccount(detail.value.id, record.id)
      Message.success('已删除')
      await loadServiceAccounts()
    },
  })
}

const goAPIKeys = (record) => {
  if (!record?.id || !detail.value?.id) return
  router.push({
    name: 'ServiceAccountApiKeyList',
    params: {
      id: detail.value.id,
      saId: record.id,
    },
    query: isAiAgentAccount(record) ? { purpose: 'ai_agent' } : {},
  })
}

const goProjectSecrets = (domain) => {
  const code = detail.value?.code
  if (domain === 'ops') {
    router.push({
      name: 'OpsSecretList',
      query: code ? { namespace: code } : {},
    })
    return
  }
  router.push({
    name: 'SecretList',
    query: code ? { namespace: code } : {},
  })
}

onMounted(async () => {
  await loadDetail()
  // 基础信息依赖成员列表展示「空间管理员」；成员 Tab 也会复用
  await loadMembers()
  if (detail.value?.code) {
    loadDeliveryPolicies()
  }
  if (activeTab.value === 'members') {
    await refreshPendingAccess()
    if (canReviewAccess.value) await loadPendingRequests()
  }
  if (activeTab.value === 'credentials') {
    await loadServiceAccounts()
  }
  if (activeTab.value === 'ai') {
    await loadAiSettings()
  }
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.members-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.cred-hub-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 16px;
}

.cred-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cred-section-head .detail-block-title {
  margin: 0;
}

.cred-section-lead {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

.cred-section-lead code {
  font-size: 12px;
}

.ai-bot-section {
  margin-top: 8px;
}

.ai-bot-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.ai-bot-roles {
  font-size: 12px;
  color: var(--color-text-2);
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.ns-mle-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  width: 100%;
}

.cred-hub-card {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cred-hub-card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
}

.cred-hub-card-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-3);
  flex: 1;
}

.cred-hub-card-desc code {
  font-size: 12px;
  color: var(--color-text-2);
}

.delivery-spin {
  display: block;
  width: 100%;
  margin-top: 16px;
}

.delivery-load-warn {
  margin: 12px 0 0;
  font-size: 12px;
  line-height: 1.5;
}

.delivery-load-warn :deep(.arco-alert-body),
.delivery-load-warn :deep(.arco-alert-content) {
  font-size: 12px;
  line-height: 1.5;
}

.delivery-status-hint {
  font-size: 12px;
  color: var(--color-text-3);
}

.disabled-btn-wrap {
  display: inline-block;
}

.delivery-hub-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}
.ai-tab .detail-block + .detail-block {
  margin-top: 20px;
}

.ai-tab #ai-path,
.ai-tab #ai-web,
.ai-tab #ai-ide,
.ai-tab #ai-knowledge {
  scroll-margin-top: 72px;
}

.ai-section-lead {
  margin: 4px 0 14px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.ai-section-lead strong {
  color: var(--color-text-2);
  font-weight: 600;
}

.ai-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}

.ai-section-head .detail-block-title {
  margin-bottom: 0;
}

.ai-section-head .ai-section-lead {
  margin-bottom: 0;
  max-width: 52rem;
}

.ai-path-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

@media (max-width: 720px) {
  .ai-path-grid {
    grid-template-columns: 1fr;
  }
}

.ai-path-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.ai-path-card.is-ide {
  border-color: var(--color-border-3);
}

.ai-path-card-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.ai-path-index {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  margin-top: 1px;
  font-size: 12px;
  font-weight: 600;
  color: rgb(var(--primary-6));
  border: 1px solid rgba(var(--primary-6), 0.35);
  background: rgba(var(--primary-6), 0.06);
}

.ai-path-card-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
  margin-bottom: 4px;
}

.ai-path-card-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.ai-path-steps {
  margin: 0;
  padding-left: 18px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--color-text-2);
}

.ai-path-card-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: auto;
  padding-top: 4px;
}

.ai-config-grid {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ai-config-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

@media (max-width: 640px) {
  .ai-config-row {
    flex-direction: column;
  }
}

.ai-config-main {
  min-width: 0;
  flex: 1;
}

.ai-config-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.ai-config-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.ai-config-hint {
  margin: 0 0 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.ai-config-facts {
  margin: 0;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px 12px;
}

@media (max-width: 720px) {
  .ai-config-facts {
    grid-template-columns: 1fr 1fr;
  }
}

.ai-config-fact-wide {
  grid-column: 1 / -1;
}

.ai-config-facts dt {
  font-size: 11px;
  color: var(--color-text-3);
}

.ai-config-facts dd {
  margin: 2px 0 0;
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
}

.ai-config-facts dd.is-muted,
.ai-url-dd.is-muted {
  color: var(--color-text-3);
}

.ai-config-actions {
  flex-shrink: 0;
}

.ai-ide-empty-hint {
  margin: 0 0 12px;
  padding: 10px 12px;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-2);
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.ai-ide-empty-hint strong {
  margin-right: 6px;
  color: var(--color-text-1);
  font-weight: 600;
}

.ai-ide-summary {
  margin: 0 0 12px;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-2);
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.ai-ide-sep {
  margin: 0 6px;
  color: var(--color-text-4);
}

.ai-agent-recent {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px dashed var(--color-border-2);
}

.ai-agent-recent-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 8px;
}

.ai-agent-recent-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-2);
}

.ai-agent-recent-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ai-agent-recent-list li {
  font-size: 12px;
  line-height: 1.45;
  color: var(--color-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ai-agent-recent-empty {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.ai-bot-roles {
  font-size: 12px;
  color: var(--color-text-2);
}

.ai-onboarding-body {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.ai-onboarding-text {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.ai-onboarding-text strong {
  color: var(--color-text-1);
  font-weight: 600;
}

.ai-knowledge-strip {
  display: flex;
  align-items: flex-start;
  gap: 20px;
  flex-wrap: wrap;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.ai-knowledge-stats {
  display: flex;
  gap: 16px;
  flex-shrink: 0;
}

.ai-knowledge-stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 56px;
}

.ai-knowledge-num {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--color-text-1);
  font-variant-numeric: tabular-nums;
}

.ai-knowledge-label {
  font-size: 11px;
  color: var(--color-text-3);
}

.ai-knowledge-body {
  flex: 1;
  min-width: 12rem;
}

.ai-knowledge-tip {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.ai-nl-phrases {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin: 8px 0 0;
}

.ai-nl-phrases-label {
  font-size: 12px;
  color: var(--color-text-3);
}

.ai-knowledge-list {
  margin: 8px 0 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ai-knowledge-item {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  font-size: 13px;
}

.ai-knowledge-item .primary-link {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ai-knowledge-surface {
  flex-shrink: 0;
  font-size: 11px;
  color: var(--color-text-3);
}

.delivery-hub-howto {
  margin: -4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.delivery-hub-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 18px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
  min-height: 300px;
}

.delivery-hub-card.is-release {
  border-color: rgba(var(--primary-6), 0.28);
  background: linear-gradient(
    180deg,
    rgba(var(--primary-6), 0.04) 0%,
    var(--color-bg-1) 48%
  );
}

.delivery-hub-card.is-quality {
  border-color: rgba(var(--success-6), 0.28);
}

.delivery-hub-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.delivery-hub-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  font-size: 18px;
  color: var(--color-text-2);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.delivery-hub-icon.is-release {
  color: rgb(var(--primary-6));
  border-color: rgba(var(--primary-6), 0.35);
  background: rgba(var(--primary-6), 0.06);
}

.delivery-hub-icon.is-quality {
  color: rgb(var(--success-6));
  border-color: rgba(var(--success-6), 0.35);
  background: rgba(var(--success-6), 0.06);
}

.delivery-hub-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--color-text-1);
}

.delivery-hub-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.55;
  color: var(--color-text-3);
}

.delivery-hub-facts {
  margin: 0;
  display: grid;
  gap: 8px;
}

.delivery-hub-fact {
  display: grid;
  grid-template-columns: 72px minmax(0, 1fr);
  gap: 8px;
  align-items: baseline;
}

.delivery-hub-fact dt {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
}

.delivery-hub-fact dd {
  margin: 0;
  font-size: 13px;
  color: var(--color-text-1);
  word-break: break-all;
}

.delivery-path-preview {
  padding: 10px 12px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.delivery-path-preview-label {
  margin-bottom: 8px;
  font-size: 11px;
  color: var(--color-text-3);
}

.delivery-path-preview-flow {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.delivery-path-node {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 500;
  color: var(--color-text-1);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.delivery-path-arrow {
  color: var(--color-text-4);
  font-size: 12px;
}

.delivery-chip-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-height: 24px;
}

.delivery-chip-row.is-empty {
  align-items: center;
}

.delivery-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  font-size: 11px;
  color: var(--color-text-3);
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
}

.delivery-chip.is-on {
  color: rgb(var(--primary-6));
  border-color: rgba(var(--primary-6), 0.35);
  background: rgba(var(--primary-6), 0.06);
}

.delivery-hub-actions {
  margin-top: auto;
  padding-top: 4px;
}
.ai-url-dd {
  word-break: break-all;
  font-size: 12px;
}

.basic-delivery-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.delivery-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.delivery-card-head .detail-block-title {
  margin: 0 0 4px;
}

.delivery-card-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.5;
}

@media (max-width: 1100px) {
  .delivery-hub-grid {
    grid-template-columns: 1fr;
  }
}

.members-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.tab-title-with-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.tab-pending-badge :deep(.arco-badge-number) {
  transform: translate(0, -1px);
}

.btn-inline-badge {
  margin-left: 6px;
}

.btn-inline-badge :deep(.arco-badge-number) {
  position: static;
  transform: none;
  display: inline-flex;
}

.members-hint {
  color: var(--color-text-3);
  font-size: 13px;
  line-height: 1.5;
}

.members-pending-panel {
  margin-bottom: 16px;
  padding: 12px 14px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
}

.members-pending-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.members-pending-title {
  font-weight: 600;
  color: var(--color-text-1);
}

.members-pending-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.members-pending-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 10px;
  background: var(--color-bg-2, #fff);
}

.members-pending-main {
  min-width: 0;
  flex: 1;
}

.members-pending-who {
  font-size: 13px;
  color: var(--color-text-1);
}

.members-pending-reason {
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-modal-form {
  margin-bottom: 8px;
}

.member-role-item :deep(.arco-form-item-content) {
  display: block;
}

.member-role-lead {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--color-text-3);
  line-height: 1.55;
}

.member-role-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.member-role-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-height: 108px;
}

.member-role-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.member-role-card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.member-role-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-role-card-code {
  font-size: 11px;
  color: var(--color-text-3);
  line-height: 1.2;
}

.member-role-card-desc {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-2);
  line-height: 1.45;
  flex: 1;
}

.member-role-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--color-border-1);
}

.member-role-summary-label {
  font-size: 12px;
  color: var(--color-text-3);
  margin-right: 2px;
}

.grant-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.grant-card {
  text-align: left;
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  cursor: pointer;
}

.grant-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--color-primary-light-1);
}

.grant-card-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-1);
}

.enabled-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.enabled-hint {
  font-size: 13px;
  color: var(--color-text-3);
}

.name-cell {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.member-user-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  min-width: 0;
  text-align: left;
}

.ai-bot-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.member-user-main {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  min-width: 0;
}

.member-user-main .primary-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.primary-text {
  font-weight: 500;
  color: var(--color-text-1);
}

.muted-text {
  color: var(--color-text-3);
  font-size: 12px;
  line-height: 1.4;
}

.is-muted {
  color: var(--color-text-3);
}

.actions-cell {
  display: inline-flex;
}

.option-tag {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.table-spin {
  display: block;
  width: 100%;
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }

  .members-toolbar {
    flex-direction: column;
    align-items: flex-start;
  }

  .member-role-grid {
    grid-template-columns: 1fr;
  }
}
</style>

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
              <h1 class="detail-hero-title">{{ detail.secret_name }}</h1>
              <a-tag
                :color="secretStatusColor(detail.secret_status?.status)"
                size="medium"
              >
                {{ secretStatusLabel(detail.secret_status?.status) }}
              </a-tag>
              <a-tag color="cyan" size="medium">
                {{ secretKindLabel(resolveSecretKind(detail)) }}
              </a-tag>
              <a-tag v-if="isReference" color="purple" size="medium">一级引用</a-tag>
              <a-tag v-if="isManagedPlatformCi" color="magenta" size="medium">平台托管</a-tag>
              <a-tag :color="secretSecurityLevelColor(detail.security_level)" size="medium">
                {{ secretSecurityLevelLabel(detail.security_level) }}
              </a-tag>
              <a-tag v-if="detail.current_version" size="medium" color="arcoblue">
                v{{ detail.current_version }}
              </a-tag>
              <a-tag
                v-if="!isReference"
                size="medium"
                :color="currentStorageEngine === 'vault' ? 'purple' : 'gray'"
              >
                {{ storageEngineLabel(currentStorageEngine) }}
              </a-tag>
              <a-tag
                v-if="lifecycleSummary?.expiry_state && lifecycleSummary.expiry_state !== 'none' && lifecycleSummary.expiry_state !== 'ok'"
                size="medium"
                :color="secretExpiryStateColor(lifecycleSummary.expiry_state)"
              >
                {{ secretExpiryStateLabel(lifecycleSummary.expiry_state) }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">
              {{ detail.secret_desc || '暂无描述，密钥值已加密存储且不会明文回显' }}
            </p>
          </div>
          <div class="detail-hero-actions">
            <FavoriteButton
              resource-kind="secret"
              :resource-id="String(detail.id || route.params.id)"
              :title="detail.secret_name"
              :route-name="routes.detail"
              :route-params="{ id: String(detail.id || route.params.id) }"
            />
            <PermAction
              v-if="canMigrateToOps"
              code="flow.secret:manage"
              :block-reason="migrateBlockReason"
            >
              <template #default="{ disabled }">
                <a-button
                  :disabled="disabled"
                  :loading="migratingDomain"
                  @click="confirmMigrateToOps"
                >
                  迁移为部署密钥
                </a-button>
              </template>
            </PermAction>
            <PermAction
              v-if="canMigrateToDelivery"
              code="flow.secret:manage"
              :block-reason="migrateBlockReason"
            >
              <template #default="{ disabled }">
                <a-button
                  :disabled="disabled"
                  :loading="migratingDomain"
                  @click="confirmMigrateToDelivery"
                >
                  迁移为交付密钥
                </a-button>
              </template>
            </PermAction>
            <PermAction
              v-if="canMigrateStorage"
              code="flow.secret:manage"
              :block-reason="migrateStorageBlockReason"
            >
              <template #default="{ disabled }">
                <a-button
                  :disabled="disabled"
                  :loading="migratingStorage"
                  @click="confirmMigrateStorage"
                >
                  迁仓到{{ migrateStorageTargetLabel }}
                </a-button>
              </template>
            </PermAction>
            <PermAction code="flow.secret:manage">
              <template #default="{ disabled }">
                <a-button type="primary" size="medium" :disabled="disabled" @click="goEdit">
                  <template #icon><icon-edit /></template>
                  编辑
                </a-button>
              </template>
            </PermAction>
          </div>
        </section>

        <div class="detail-body">
          <a-alert
            v-if="isManagedPlatformCi"
            type="warning"
            class="rotation-reminder"
            :show-icon="true"
            banner
          >
            平台托管 CI 引用：禁止改绑目标 / 改成值类型 / 写入本地密文；密文与 Share 由系统空间维护。可调整本空间 AccessPolicy；关闭开通请删除本条。
          </a-alert>
          <a-alert
            v-if="apiKeySyncSource"
            type="info"
            class="rotation-reminder"
            :show-icon="true"
            banner
          >
            来源：API Key 同步（token #{{ apiKeySyncSource.tokenId }}
            <template v-if="apiKeySyncSource.saId">
              ，SA #{{ apiKeySyncSource.saId }}
            </template>
            <template v-if="apiKeySyncSource.domainLabel">
              ，域 {{ apiKeySyncSource.domainLabel }}
            </template>
            ）。吊销对应 API Key 会使本密钥停用；取用前须在访问策略中授权
            {{ apiKeySyncSource.authHint }}。
            <template #action>
              <a-space>
                <a-button
                  v-if="apiKeySyncSource.saId"
                  size="medium"
                  @click="goLinkedApiKeys"
                >
                  查看 API Key
                </a-button>
                <a-button type="primary" size="medium" @click="goAccessEdit">去授权</a-button>
              </a-space>
            </template>
          </a-alert>
          <a-alert
            v-if="lifecycleBanner"
            :type="lifecycleBannerType"
            class="rotation-reminder"
            :show-icon="true"
            banner
          >
            <div class="lifecycle-banner-title">{{ lifecycleBanner.title }}</div>
            <div class="lifecycle-banner-desc">{{ lifecycleBanner.desc }}</div>
            <template #action>
              <a-space wrap>
                <a-button
                  v-if="lifecycleBanner.showRotate"
                  type="primary"
                  size="medium"
                  :loading="triggering"
                  @click="handleTriggerRotation"
                >
                  立即轮转
                </a-button>
                <a-button
                  v-if="lifecycleBanner.showLifecycle"
                  :type="lifecycleBanner.showRotate ? 'outline' : 'primary'"
                  size="medium"
                  @click="goLifecycleEdit"
                >
                  配置生命周期
                </a-button>
                <a-button
                  v-if="lifecycleBanner.showRotationConfig"
                  size="medium"
                  @click="goRotationEdit"
                >
                  去配置轮转
                </a-button>
              </a-space>
            </template>
          </a-alert>
          <a-alert
            v-if="needsRotationReminder"
            type="warning"
            class="rotation-reminder"
            :show-icon="true"
            banner
            closable
          >
            L4 绝密建议配置自动轮转，当前为手动模式；不强制，可按需前往设置。
            <template #action>
              <a-button type="primary" size="medium" @click="goRotationEdit">去配置</a-button>
            </template>
          </a-alert>
          <a-alert
            v-if="usageHint"
            type="info"
            class="rotation-reminder"
            :show-icon="true"
            banner
          >
            {{ usageHint }}
            <template #action>
              <a-space wrap>
                <a-tag v-for="s in usageSummary.slice(0, 6)" :key="s" size="small">{{ s }}</a-tag>
                <PermAction
                  v-if="canMigrateToOps"
                  code="flow.secret:manage"
                  :block-reason="migrateBlockReason"
                >
                  <template #default="{ disabled }">
                    <a-button
                      type="primary"
                      size="medium"
                      :disabled="disabled"
                      :loading="migratingDomain"
                      @click="confirmMigrateToOps"
                    >
                      迁移为部署密钥
                    </a-button>
                  </template>
                </PermAction>
              </a-space>
            </template>
          </a-alert>
          <div class="detail-tabs-card page-panel">
            <a-tabs v-model:active-key="activeTab" type="line">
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
                          <div class="detail-field-value">{{ detail.secret_name }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">归属 SA</div>
                          <div class="detail-field-value">
                            <template v-if="detail.owner_service_account_id">
                              <code>{{ detail.owner_service_account_id }}</code>
                            </template>
                            <span v-else class="text-muted">未绑定</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">所属空间</div>
                          <div class="detail-field-value">
                            <code>{{ detail.namespace || 'default' }}</code>
                          </div>
                        </div>
                        <div v-if="isReference" class="detail-field is-full">
                          <div class="detail-field-label">引用目标</div>
                          <div class="detail-field-value">
                            <template v-if="detail.ref_target">
                              <code>{{ detail.ref_target.namespace }}</code>
                              /
                              <code>{{ detail.ref_target.secret_name }}</code>
                              <a-tag size="small" color="cyan" style="margin-left: 8px">
                                {{ secretKindLabel(detail.ref_target.secret_kind) }}
                              </a-tag>
                            </template>
                            <span v-else class="is-muted">{{ detail.ref_secret_id || '-' }}</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">状态</div>
                          <div class="detail-field-value">
                            <a-badge
                              :status="secretStatusBadge(detail.secret_status?.status)"
                              :text="secretStatusLabel(detail.secret_status?.status)"
                            />
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建人</div>
                          <div class="detail-field-value">{{ detail.create_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">创建时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.create_at) }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新人</div>
                          <div class="detail-field-value">{{ detail.update_by || '-' }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">更新时间</div>
                          <div class="detail-field-value">{{ formatTime(detail.update_at) }}</div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">描述</div>
                          <div class="detail-field-value" :class="{ 'is-muted': !detail.secret_desc }">
                            {{ detail.secret_desc || '-' }}
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">安全信息</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">用途类型</div>
                          <div class="detail-field-value">
                            {{ secretKindLabel(resolveSecretKind(detail)) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">安全等级</div>
                          <div class="detail-field-value">
                            <a-tag size="small" :color="secretSecurityLevelColor(detail.security_level)">
                              {{ secretSecurityLevelLabel(detail.security_level) }}
                            </a-tag>
                            <span class="level-hint">{{ secretSecurityLevelHint(detail.security_level) }}</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">密钥值</div>
                          <div class="detail-field-value masked-value">******</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">当前版本</div>
                          <div class="detail-field-value">v{{ detail.current_version || 1 }}</div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">加密类型</div>
                          <div class="detail-field-value">
                            {{ encryptTypeLabel(detail.encrypt_type) }}
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">说明</div>
                          <div class="detail-field-value is-muted">
                            管理端永不返回明文；业务侧取密须经 AccessPolicy 授权。
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">存储策略</h3>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">引擎</div>
                          <div class="detail-field-value">
                            {{ storageEngineLabel(detail.storage_policy?.engine) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最大版本数</div>
                          <div class="detail-field-value">{{ detail.storage_policy?.max_versions || 5 }}</div>
                        </div>
                        <div v-if="detail.storage_policy?.engine_ref" class="detail-field is-full">
                          <div class="detail-field-label">引擎引用</div>
                          <div class="detail-field-value">
                            <code>{{ detail.storage_policy.engine_ref }}</code>
                          </div>
                        </div>
                        <div class="detail-field is-full">
                          <div class="detail-field-label">说明</div>
                          <div class="detail-field-value is-muted">
                            创建后不可直接改引擎；需要切换请使用「迁仓」。Vault 引擎时敏感值不落业务库。
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">元数据</h3>
                      <div class="detail-fields">
                        <div class="detail-field is-full">
                          <div class="detail-field-label">明文键值</div>
                          <div class="detail-field-value">
                            <div v-if="metadataEntries.length" class="metadata-list">
                              <div
                                v-for="item in metadataEntries"
                                :key="item.key"
                                class="metadata-row"
                              >
                                <code class="metadata-key">{{ item.key }}</code>
                                <span class="metadata-eq">=</span>
                                <span class="metadata-value">{{ item.value }}</span>
                              </div>
                            </div>
                            <span v-else class="is-muted">暂无元数据</span>
                          </div>
                        </div>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane v-if="!isReference" key="share" title="跨空间共享">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <div class="rotation-block-head">
                        <div>
                          <h3 class="detail-block-title">共享授权</h3>
                          <p class="block-lead">
                            显式授权其它空间创建对本 Secret 的一级引用；未授权则无法创建引用类型 Secret。
                          </p>
                        </div>
                        <div class="rotation-block-actions">
                          <a-button type="primary" size="medium" @click="goShareEdit">
                            <template #icon><icon-edit /></template>
                            配置共享授权
                          </a-button>
                        </div>
                      </div>
                      <div class="access-summary">
                        <div class="access-summary-item">
                          <div class="access-summary-label">模式</div>
                          <a-tag
                            size="small"
                            :color="detail.share_policy?.mode === 'allowlist' ? 'purple' : 'gray'"
                          >
                            {{ secretShareModeLabel(detail.share_policy?.mode) }}
                          </a-tag>
                        </div>
                        <div class="access-summary-item">
                          <div class="access-summary-label">授权空间数</div>
                          <strong>{{ shareNamespaces.length }}</strong>
                        </div>
                      </div>
                      <div v-if="shareNamespaces.length" class="share-ns-list">
                        <a-tag
                          v-for="ns in shareNamespaces"
                          :key="ns"
                          size="small"
                          color="purple"
                        >
                          {{ ns }}
                        </a-tag>
                      </div>
                      <a-empty
                        v-else
                        description="尚未授权任何空间"
                        style="padding: 24px 0"
                      />
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane key="access" title="访问策略">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <div class="rotation-block-head">
                        <div>
                          <h3 class="detail-block-title">访问配置</h3>
                          <p class="block-lead">
                            控制谁可以取明文；与密钥值、轮转配置分离。
                          </p>
                        </div>
                        <div class="rotation-block-actions">
                          <a-button type="primary" size="medium" @click="goAccessEdit">
                            <template #icon><icon-edit /></template>
                            配置访问策略
                          </a-button>
                        </div>
                      </div>

                      <div class="access-summary">
                        <div class="access-summary-item">
                          <div class="access-summary-label">安全等级</div>
                          <a-tag size="small" :color="secretSecurityLevelColor(detail.security_level)">
                            {{ secretSecurityLevelLabel(detail.security_level) }}
                          </a-tag>
                        </div>
                        <div class="access-summary-item">
                          <div class="access-summary-label">访问模式</div>
                          <a-tag
                            size="small"
                            :color="detail.access_policy?.mode === 'open' ? 'orangered' : 'arcoblue'"
                          >
                            {{ accessModeLabel(detail.access_policy?.mode) }}
                          </a-tag>
                        </div>
                        <div class="access-summary-item">
                          <div class="access-summary-label">规则数</div>
                          <strong>{{ accessRules.length }}</strong>
                        </div>
                      </div>

                      <div
                        v-if="detail.access_policy?.mode === 'open'"
                        class="info-banner"
                      >
                        <div class="info-banner-title">开放访问</div>
                        <p class="info-banner-text">
                          同空间任意资源可取明文。适合低敏感调试密钥；上线前建议收紧为白名单。
                        </p>
                      </div>

                      <div v-else-if="accessRules.length" class="access-rule-list">
                        <div
                          v-for="(r, idx) in accessRules"
                          :key="idx"
                          class="access-rule-card"
                        >
                          <div class="access-rule-head">
                            <span class="access-rule-index">{{ idx + 1 }}</span>
                            <a-tag size="small" color="arcoblue">
                              {{ resourceKindLabel(r.resource_kind) }}
                            </a-tag>
                          </div>
                          <p class="access-rule-body">
                            <template v-if="r.names || r.ids">
                              被授权资源：{{ r.names || r.ids }}
                            </template>
                            <span v-else class="is-muted">该类型下任意对象</span>
                          </p>
                        </div>
                      </div>
                      <div v-else class="info-banner">
                        <div class="info-banner-title">白名单暂无规则</div>
                        <p class="info-banner-text">
                          L2 及以上保存前须至少一条规则。点击「配置访问策略」添加。
                        </p>
                      </div>
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane v-if="!isReference" key="rotation" title="密钥轮转">
                <div class="detail-tab-panel">
                  <div class="detail-blocks">
                    <section class="detail-block">
                      <div class="rotation-block-head">
                        <div>
                          <h3 class="detail-block-title">生命周期与责任人</h3>
                          <p class="block-lead">
                            负责人 {{ detail.owner_user || detail.create_by || '-' }}；
                            到期态
                            {{ secretExpiryStateLabel(lifecycleSummary?.expiry_state) }}。
                          </p>
                        </div>
                        <div class="rotation-block-actions">
                          <a-button size="medium" @click="goLifecycleEdit">
                            <template #icon><icon-edit /></template>
                            配置生命周期
                          </a-button>
                        </div>
                      </div>
                    </section>
                    <section class="detail-block">
                      <div class="rotation-block-head">
                        <div>
                          <h3 class="detail-block-title">轮转配置</h3>
                          <p class="block-lead">
                            {{
                              isAutomaticRotation
                                ? '自动轮转由 Schedule 触发 Job，需 Agent 可访问 Rotate API。'
                                : '当前为手动模式；可绑定轮转 Job 与定时调度启用自动换发。'
                            }}
                          </p>
                        </div>
                        <div class="rotation-block-actions">
                          <a-button size="medium" @click="goRotationEdit">
                            <template #icon><icon-edit /></template>
                            配置轮转
                          </a-button>
                          <a-button
                            v-if="isAutomaticRotation"
                            size="medium"
                            status="warning"
                            :loading="disabling"
                            @click="handleDisableRotation"
                          >
                            解除自动轮转
                          </a-button>
                          <a-button
                            v-if="isAutomaticRotation"
                            type="primary"
                            size="medium"
                            :loading="triggering"
                            @click="handleTriggerRotation"
                          >
                            <template #icon><icon-refresh /></template>
                            立即轮转
                          </a-button>
                        </div>
                      </div>
                      <div class="detail-fields">
                        <div class="detail-field">
                          <div class="detail-field-label">模式</div>
                          <div class="detail-field-value">
                            <a-tag
                              size="small"
                              :color="isAutomaticRotation ? 'green' : 'gray'"
                            >
                              {{ rotationModeLabel(detail.rotation_policy?.mode) }}
                            </a-tag>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近状态</div>
                          <div class="detail-field-value">
                            <a-tag
                              v-if="detail.rotation_policy?.last_rotation_status"
                              :color="rotationStatusColor(detail.rotation_policy.last_rotation_status)"
                              size="small"
                            >
                              {{ rotationStatusLabel(detail.rotation_policy.last_rotation_status) }}
                            </a-tag>
                            <span v-else class="is-muted">-</span>
                            <span
                              v-if="detail.rotation_policy?.last_rotation_result"
                              class="is-muted"
                              style="margin-left: 8px"
                            >
                              {{ detail.rotation_policy.last_rotation_result }}
                            </span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近轮转</div>
                          <div class="detail-field-value">
                            {{ formatTime(detail.rotation_policy?.last_rotated_at) }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">删除旧凭证</div>
                          <div class="detail-field-value">
                            {{ detail.rotation_policy?.delete_old_credential ? '是' : '否' }}
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">轮转 Job</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.rotation_policy?.job_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goJob(detail.rotation_policy.job_id)"
                            >
                              {{ rotationJobLabel }}
                            </a>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">定时调度</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.rotation_policy?.schedule_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goSchedule(detail.rotation_policy.schedule_id)"
                            >
                              {{ rotationScheduleLabel }}
                            </a>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                        <div class="detail-field">
                          <div class="detail-field-label">最近 Task</div>
                          <div class="detail-field-value">
                            <a
                              v-if="detail.rotation_policy?.last_rotation_task_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTask(detail.rotation_policy.last_rotation_task_id)"
                            >
                              {{ shortId(detail.rotation_policy.last_rotation_task_id) }}
                            </a>
                            <span v-else class="is-muted">-</span>
                          </div>
                        </div>
                      </div>
                    </section>

                    <section class="detail-block">
                      <div class="rotation-block-head">
                        <h3 class="detail-block-title">触发记录</h3>
                        <div class="rotation-block-actions">
                          <a-select
                            v-if="isAutomaticRotation && rotationScheduleId"
                            v-model="cronRecordStatus"
                            placeholder="状态"
                            allow-clear
                            style="width: 120px"
                            @change="reloadCronRecords"
                          >
                            <a-option
                              v-for="opt in RECORD_STATUS_OPTIONS"
                              :key="opt.value"
                              :value="opt.value"
                            >
                              {{ opt.label }}
                            </a-option>
                          </a-select>
                          <a-button
                            size="medium"
                            :disabled="!rotationScheduleId"
                            @click="reloadCronRecords"
                          >
                            <template #icon><icon-refresh /></template>
                            刷新
                          </a-button>
                        </div>
                      </div>
                      <a-spin v-if="rotationScheduleId" :loading="cronRecordsLoading">
                        <a-table
                          :columns="cronRecordColumns"
                          :data="cronRecords"
                          :pagination="false"
                          row-key="id"
                        >
                          <template #status="{ record }">
                            <a-tag size="small" :color="recordStatusColor(record.status)">
                              {{ recordStatusLabel(record.status) }}
                            </a-tag>
                          </template>
                          <template #source="{ record }">
                            {{ triggerSourceLabel(record.trigger_source) }}
                          </template>
                          <template #time="{ record }">
                            {{ formatScheduleTime(record.triggered_at) }}
                          </template>
                          <template #downstream="{ record }">
                            <a
                              v-if="record.task_id"
                              class="primary-link"
                              href="javascript:;"
                              @click.prevent="goTask(record.task_id)"
                            >
                              任务 {{ shortId(record.task_id) }}
                            </a>
                            <span v-else class="is-muted">-</span>
                          </template>
                          <template #empty>
                            <a-empty description="暂无触发记录" />
                          </template>
                        </a-table>
                        <div
                          v-if="cronRecordPager.total > cronRecordPager.pageSize"
                          class="list-pagination"
                        >
                          <a-pagination
                            :total="cronRecordPager.total"
                            :current="cronRecordPager.current"
                            :page-size="cronRecordPager.pageSize"
                            show-total
                            @change="onCronRecordPageChange"
                          />
                        </div>
                      </a-spin>
                      <a-empty
                        v-else
                        description="未绑定定时调度，配置自动轮转后可查看触发记录"
                      />
                    </section>

                    <section class="detail-block">
                      <h3 class="detail-block-title">轮转事件</h3>
                      <OperationLogPanel
                        :secret-id="String(route.params.id || '')"
                        resource-kind="secret"
                        event-type="secret.rotated"
                        :show-toolbar="true"
                      />
                    </section>
                  </div>
                </div>
              </a-tab-pane>

              <a-tab-pane v-if="!isReference" key="versions" title="版本历史">
                <div class="detail-tab-panel">
                  <section class="detail-block">
                    <div class="version-toolbar">
                      <div class="version-summary">
                        <span>
                          当前
                          <strong>v{{ detail.current_version || '-' }}</strong>
                        </span>
                        <span class="version-summary-sep">·</span>
                        <span>共 {{ versionPager.total || versions.length }} 个版本</span>
                        <template v-if="detail.storage_policy?.max_versions">
                          <span class="version-summary-sep">·</span>
                          <span class="is-muted">
                            最多保留 {{ detail.storage_policy.max_versions }} 个
                          </span>
                        </template>
                      </div>
                      <a-button size="medium" :loading="versionsLoading" @click="reloadVersions">
                        <template #icon><icon-refresh /></template>
                        刷新
                      </a-button>
                    </div>

                    <a-spin :loading="versionsLoading" class="version-table-spin">
                      <div class="list-table-wrap">
                        <a-table
                          v-if="versions.length || versionsLoading"
                          row-key="id"
                          :columns="versionColumns"
                          :data="versions"
                          :pagination="false"
                          :bordered="false"
                        >
                          <template #version="{ record }">
                            <div class="name-cell">
                              <a
                                class="primary-link"
                                href="javascript:;"
                                @click.prevent="goVersionDetail(record)"
                              >
                                v{{ record.version }}
                              </a>
                              <span v-if="record.status === 'current'" class="muted-text">
                                当前使用
                              </span>
                            </div>
                          </template>
                          <template #status="{ record }">
                            <a-tag size="small" :color="secretVersionStatusColor(record.status)">
                              {{ secretVersionStatusLabel(record.status) }}
                            </a-tag>
                          </template>
                          <template #backend_version="{ record }">
                            <span v-if="record.backend_version">#{{ record.backend_version }}</span>
                            <span v-else class="is-muted">-</span>
                          </template>
                          <template #note="{ record }">
                            <span :class="{ 'is-muted': !secretVersionNoteLabel(record.note) }">
                              {{ secretVersionNoteLabel(record.note) || '-' }}
                            </span>
                          </template>
                          <template #create_at="{ record }">
                            {{ formatTime(record.create_at) }}
                          </template>
                          <template #actions="{ record }">
                            <a-space :size="4">
                              <a-button type="text" size="medium" @click="goVersionDetail(record)">
                                <template #icon><icon-eye /></template>
                                详情
                              </a-button>
                              <a-button
                                v-if="record.status !== 'current'"
                                type="text"
                                size="medium"
                                status="warning"
                                :loading="rollbacking === record.version"
                                @click="handleRollback(record)"
                              >
                                <template #icon><icon-history /></template>
                                回滚
                              </a-button>
                              <span v-else class="version-in-use">使用中</span>
                            </a-space>
                          </template>
                        </a-table>
                        <a-empty v-else-if="!versionsLoading" description="暂无版本记录" />
                      </div>
                      <div
                        v-if="versionPager.total > versionPager.pageSize"
                        class="list-pagination"
                      >
                        <a-pagination
                          :total="versionPager.total"
                          :current="versionPager.current"
                          :page-size="versionPager.pageSize"
                          show-total
                          @change="onVersionPageChange"
                        />
                      </div>
                    </a-spin>
                  </section>
                </div>
              </a-tab-pane>

              <a-tab-pane key="events" title="操作记录">
                <div class="detail-tab-panel">
                  <a-alert type="info" show-icon style="margin-bottom: 12px">
                    取密拒绝记为 <code>secret.access_denied</code>，成功拉明文记为
                    <code>secret.resolved</code>（均不含明文）。
                  </a-alert>
                  <OperationLogPanel
                    :secret-id="String(route.params.id || '')"
                    resource-kind="secret"
                    :show-toolbar="true"
                  />
                </div>
              </a-tab-pane>
            </a-tabs>
          </div>
        </div>
      </template>

      <a-empty v-else-if="!loading" description="Secret 不存在或已删除" />
    </a-spin>

    <a-modal
      v-model:visible="migrateStorageVisible"
      :title="`迁仓到${migrateStorageTargetLabel}`"
      :footer="false"
      unmount-on-close
      :width="520"
      @cancel="closeMigrateStorageModal"
    >
      <p class="migrate-storage-lead">
        将把敏感值从「{{ storageEngineLabel(currentStorageEngine) }}」迁到「{{
          migrateStorageTargetLabel
        }}」。策略与名称不变；有值时会生成新版本。
      </p>
      <a-checkbox v-model="migrateDestroySource">
        同时销毁源引擎数据（不可恢复）
      </a-checkbox>
      <p v-if="migrateDestroySource" class="migrate-storage-warn">
        {{ migrateDestroySourceHint }}
      </p>
      <div class="migrate-storage-footer">
        <ModalSubmitFooter
          ok-text="确认迁仓"
          :loading="migratingStorage"
          :disabled="!!migrateStorageBlockReason"
          :block-reason="migrateStorageBlockReason"
          @cancel="closeMigrateStorageModal"
          @ok="submitMigrateStorage"
        />
      </div>
    </a-modal>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message, Modal } from '@arco-design/web-vue'
import { IconLeft, IconEdit, IconRefresh, IconEye, IconHistory } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import FavoriteButton from '@/components/FavoriteButton.vue'
import PermAction from '@/components/PermAction.vue'
import ModalSubmitFooter from '@/components/ModalSubmitFooter.vue'
import OperationLogPanel from '@/components/OperationLogPanel.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import { useSecretDomain, secretRouteNames } from '@/composables/useSecretDomain'
import { useTabAnchor } from '@/composables/useTabAnchor'
import {
  accessModeLabel,
  encryptTypeLabel,
  ensureSecretCatalog,
  isSecretReference,
  isManagedPlatformCiRef,
  resolveSecretKind,
  resourceKindLabel,
  rotationModeLabel,
  rotationStatusColor,
  rotationStatusLabel,
  secretKindLabel,
  secretNeedsRotationReminder,
  secretSecurityLevelColor,
  secretSecurityLevelHint,
  secretSecurityLevelLabel,
  secretShareModeLabel,
  secretStatusBadge,
  secretStatusColor,
  secretStatusLabel,
  secretExpiryStateColor,
  secretExpiryStateLabel,
  secretVersionNoteLabel,
  secretVersionStatusColor,
  secretVersionStatusLabel,
  storageEngineLabel,
  isStorageEngineEnabled,
} from '@/utils/secret'
import {
  RECORD_STATUS_OPTIONS,
  ensureCrontabCatalog,
  formatScheduleTime,
  recordStatusColor,
  recordStatusLabel,
  triggerSourceLabel,
} from '@/utils/crontab'

const route = useRoute()
const router = useRouter()
const { routes } = useSecretDomain()
const { goBack } = useFootprintBack({ name: routes.value.list })
const { activeTab } = useTabAnchor(['basic', 'share', 'access', 'rotation', 'versions', 'events'])

const isReference = computed(() => isSecretReference(detail.value))
const isManagedPlatformCi = computed(() => isManagedPlatformCiRef(detail.value))
const shareNamespaces = computed(() => detail.value?.share_policy?.allowed_namespaces || [])

const loading = ref(false)
const versionsLoading = ref(false)
const rollbacking = ref(null)
const versions = ref([])
const versionPager = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const versionColumns = computed(() => {
  const cols = [
    { title: '版本', slotName: 'version', width: 120 },
    { title: '状态', slotName: 'status', width: 100 },
  ]
  if (currentStorageEngine.value === 'vault') {
    cols.push({ title: 'Vault 版本', slotName: 'backend_version', width: 110, align: 'center' })
  }
  cols.push(
    { title: '操作人', dataIndex: 'create_by', width: 120, ellipsis: true },
    { title: '生成时间', slotName: 'create_at', width: 180 },
    { title: '变更说明', slotName: 'note', ellipsis: true },
    { title: '操作', slotName: 'actions', width: 176, align: 'center' },
  )
  return cols
})
const triggering = ref(false)
const disabling = ref(false)
const migratingDomain = ref(false)
const migratingStorage = ref(false)
const migrateStorageVisible = ref(false)
const migrateDestroySource = ref(false)
const detail = ref(null)
const usageHint = ref('')
const usageSummary = ref([])
const rotationJobName = ref('')
const rotationScheduleName = ref('')
const needsRotationReminder = computed(
  () => !isReference.value && secretNeedsRotationReminder(detail.value),
)

const lifecycleSummary = computed(() => detail.value?.lifecycle_summary || null)
const lifecycleBanner = computed(() => {
  const s = lifecycleSummary.value
  if (!s?.banner_title) return null
  const state = String(s.expiry_state || '')
  const st = String(detail.value?.rotation_policy?.last_rotation_status || '')
  const hint = s.action_hint || ''
  return {
    title: s.banner_title,
    desc: s.banner_desc || '',
    hint,
    state,
    showRotate:
      !isReference.value &&
      (state === 'remind' ||
        state === 'overdue' ||
        st === 'failed' ||
        st === 'incomplete'),
    showLifecycle: hint === 'manual_required' || hint === 'auto_rotation_scheduled' || state === 'none',
    showRotationConfig: hint === 'manual_required' || state === 'none',
  }
})
const lifecycleBannerType = computed(() => {
  const state = String(lifecycleSummary.value?.expiry_state || '')
  const st = String(detail.value?.rotation_policy?.last_rotation_status || '')
  if (st === 'failed' || st === 'incomplete' || state === 'overdue') return 'error'
  if (state === 'remind') return 'warning'
  if (state === 'none') return 'warning'
  return 'info'
})

const secretDomain = computed(() => {
  const raw = String(detail.value?.domain || '').trim().toLowerCase()
  return raw === 'ops' ? 'ops' : 'delivery'
})
const canMigrateToOps = computed(
  () => !!detail.value && !isReference.value && secretDomain.value === 'delivery',
)
const canMigrateToDelivery = computed(
  () => !!detail.value && !isReference.value && secretDomain.value === 'ops',
)
const migrateBlockReason = computed(() => {
  if (isReference.value) return '引用类型密钥不能迁移产品域，请迁移目标密钥'
  return ''
})

const currentStorageEngine = computed(() =>
  String(detail.value?.storage_policy?.engine || 'application').toLowerCase() || 'application',
)
const migrateStorageTarget = computed(() =>
  currentStorageEngine.value === 'vault' ? 'application' : 'vault',
)
const migrateStorageTargetLabel = computed(() =>
  migrateStorageTarget.value === 'vault' ? 'Vault' : '应用内存储',
)
const canMigrateStorage = computed(() => {
  if (!detail.value || isReference.value) return false
  return isStorageEngineEnabled(migrateStorageTarget.value)
})
const migrateStorageBlockReason = computed(() => {
  if (isReference.value) return '引用类型不支持迁仓，请迁仓目标密钥'
  if (!isStorageEngineEnabled(migrateStorageTarget.value)) {
    return migrateStorageTarget.value === 'vault'
      ? '平台未启用 Vault，无法迁仓'
      : '目标引擎不可用'
  }
  return ''
})
const migrateDestroySourceHint = computed(() => {
  if (currentStorageEngine.value === 'vault') {
    return '将删除 Vault 中旧 path 上的敏感数据；平台版本元数据保留。'
  }
  return '将清空本密钥历史版本表中的应用内密文列；目标引擎中的新值不受影响。'
})

const cronRecordsLoading = ref(false)
const cronRecords = ref([])
const cronRecordStatus = ref(undefined)
const cronRecordPager = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
})

const cronRecordColumns = [
  { title: '时间', slotName: 'time', width: 170 },
  { title: '来源', slotName: 'source', width: 80 },
  { title: '状态', slotName: 'status', width: 100 },
  { title: '下游', slotName: 'downstream', width: 160 },
  { title: '说明', dataIndex: 'message', ellipsis: true, tooltip: true },
]

const isAutomaticRotation = computed(
  () => String(detail.value?.rotation_policy?.mode || '').toLowerCase() === 'automatic',
)
const rotationScheduleId = computed(() =>
  String(detail.value?.rotation_policy?.schedule_id || '').trim(),
)

const metadataEntries = computed(() => {
  const map = detail.value?.metadata || {}
  return Object.keys(map)
    .sort()
    .map((key) => ({ key, value: map[key] }))
})

const apiKeySyncSource = computed(() => {
  const meta = detail.value?.metadata || {}
  const labels = detail.value?.secret_label || {}
  const fromApi =
    meta.source === 'api_key_sync' ||
    labels.source === 'api_key_sync' ||
    meta.credential_kind === 'api_key'
  if (!fromApi) return null
  const domain = String(meta.sync_domain || detail.value?.domain || labels.domain || '').trim()
  const isOps = domain === 'ops'
  return {
    tokenId: meta.token_id || '—',
    saId: meta.sa_id || detail.value?.owner_service_account_id || '',
    domainLabel: domain || 'delivery',
    authHint: isOps ? '设施 / 部署配置等运维资源' : 'Job',
  }
})

const accessRules = computed(() => {
  const rules = detail.value?.access_policy?.rules || []
  return rules.map((r) => ({
    resource_kind: r.resource_kind,
    ids: (r.resource_ids || []).join(', '),
    names: (r.resource_names || []).join(', '),
  }))
})

const rotationJobLabel = computed(() => {
  const id = detail.value?.rotation_policy?.job_id
  if (!id) return '-'
  return rotationJobName.value || shortId(id)
})

const rotationScheduleLabel = computed(() => {
  const id = detail.value?.rotation_policy?.schedule_id
  if (!id) return '-'
  return rotationScheduleName.value || shortId(id)
})

const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

const shortId = (id) => {
  const s = String(id || '')
  return s.length > 8 ? `${s.slice(0, 8)}…` : s
}

const goEdit = () => {
  router.push({ name: routes.value.edit, params: { id: route.params.id } })
}
const goRotationEdit = () => {
  router.push({ name: routes.value.rotation, params: { id: route.params.id } })
}
const goLifecycleEdit = () => {
  router.push({ name: routes.value.lifecycle, params: { id: route.params.id } })
}
const goAccessEdit = () => {
  router.push({ name: routes.value.access, params: { id: route.params.id } })
}

const migrateDomain = async (targetDomain) => {
  const id = String(detail.value?.id || route.params.id || '')
  if (!id) return
  migratingDomain.value = true
  try {
    const updated = await API.flow.SecretMigrateDomain(id, {
      target_domain: targetDomain,
      confirm: true,
    })
    detail.value = updated
    Message.success(
      targetDomain === 'ops'
        ? '已迁移为运维部署密钥，可在设施 / 环境 / 部署配置中引用'
        : '已迁移为研发交付密钥，可供 Job / 流水线引用',
    )
    const nextRoutes = secretRouteNames(targetDomain)
    await router.replace({
      name: nextRoutes.detail,
      params: { id },
    })
  } catch (e) {
    Message.error(e?.message || '迁移失败')
  } finally {
    migratingDomain.value = false
  }
}

const confirmMigrateToOps = () => {
  Modal.confirm({
    title: '迁移为部署密钥',
    content:
      '将把本密钥从「研发交付」迁到「运维部署」。名称与密文不变；之后部署/设施可按 ops 域取用，Job 默认不可再取用。确定继续？',
    okText: '确认迁移',
    cancelText: '取消',
    onOk: () => migrateDomain('ops'),
  })
}

const confirmMigrateToDelivery = () => {
  Modal.confirm({
    title: '迁移为交付密钥',
    content:
      '将把本密钥从「运维部署」迁回「研发交付」。名称与密文不变；之后 Job / 流水线可取用，部署默认不可再取用。确定继续？',
    okText: '确认迁移',
    cancelText: '取消',
    onOk: () => migrateDomain('delivery'),
  })
}

const closeMigrateStorageModal = () => {
  migrateStorageVisible.value = false
  migrateDestroySource.value = false
}

const confirmMigrateStorage = () => {
  if (migrateStorageBlockReason.value) {
    Message.warning(migrateStorageBlockReason.value)
    return
  }
  migrateDestroySource.value = false
  migrateStorageVisible.value = true
}

const submitMigrateStorage = async () => {
  const id = String(detail.value?.id || route.params.id || '')
  if (!id || migrateStorageBlockReason.value) return
  migratingStorage.value = true
  try {
    const updated = await API.flow.SecretMigrateStorage(id, {
      target_engine: migrateStorageTarget.value,
      confirm: true,
      destroy_source: !!migrateDestroySource.value,
    })
    detail.value = updated
    Message.success(
      migrateDestroySource.value
        ? `已迁仓到${migrateStorageTargetLabel.value}，并销毁源数据`
        : `已迁仓到${migrateStorageTargetLabel.value}`,
    )
    closeMigrateStorageModal()
  } catch (e) {
    Message.error(e?.message || '迁仓失败')
  } finally {
    migratingStorage.value = false
  }
}

const goLinkedApiKeys = async () => {
  const saId = apiKeySyncSource.value?.saId
  if (!saId) return
  const code = String(detail.value?.namespace || '').trim()
  try {
    const list = await API.mcenter.MyNamespaceList()
    const items = list?.items || list || []
    const hit = (Array.isArray(items) ? items : []).find(
      (n) => n.code === code || n.name === code,
    )
    if (!hit?.id) {
      Message.warning('无法解析项目空间，请从项目凭证中心打开 API Key 列表')
      return
    }
    router.push({
      name: 'ServiceAccountApiKeyList',
      params: { id: String(hit.id), saId: String(saId) },
    })
  } catch {
    Message.error('跳转 API Key 列表失败')
  }
}

const goShareEdit = () => {
  router.push({ name: routes.value.share, params: { id: route.params.id } })
}
const goJob = (id) => router.push({ name: 'JobDetail', params: { id } })
const goSchedule = (id) => router.push({ name: 'CronScheduleDetail', params: { id } })
const goTask = (id) => router.push({ name: 'TaskDetail', params: { id } })

const handleDisableRotation = () => {
  Modal.confirm({
    title: '解除自动轮转？',
    content: '将改为手动模式，清理 Schedule 互链标签，并吊销进行中的轮转 Token。',
    okText: '确认解除',
    onOk: async () => {
      try {
        disabling.value = true
        await API.flow.UpdateSecretRotation(route.params.id, {
          mode: 'manual',
          job_id: '',
          schedule_id: '',
          note: detail.value?.rotation_policy?.note || '',
          delete_old_credential: false,
        })
        Message.success('已解除自动轮转')
        await loadDetail()
      } catch (e) {
        Message.error(e?.message || '操作失败')
      } finally {
        disabling.value = false
      }
    },
  })
}

const handleTriggerRotation = () => {
  Modal.confirm({
    title: '立即触发一轮自动轮转？',
    content:
      '将按绑定的 Schedule 执行轮转 Job，并注入一次性 rotation_token。请确认 Agent 能访问平台 Rotate API。',
    onOk: async () => {
      try {
        triggering.value = true
        const out = await API.flow.TriggerSecretRotation(route.params.id)
        Message.success(out?.record_id ? `已触发，记录 ${out.record_id}` : '已触发轮转')
        activeTab.value = 'rotation'
        await loadDetail()
        await reloadCronRecords()
      } catch (e) {
        Message.error(e?.message || '触发失败')
      } finally {
        triggering.value = false
      }
    },
  })
}

const loadDetail = async () => {
  try {
    loading.value = true
    detail.value = await API.flow.SecretDetail(route.params.id)
    await resolveRotationRefs()
    try {
      const usage = await API.flow.SecretUsage(route.params.id)
      usageHint.value = usage?.hint || ''
      usageSummary.value = usage?.authorized_summary || []
      try {
        const denied = await API.flow.EventList({
          secret_id: route.params.id,
          type: 'secret.access_denied',
          page_number: 1,
          page_size: 1,
          order_by: 'DESC',
        })
        const n = Number(denied?.total || 0)
        if (n > 0) {
          usageHint.value = `${usageHint.value || ''} 近有 ${n} 次取密拒绝（域/白名单），详见「操作记录」。`.trim()
        }
      } catch {
        /* 审计可选 */
      }
    } catch {
      usageHint.value = ''
      usageSummary.value = []
    }
  } catch {
    detail.value = null
    rotationJobName.value = ''
    rotationScheduleName.value = ''
    usageHint.value = ''
    usageSummary.value = []
  } finally {
    loading.value = false
  }
}

const resolveRotationRefs = async () => {
  const jobId = detail.value?.rotation_policy?.job_id
  const scheduleId = detail.value?.rotation_policy?.schedule_id
  rotationJobName.value = ''
  rotationScheduleName.value = ''
  const tasks = []
  if (jobId) {
    tasks.push(
      API.flow
        .JobDetail(jobId)
        .then((j) => {
          rotationJobName.value = j?.display_name || j?.name || ''
        })
        .catch(() => {}),
    )
  }
  if (scheduleId) {
    tasks.push(
      API.flow
        .ScheduleDetail(scheduleId)
        .then((s) => {
          rotationScheduleName.value = s?.name || ''
        })
        .catch(() => {}),
    )
  }
  if (tasks.length) await Promise.all(tasks)
}

const loadVersions = async () => {
  if (!route.params.id) return
  try {
    versionsLoading.value = true
    const res = await API.flow.SecretVersions(route.params.id, {
      page_size: versionPager.pageSize,
      page_number: versionPager.current,
    })
    versions.value = res?.items || []
    versionPager.total = Number(res?.total || 0)
  } catch {
    versions.value = []
    versionPager.total = 0
  } finally {
    versionsLoading.value = false
  }
}

const reloadVersions = () => {
  versionPager.current = 1
  loadVersions()
}

const onVersionPageChange = (page) => {
  versionPager.current = page
  loadVersions()
}

const goVersionDetail = (record) => {
  if (!record?.version) return
  router.push({
    name: routes.value.version,
    params: {
      id: String(route.params.id),
      version: String(record.version),
    },
  })
}

const loadCronRecords = async () => {
  const sid = rotationScheduleId.value
  if (!sid) {
    cronRecords.value = []
    cronRecordPager.total = 0
    return
  }
  try {
    cronRecordsLoading.value = true
    const params = {
      schedule_id: sid,
      page_number: cronRecordPager.current,
      page_size: cronRecordPager.pageSize,
    }
    if (cronRecordStatus.value) params.status = cronRecordStatus.value
    const resp = await API.flow.CronRecordList(params)
    cronRecords.value = resp?.items || []
    cronRecordPager.total = Number(resp?.total || 0)
  } catch {
    cronRecords.value = []
    cronRecordPager.total = 0
  } finally {
    cronRecordsLoading.value = false
  }
}

const reloadCronRecords = () => {
  cronRecordPager.current = 1
  loadCronRecords()
}

const onCronRecordPageChange = (page) => {
  cronRecordPager.current = page
  loadCronRecords()
}

const handleRollback = (record) => {
  Modal.confirm({
    title: `回滚到 v${record.version}？`,
    content: '将以该历史密文生成新的当前版本，不会删除历史记录。',
    okText: '确认回滚',
    onOk: async () => {
      try {
        rollbacking.value = record.version
        await API.flow.RollbackSecretVersion(route.params.id, {
          secret_id: route.params.id,
          version: record.version,
          note: `rollback from v${record.version}`,
        })
        Message.success('回滚成功')
        await loadDetail()
        await loadVersions()
      } finally {
        rollbacking.value = null
      }
    },
  })
}

watch(activeTab, (tab) => {
  if (tab === 'versions') loadVersions()
  if (tab === 'rotation') loadCronRecords()
})

watch(rotationScheduleId, () => {
  if (activeTab.value === 'rotation') reloadCronRecords()
})

onMounted(async () => {
  await Promise.all([ensureSecretCatalog(), ensureCrontabCatalog()])
  await loadDetail()
  if (activeTab.value === 'versions') loadVersions()
  if (activeTab.value === 'rotation') loadCronRecords()
})
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
  min-height: 320px;
}

.rotation-reminder {
  margin-bottom: 12px;
}

.lifecycle-banner-title {
  font-weight: 600;
  margin-bottom: 4px;
}

.lifecycle-banner-desc {
  white-space: pre-line;
  color: var(--color-text-2);
  font-size: 13px;
  line-height: 1.5;
}

.masked-value {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--color-text-3);
  letter-spacing: 1px;
}

.text-muted {
  color: var(--color-text-3);
}

.share-ns-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.is-muted {
  color: var(--color-text-3);
}

.level-hint {
  margin-left: 8px;
  color: var(--color-text-3);
  font-size: 12px;
}

.rotation-block-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.rotation-block-head .detail-block-title {
  margin-bottom: 4px;
}

.rotation-block-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.block-lead {
  margin: 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}

.access-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 14px;
}

.access-summary-item {
  padding: 12px 14px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.access-summary-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: var(--color-text-3);
}

.access-summary-item strong {
  font-size: 16px;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-1);
}

.info-banner {
  padding: 14px 16px;
  border: 1px solid var(--color-border-2);
  background: var(--color-fill-1);
}

.info-banner-title {
  margin-bottom: 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-1);
}

.info-banner-text {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--color-text-2);
}

.access-rule-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.access-rule-card {
  border: 1px solid var(--color-border-2);
  background: var(--color-bg-2);
  padding: 12px 14px;
}

.access-rule-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.access-rule-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  font-size: 12px;
  font-weight: 600;
  background: var(--color-fill-3);
}

.access-rule-body {
  margin: 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-2);
}

.version-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.version-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 4px 0;
  font-size: 13px;
  color: var(--color-text-2);
  line-height: 1.5;
}

.version-summary strong {
  margin: 0 2px;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text-1);
  font-variant-numeric: tabular-nums;
}

.version-summary-sep {
  margin: 0 8px;
  color: var(--color-text-4);
}

.version-table-spin {
  display: block;
  width: 100%;
}

.version-in-use {
  display: inline-block;
  padding: 0 4px;
  font-size: 12px;
  color: rgb(var(--green-6));
}

.primary-link {
  color: rgb(var(--primary-6));
  word-break: break-all;
}

.primary-link:hover {
  color: rgb(var(--primary-5));
}

.list-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.metadata-list,
.rule-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.metadata-row,
.rule-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
  padding: 6px 10px;
  background: var(--color-fill-1);
  border: 1px solid var(--color-border-2);
  font-size: 12px;
  line-height: 1.5;
}

.metadata-row {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.metadata-key {
  flex: 0 0 auto;
  color: var(--color-text-2);
  background: transparent;
}

.metadata-eq {
  flex: 0 0 auto;
  color: var(--color-text-4);
}

.metadata-value {
  flex: 1;
  min-width: 0;
  color: var(--color-text-1);
  word-break: break-all;
  white-space: pre-wrap;
}

@media (max-width: 768px) {
  :deep(.detail-fields) {
    grid-template-columns: 1fr;
  }

  .rotation-block-head,
  .version-toolbar {
    flex-direction: column;
    align-items: flex-start;
  }

  .access-summary {
    grid-template-columns: 1fr;
  }
}

.migrate-storage-lead {
  margin: 0 0 16px;
  color: var(--color-text-2);
  line-height: 1.6;
}

.migrate-storage-warn {
  margin: 8px 0 0;
  padding: 8px 10px;
  font-size: 13px;
  line-height: 1.5;
  color: rgb(var(--orange-6));
  background: rgba(var(--orange-6), 0.08);
}

.migrate-storage-footer {
  margin-top: 20px;
}
</style>

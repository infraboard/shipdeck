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
              <h1 class="detail-hero-title">{{ heroTitle }}</h1>
              <a-tag :color="detail.reviewed_at ? 'green' : 'orangered'" size="medium">
                {{ detail.reviewed_at ? '已审阅' : '待审阅' }}
              </a-tag>
            </div>
            <p class="detail-hero-desc">{{ heroMeta }}</p>
          </div>
          <div class="detail-hero-actions">
            <a-button v-if="!detail.reviewed_at" type="primary" :loading="reviewing" @click="submitReview">
              确认审阅
            </a-button>
          </div>
        </section>

        <div class="detail-body">
          <div class="detail-blocks">
            <section class="detail-block">
              <h3 class="detail-block-title">紧急上线原因</h3>
              <p class="breakglass-reason-text">{{ breakglassReasonText(detail) }}</p>
            </section>

            <section class="detail-block">
              <h3 class="detail-block-title">操作上下文</h3>
              <div class="detail-fields">
                  <div class="detail-field">
                    <div class="detail-field-label">发生时间</div>
                    <div class="detail-field-value">{{ formatBreakglassTime(detail.time) }}</div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">操作人</div>
                    <div class="detail-field-value">{{ detail.operator || '-' }}</div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">部署单元</div>
                    <div class="detail-field-value">
                      <router-link
                        v-if="detail.deploy_unit_id"
                        class="primary-link"
                        :to="{ name: 'DeployUnitDetail', params: { id: detail.deploy_unit_id } }"
                      >
                        {{ breakglassDisplayName(detail.deploy_unit_name) }}
                      </router-link>
                      <span v-else class="is-muted">-</span>
                    </div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">环境</div>
                    <div class="detail-field-value">
                      <router-link
                        v-if="detail.environment_id"
                        class="primary-link"
                        :to="{ name: 'EnvDetail', params: { id: detail.environment_id } }"
                      >
                        {{ breakglassDisplayName(detail.environment_name) }}
                      </router-link>
                      <span v-else class="is-muted">-</span>
                    </div>
                  </div>
                  <div v-if="detail.strategy" class="detail-field">
                    <div class="detail-field-label">部署策略</div>
                    <div class="detail-field-value">{{ detail.strategy }}</div>
                  </div>
                  <div v-if="detail.namespace" class="detail-field">
                    <div class="detail-field-label">业务空间</div>
                    <div class="detail-field-value">{{ detail.namespace }}</div>
                  </div>
                  <div class="detail-field is-full">
                    <div class="detail-field-label">记录 ID</div>
                    <div class="detail-field-value is-muted">{{ detail.id }}</div>
                  </div>
                </div>
            </section>

            <section v-if="detail.reviewed_at" class="detail-block">
              <h3 class="detail-block-title">审阅结果</h3>
              <div class="detail-fields">
                  <div class="detail-field">
                    <div class="detail-field-label">审阅人</div>
                    <div class="detail-field-value">{{ detail.reviewed_by || '-' }}</div>
                  </div>
                  <div class="detail-field">
                    <div class="detail-field-label">审阅时间</div>
                    <div class="detail-field-value">{{ formatBreakglassTime(detail.reviewed_at) }}</div>
                  </div>
                  <div v-if="detail.review_note" class="detail-field is-full">
                    <div class="detail-field-label">审阅备注</div>
                    <div class="detail-field-value">{{ detail.review_note }}</div>
                  </div>
                </div>
            </section>

            <section v-else class="detail-block">
              <h3 class="detail-block-title">审阅备注</h3>
              <p class="detail-block-hint">可选填写审阅结论或后续跟进事项，确认后记录将标记为已审阅。</p>
              <a-textarea
                v-model="reviewNote"
                placeholder="记录审阅结论、后续跟进事项等"
                :auto-size="{ minRows: 4, maxRows: 8 }"
                allow-clear
              />
            </section>
          </div>
        </div>
      </template>
      <a-empty v-else-if="!loading" description="破窗审计记录不存在或已删除" />
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  breakglassDisplayName,
  breakglassReasonText,
  formatBreakglassTime,
} from '@/utils/deployControl'

const route = useRoute()
const { goBack } = useFootprintBack({ name: 'DeployControl', query: { tab: 'breakglass' } })

const loading = ref(false)
const reviewing = ref(false)
const detail = ref(null)
const reviewNote = ref('')

const heroTitle = computed(() => {
  if (!detail.value) return '破窗审计'
  const unit = breakglassDisplayName(detail.value.deploy_unit_name)
  return unit !== '—' ? unit : '紧急上线记录'
})

const heroMeta = computed(() => {
  if (!detail.value) return ''
  const parts = [
    formatBreakglassTime(detail.value.time),
    detail.value.operator ? `操作人 ${detail.value.operator}` : '',
    detail.value.environment_name || '',
  ].filter(Boolean)
  return parts.join(' · ')
})

const loadDetail = async () => {
  const id = String(route.params.id || '').trim()
  if (!id) return
  loading.value = true
  try {
    detail.value = await API.mdeploy.BreakglassEventDetail(id)
    reviewNote.value = detail.value?.review_note || ''
  } catch (e) {
    detail.value = null
    Message.error(e?.message || '加载破窗审计失败')
  } finally {
    loading.value = false
  }
}

const submitReview = async () => {
  if (!detail.value?.id || detail.value.reviewed_at) return
  reviewing.value = true
  try {
    detail.value = await API.mdeploy.ReviewBreakglassEvent(detail.value.id, {
      note: reviewNote.value?.trim() || undefined,
    })
    Message.success('已审阅')
  } catch (e) {
    Message.error(e?.message || '审阅失败')
  } finally {
    reviewing.value = false
  }
}

onMounted(loadDetail)
</script>

<style scoped>
.detail-spin {
  display: block;
  width: 100%;
}
.breakglass-reason-text {
  margin: 0;
  font-size: 15px;
  line-height: 1.65;
  color: var(--color-text-1);
  white-space: pre-wrap;
  word-break: break-word;
}
.detail-block-hint {
  margin: 0 0 10px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--color-text-3);
}
.is-muted {
  color: var(--color-text-3);
}
</style>

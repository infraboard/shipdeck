<template>
  <div class="detail-hero-page page-container">
    <a-spin :loading="loading || submitting" class="form-spin">
      <section class="detail-hero">
        <a-button type="text" class="detail-hero-back" aria-label="返回" @click="goBack">
          <template #icon><icon-left /></template>
        </a-button>
        <div class="detail-hero-main">
          <div class="detail-hero-title-row">
            <h1 class="detail-hero-title">染色策略</h1>
            <a-tag color="orangered" size="medium">编辑</a-tag>
          </div>
          <p class="detail-hero-desc">
            {{ heroDesc }}
          </p>
        </div>
        <div class="detail-hero-actions">
          <a-button @click="goBack">取消</a-button>
          <PermAction
            code="mdeploy.release:write"
            :disabled="!!submitBlockReason"
            :block-reason="submitBlockReason"
          >
            <template #default="{ disabled }">
              <a-button type="primary" :disabled="disabled" :loading="submitting" @click="handleSubmit">
                保存
              </a-button>
            </template>
          </PermAction>
        </div>
      </section>

      <div class="detail-body">
        <div class="form-card page-panel">
          <a-form layout="vertical" class="deploy-unit-form">
            <div class="form-grid">
              <a-form-item label="染色策略" class="is-full" required>
                <a-select v-model="strategy" placeholder="选择哪些请求进入这次全链路" allow-clear>
                  <a-option
                    v-for="opt in DYE_STRATEGY_OPTIONS"
                    :key="opt.value"
                    :value="opt.value"
                    :label="opt.label"
                    :disabled="opt.disabled"
                  />
                </a-select>
                <template #extra>{{ selectedDescription }}</template>
              </a-form-item>

              <template v-if="strategy === 'user_id'">
                <a-form-item label="身份来源" class="is-full" required>
                  <div class="identity-grid">
                    <a-select v-model="admitFrom" placeholder="身份来源">
                      <a-option
                        v-for="opt in DYE_IDENTITY_OPTIONS"
                        :key="opt.value"
                        :value="opt.value"
                        :label="opt.label"
                      />
                    </a-select>
                    <a-input
                      v-if="admitFrom === 'header'"
                      v-model="admitHeader"
                      placeholder="请求头名，默认 X-Gray-Uid"
                    />
                    <a-input
                      v-else
                      v-model="admitClaim"
                      placeholder="JWT claim，默认 sub"
                    />
                  </div>
                </a-form-item>
                <a-form-item v-if="admitFrom !== 'header'" label="验签密钥" class="is-full">
                  <a-input-password
                    v-model="admitSecret"
                    :placeholder="secretPlaceholder"
                  />
                  <template #extra>密钥只在保存和下发时使用，详情里不会再显示。没有密钥时不能写入入口。</template>
                </a-form-item>
                <a-form-item label="用户 Id" class="is-full" required>
                  <a-textarea
                    v-model="admitUids"
                    :auto-size="{ minRows: 4, maxRows: 10 }"
                    placeholder="一行一个，最多 200 人"
                  />
                </a-form-item>
              </template>
            </div>
            <p v-if="submitBlockReason" class="form-block-reason">{{ submitBlockReason }}</p>
          </a-form>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { IconLeft } from '@arco-design/web-vue/es/icon'
import API from '@/api'
import PermAction from '@/components/PermAction.vue'
import { useFootprintBack } from '@/composables/useFootprintBack'
import {
  DYE_IDENTITY_OPTIONS,
  DYE_STRATEGY_OPTIONS,
  ensureReleaseProgramCatalog,
} from '@/utils/releaseProgram'

const route = useRoute()
const router = useRouter()
const programId = computed(() => String(route.params.id || ''))
const { goBack } = useFootprintBack({
  name: 'ReleaseProgramDetail',
  params: { id: route.params.id },
})

const loading = ref(false)
const submitting = ref(false)
const programName = ref('')
const running = ref(false)
const secretSet = ref(false)

const strategy = ref('')
const admitFrom = ref('bearer_jwt')
const admitClaim = ref('sub')
const admitHeader = ref('X-Gray-Uid')
const admitSecret = ref('')
const admitUids = ref('')

const heroDesc = computed(() => {
  const name = programName.value || '这次全链路'
  return `${name}。保存只写入这次发布，回到工作台点「写入入口」才会改网关。`
})

const selectedStrategy = computed(() => (
  DYE_STRATEGY_OPTIONS.find((item) => item.value === strategy.value) || null
))

const selectedDescription = computed(() => {
  if (!strategy.value) return '还没有选择。未选择时，写入入口不可用，也不会给所有请求盖标。'
  return selectedStrategy.value?.description || ''
})

const secretPlaceholder = computed(() => (
  secretSet.value ? '已配置验签密钥，留空则保持' : 'JWT 验签密钥'
))

function parseUids() {
  return admitUids.value.split(/[\n,]/).map((item) => item.trim()).filter(Boolean)
}

const submitBlockReason = computed(() => {
  if (loading.value) return ''
  if (!running.value) return '全链路已结束，不能再改准入'
  if (!strategy.value) return '请选择染色策略'
  if (selectedStrategy.value?.disabled) return '这个策略尚未开放'
  if (strategy.value === 'user_id') {
    const count = parseUids().length
    if (!count) return '请至少填写一名用户'
    if (count > 200) return '用户名单不能超过 200 人'
  }
  return ''
})

function fillFromPolicy(policy) {
  secretSet.value = !!policy?.identity?.jwt_secret_set
  admitSecret.value = ''
  const identity = policy?.identity || {}
  admitFrom.value = identity.from || 'bearer_jwt'
  admitClaim.value = identity.claim || 'sub'
  admitHeader.value = identity.header || 'X-Gray-Uid'
  if (!policy?.mode) {
    const legacy = (policy?.rules || []).find((item) => item.type === 'user_id' || item.type === 'user_whitelist')
    strategy.value = legacy ? 'user_id' : ''
  } else if (policy.mode === 'none' || policy.mode === 'all') {
    strategy.value = policy.mode
  } else {
    const rule = (policy.rules || [])[0]
    strategy.value = rule?.type === 'user_whitelist' ? 'user_id' : (rule?.type || '')
  }
  const rule = (policy?.rules || []).find((item) => item.type === 'user_id' || item.type === 'user_whitelist')
  const uids = rule?.config?.uids || []
  const accounts = rule?.config?.accounts || []
  admitUids.value = [...uids, ...accounts].join('\n')
}

function buildPolicy() {
  if (strategy.value === 'none') return { mode: 'none' }
  if (strategy.value === 'all') return { mode: 'all' }
  const identity = { from: admitFrom.value }
  if (admitFrom.value === 'header') {
    identity.header = admitHeader.value.trim() || 'X-Gray-Uid'
  } else {
    identity.claim = admitClaim.value.trim() || 'sub'
    if (admitSecret.value.trim()) identity.jwt_secret = admitSecret.value.trim()
  }
  return {
    mode: 'match',
    combine: 'any',
    identity,
    rules: [{ type: 'user_id', config: { uids: parseUids() } }],
  }
}

const loadDetail = async () => {
  loading.value = true
  try {
    const data = await API.mdeploy.ReleaseProgramDetail(programId.value)
    programName.value = data?.name || ''
    running.value = data?.status === 'running'
    fillFromPolicy(data?.dye_policy)
  } catch (e) {
    running.value = false
    Message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (submitBlockReason.value) return
  submitting.value = true
  try {
    await API.mdeploy.ReleaseProgramUpdateDyePolicy(programId.value, { policy: buildPolicy() })
    Message.success('策略已保存。回到工作台点「写入入口」后才会改网关')
    router.push({ name: 'ReleaseProgramDetail', params: { id: programId.value } })
  } catch (e) {
    Message.error(e?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await ensureReleaseProgramCatalog()
  await loadDetail()
})
</script>

<style scoped>
.form-spin {
  display: block;
  width: 100%;
}

.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0 16px;
}

.form-grid :deep(.is-full),
.form-grid .is-full {
  grid-column: 1 / -1;
}

.identity-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 8px;
  width: 100%;
}

.form-block-reason {
  margin: 0;
  color: rgb(var(--orange-6));
  font-size: 13px;
  line-height: 1.5;
}

@media (max-width: 900px) {
  .form-grid,
  .identity-grid {
    grid-template-columns: 1fr;
  }
}
</style>

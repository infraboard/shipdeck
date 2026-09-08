import { computed, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { useRouter } from 'vue-router'
import {
  fetchPlatformCiStatus,
  platformCiMissingNames,
  provisionPlatformCiCredentialRefs,
} from '@/utils/secret'
import { hasPerm } from '@/utils/perm'
import { SYSTEM_NS_CODE } from '@/utils/namespace'
import token from '@/stores/token'

/**
 * Run / 模板详情：缺平台 CI 凭据时引导开通。
 * @param {object} [opts]
 * @param {import('vue').Ref|import('vue').ComputedRef} [opts.enabled] 是否检查（如非 system ns）
 * @param {string} [opts.domain]
 */
export function usePlatformCiCredentialGuide(opts = {}) {
  const router = useRouter()
  const domain = opts.domain || 'delivery'
  const status = ref(null)
  const loading = ref(false)
  const provisioning = ref(false)

  const currentNs = computed(() =>
    String(token.value?.namespace_name || '').trim(),
  )
  const isSystemNs = computed(() => currentNs.value === SYSTEM_NS_CODE)

  const missing = computed(() => platformCiMissingNames(status.value))
  const needsGuide = computed(() => {
    if (isSystemNs.value) return false
    if (opts.enabled && typeof opts.enabled === 'object' && 'value' in opts.enabled) {
      if (!opts.enabled.value) return false
    }
    return missing.value.length > 0
  })
  const canProvision = computed(() => hasPerm('flow.secret:provision_platform_ci'))
  const guideText = computed(() => {
    if (!needsGuide.value) return ''
    const names = missing.value.join('、')
    if (canProvision.value) {
      return `本空间尚未开通平台 CI 凭据（${names}）。运行依赖这些引用时请先开通，否则平台 Runner / 相关步骤可能失败。`
    }
    return `本空间缺少平台 CI 凭据（${names}）。请联系空间管理员开通，或前往凭证管理处理。`
  })

  const refresh = async () => {
    if (isSystemNs.value) {
      status.value = null
      return
    }
    if (opts.enabled && typeof opts.enabled === 'object' && 'value' in opts.enabled) {
      if (!opts.enabled.value) {
        status.value = null
        return
      }
    }
    loading.value = true
    try {
      status.value = await fetchPlatformCiStatus({
        domain: typeof domain === 'string' ? domain : 'delivery',
      })
    } catch (e) {
      status.value = null
      Message.warning(e?.message || '无法检查平台 CI 凭据')
    } finally {
      loading.value = false
    }
  }

  const goSecrets = () => {
    router.push({ name: 'SecretList' })
  }

  const provision = async () => {
    if (!canProvision.value || provisioning.value) return
    provisioning.value = true
    try {
      const result = await provisionPlatformCiCredentialRefs({
        domain: typeof domain === 'string' ? domain : 'delivery',
      })
      const parts = []
      if (result.created?.length) parts.push(`已创建 ${result.created.join('、')}`)
      if (result.upgraded?.length) parts.push(`已托管化 ${result.upgraded.join('、')}`)
      if (result.skipped?.length) parts.push(`跳过 ${result.skipped.join('；')}`)
      if (result.missing?.length) {
        parts.push(`仍缺目标：${result.missing.join('、')}（请先在系统空间 Share）`)
      }
      if (result.failed?.length) {
        parts.push(
          `失败：${result.failed.map((f) => `${f.name}（${f.message}）`).join('；')}`,
        )
      }
      if (result.failed?.length || result.missing?.length) {
        Message.warning({ content: parts.join('。') || '开通未完全成功', duration: 8000 })
      } else {
        Message.success({ content: parts.join('。') || '开通完成', duration: 6000 })
      }
      await refresh()
    } catch (e) {
      Message.error(e?.message || '开通失败')
    } finally {
      provisioning.value = false
    }
  }

  // reactive 包装以便模板中嵌套 ref 自动解包
  return reactive({
    status,
    loading,
    provisioning,
    missing,
    needsGuide,
    canProvision,
    guideText,
    refresh,
    goSecrets,
    provision,
  })
}

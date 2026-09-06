/**
 * 解析 PipelineTask 触发来源的可导航链接（基于 trigger_ref_id / labels）。
 * @returns {{ routeName: string, params?: object, query?: object, label: string } | null}
 */
export function resolvePipelineTriggerLink(task) {
  if (!task) return null
  const source = String(task.trigger_source || '').toLowerCase()
  const labels = task.labels || {}
  const refId = String(task.trigger_ref_id || '').trim()

  if (source === 'cron') {
    const scheduleId = refId || String(labels.cron_schedule_id || '').trim()
    if (scheduleId) {
      return {
        routeName: 'CronScheduleDetail',
        params: { id: scheduleId },
        query: labels.cron_record_id ? { tab: 'records' } : undefined,
        label: labels.cron_schedule_name || '定时任务',
      }
    }
    // 无 schedule_id 时回落到策略详情（定时·策略）
    const policyId = String(labels.trigger_policy_id || '').trim()
    if (policyId) {
      return {
        routeName: 'TriggerPolicyDetail',
        params: { id: policyId },
        label: '定时·策略',
      }
    }
    return null
  }

  if (source === 'deploy') {
    const deployId = refId || String(labels.service_deploy_id || '').trim()
    if (!deployId) return null
    return {
      routeName: 'ServiceDeployDetail',
      params: { id: deployId },
      label: '服务部署',
    }
  }

  if (source === 'blueprint') {
    const blueprintId =
      refId || String(task.ref_blueprint_id || labels.blueprint_id || '').trim()
    if (!blueprintId) return null
    return {
      routeName: null,
      label: `蓝图 ${blueprintId.slice(0, 8)}…`,
      disabled: true,
      hint: '蓝图详情页尚未接入',
    }
  }

  if (source === 'webhook' || source === 'manual') {
    const recordId = refId || String(labels.trigger_record_id || '').trim()
    const policyId = String(labels.trigger_policy_id || '').trim()
    if (policyId) {
      return {
        routeName: 'TriggerPolicyDetail',
        params: { id: policyId },
        query: recordId ? { tab: 'records' } : undefined,
        label: source === 'manual' ? '手动触发' : 'Webhook 触发',
      }
    }
    if (!recordId) return null
    return {
      routeName: null,
      label: source === 'manual' ? '手动触发' : 'Webhook 触发',
      disabled: true,
      hint: `触发记录 ${recordId.slice(0, 8)}…`,
    }
  }

  return null
}

export function triggerLinkLabel(task, triggerMap = {}) {
  const source = String(task?.trigger_source || '').toLowerCase()
  const base = triggerMap[source] || task?.trigger_source || '-'
  const link = resolvePipelineTriggerLink(task)
  if (link?.label && source !== 'manual' && source !== 'api') {
    return `${base} · ${link.label}`
  }
  return base
}

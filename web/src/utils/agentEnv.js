import API from '@/api'
import { agentStatusLabel as catalogStatusLabel, agentStatusTagColor } from '@/utils/agent'

export function agentEnvLabel(agent) {
  return String(agent?.label?.env || agent?.label?.env_name || '').trim()
}

export function isAgentOnline(agent) {
  return String(agent?.status || '').toUpperCase() === 'ONLINE'
}

export function agentStatusLabel(status) {
  return catalogStatusLabel(status)
}

export function agentStatusColor(status) {
  return agentStatusTagColor(status)
}

export async function fetchAgentList(pageSize = 500) {
  const resp = await API.flow.AgentList({ page_size: pageSize, page_number: 1 })
  return resp?.items || []
}

export function groupAgentsByEnv(agents) {
  const groups = new Map()
  const noEnvAgents = []

  for (const agent of agents || []) {
    const env = agentEnvLabel(agent)
    if (!env) {
      noEnvAgents.push(agent)
      continue
    }
    if (!groups.has(env)) {
      groups.set(env, { env, agents: [] })
    }
    groups.get(env).agents.push(agent)
  }

  const list = [...groups.values()].map((group) => {
    const onlineCount = group.agents.filter(isAgentOnline).length
    return {
      env: group.env,
      agents: group.agents,
      onlineCount,
      total: group.agents.length,
      hasOnline: onlineCount > 0,
    }
  })

  list.sort((a, b) => {
    if (a.hasOnline !== b.hasOnline) return a.hasOnline ? -1 : 1
    return a.env.localeCompare(b.env, 'zh-CN')
  })

  return { groups: list, noEnvAgents }
}

export function filterAgentGroups(groups, { keyword = '', status = 'all' } = {}) {
  const kw = String(keyword || '').trim().toLowerCase()

  return groups
    .map((group) => {
      let agents = group.agents.filter((agent) => {
        if (status === 'online') return isAgentOnline(agent)
        if (status === 'offline') return !isAgentOnline(agent)
        return true
      })

      if (kw) {
        const envMatch = group.env.toLowerCase().includes(kw)
        if (!envMatch) {
          agents = agents.filter(
            (agent) =>
              String(agent.name || '').toLowerCase().includes(kw) ||
              String(agent.description || '').toLowerCase().includes(kw),
          )
        }
      }

      if (!agents.length) return null

      const onlineCount = agents.filter(isAgentOnline).length
      return {
        env: group.env,
        agents,
        onlineCount,
        total: agents.length,
        hasOnline: onlineCount > 0,
      }
    })
    .filter(Boolean)
}

export function buildAgentEnvOptions(agents) {
  const options = []
  const seen = new Set()

  for (const agent of agents || []) {
    const env = agentEnvLabel(agent)
    if (!env || seen.has(env)) continue
    seen.add(env)
    const online = isAgentOnline(agent)
    options.push({
      value: env,
      label: `${env}${agent.name ? ` · ${agent.name}` : ''}${online ? '' : '（离线）'}`,
      disabled: !online,
    })
  }

  return options
}

export function envHasOnlineAgent(agents, envName) {
  const env = String(envName || '').trim()
  if (!env) return false
  return (agents || []).some((agent) => agentEnvLabel(agent) === env && isAgentOnline(agent))
}

import client from './client'

const IO = '/api/devops-server/v1/instance_ops'

const INSTANCE_OPS_API = {
  InstanceOpsCatalog: () => client.get(`${IO}/catalog`),
  ListUnitOpsActions: (deployUnitId) => client.get(`${IO}/unit/${deployUnitId}/actions`),
  ListInstanceOpsActions: (instanceId) => client.get(`${IO}/instance/${instanceId}/actions`),
  ExecuteUnitOp: (deployUnitId, action, extra = {}, opts = {}) =>
    client.post(
      `${IO}/unit/${deployUnitId}/execute`,
      { action, ...extra },
      { skipErrorMessage: !!opts.skipErrorMessage },
    ),
  ExecuteInstanceOp: (instanceId, action, opts = {}) =>
    client.post(
      `${IO}/instance/${instanceId}/execute`,
      { action },
      { skipErrorMessage: !!opts.skipErrorMessage },
    ),
}

export function instanceOpsWsUrl(instanceId, channel) {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${proto}//${window.location.host}/ws/devops-server/v1/instance_ops/instance/${instanceId}/${channel}`
}

export default INSTANCE_OPS_API

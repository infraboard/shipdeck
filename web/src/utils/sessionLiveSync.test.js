import { describe, expect, it } from 'vitest'
import { sessionNeedsLiveSync, unitReplicasSettled } from '@/utils/sessionLiveSync'

describe('sessionLiveSync helpers', () => {
  it('unitReplicasSettled compares ready vs desired', () => {
    expect(unitReplicasSettled({ ready_replicas: 3, desired_replicas: 3 })).toBe(true)
    expect(unitReplicasSettled({ ready_replicas: 3, desired_replicas: 1 })).toBe(false)
    expect(unitReplicasSettled({ ready_replicas: 0, desired_replicas: 0 })).toBe(true)
  })

  it('needs live sync for unsettled blue-green units', () => {
    expect(
      sessionNeedsLiveSync({
        session: { id: 's1', status: 'awaiting_user', session_type: 'blue_green' },
        deployRows: [],
        laneUnits: [{ ready_replicas: 3, desired_replicas: 1 }],
      }),
    ).toBe(true)
  })

  it('needs live sync for unsettled units on any session type', () => {
    expect(
      sessionNeedsLiveSync({
        session: { id: 's1', status: 'awaiting_user', session_type: 'direct' },
        deployRows: [{ id: 'd1', status: 'success' }],
        laneUnits: [{ ready_replicas: 1, desired_replicas: 2 }],
      }),
    ).toBe(true)
  })

  it('needs live sync for running deploys', () => {
    expect(
      sessionNeedsLiveSync({
        session: { id: 's1', status: 'open', session_type: 'direct' },
        deployRows: [{ id: 'd1', status: 'running', pipeline_task_id: 't1' }],
        laneUnits: [],
      }),
    ).toBe(true)
  })

  it('idle settled session does not need sync', () => {
    expect(
      sessionNeedsLiveSync({
        session: { id: 's1', status: 'awaiting_user', session_type: 'blue_green' },
        deployRows: [{ id: 'd1', status: 'success' }],
        laneUnits: [
          { ready_replicas: 2, desired_replicas: 2 },
          { ready_replicas: 1, desired_replicas: 1 },
        ],
      }),
    ).toBe(false)
  })
})

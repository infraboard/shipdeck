package presence

const luaPut = `
local session = KEYS[1]
local agent_id = ARGV[1]
local lease = tonumber(ARGV[2])
local ns = ARGV[3]
local node_id = ARGV[4]
local env = ARGV[5]
local max_running = ARGV[6]
local features = ARGV[7]
local proto_ver = ARGV[8]
local draining = ARGV[9]
local connected_at = ARGV[10]
local advertise = ARGV[11]
local enabled = ARGV[12]

local old_ns = redis.call('HGET', session, 'namespace')
local old_env = redis.call('HGET', session, 'env')
if old_ns and old_env and old_ns ~= '' and old_env ~= '' then
  if old_ns ~= ns or old_env ~= env or enabled ~= '1' then
    redis.call('SREM', 'agent:idx:'..old_ns..':'..old_env, agent_id)
  end
end

local epoch = redis.call('HINCRBY', session, 'epoch', 1)
redis.call('HSET', session,
  'namespace', ns,
  'node_id', node_id,
  'env', env,
  'max_running', max_running,
  'features', features,
  'proto_ver', proto_ver,
  'draining', draining,
  'connected_at', connected_at,
  'lease_sec', ARGV[2],
  'advertise', advertise
)
redis.call('EXPIRE', session, lease)
if enabled == '1' and ns ~= '' and env ~= '' then
  redis.call('SADD', 'agent:idx:'..ns..':'..env, agent_id)
end
return epoch
`

const luaTouch = `
local session = KEYS[1]
if redis.call('EXISTS', session) == 0 then
  return 0
end
local epoch = redis.call('HGET', session, 'epoch')
if epoch ~= ARGV[1] then
  return -1
end
redis.call('EXPIRE', session, tonumber(ARGV[2]))
return 1
`

const luaDel = `
local session = KEYS[1]
local agent_id = ARGV[1]
local expect = ARGV[2]
local epoch = redis.call('HGET', session, 'epoch')
if not epoch then
  return 0
end
if epoch ~= expect then
  return 0
end
local ns = redis.call('HGET', session, 'namespace')
local env = redis.call('HGET', session, 'env')
redis.call('DEL', session)
if ns and env and ns ~= '' and env ~= '' then
  redis.call('SREM', 'agent:idx:'..ns..':'..env, agent_id)
end
return 1
`

const luaProjectIndex = `
local session = KEYS[1]
local agent_id = ARGV[1]
local ns = ARGV[2]
local env = ARGV[3]
local enabled = ARGV[4]
local max_running = ARGV[5]

if redis.call('EXISTS', session) == 0 then
  return 0
end
local old_ns = redis.call('HGET', session, 'namespace')
local old_env = redis.call('HGET', session, 'env')
if old_ns and old_env and old_ns ~= '' and old_env ~= '' then
  redis.call('SREM', 'agent:idx:'..old_ns..':'..old_env, agent_id)
end
if ns ~= '' then
  redis.call('HSET', session, 'namespace', ns)
end
if env ~= '' then
  redis.call('HSET', session, 'env', env)
end
if max_running ~= '' then
  redis.call('HSET', session, 'max_running', max_running)
end
local use_ns = redis.call('HGET', session, 'namespace')
local use_env = redis.call('HGET', session, 'env')
if enabled == '1' and use_ns and use_env and use_ns ~= '' and use_env ~= '' then
  redis.call('SADD', 'agent:idx:'..use_ns..':'..use_env, agent_id)
  return 1
end
return 0
`

const luaTryIncr = `
local session = KEYS[1]
local running = KEYS[2]
if redis.call('EXISTS', session) == 0 then
  return {0, 0}
end
if redis.call('HGET', session, 'draining') == '1' then
  return {-2, 0}
end
local max = tonumber(redis.call('HGET', session, 'max_running'))
if max == nil then
  max = 1
end
local n = tonumber(redis.call('GET', running))
if n == nil then
  n = 0
end
if max ~= 0 and n >= max then
  return {-1, n}
end
n = redis.call('INCR', running)
return {1, n}
`

const luaDecr = `
local running = KEYS[1]
if redis.call('EXISTS', running) == 0 then
  return 0
end
local n = redis.call('DECR', running)
if n < 0 then
  redis.call('SET', running, 0)
  return 0
end
return n
`

const luaSetDraining = `
local session = KEYS[1]
if redis.call('EXISTS', session) == 0 then
  return 0
end
redis.call('HSET', session, 'draining', ARGV[1])
return 1
`

const luaRepairOccupancy = `
local running = KEYS[1]
local n = tonumber(ARGV[1])
if n == nil or n < 0 then
  n = 0
end
redis.call('SET', running, n)
return n
`

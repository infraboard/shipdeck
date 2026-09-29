local core = require("apisix.core")
local jwt = require("resty.jwt")
local lrucache = require("resty.lrucache")

-- 身份缓存在网关 worker 进程内。token 换成 uid 之后很少变，后续请求只查这份缓存。
-- 这里不做用户系统的远程调用；缓存未命中时也只在本地验签并读取 JWT claim。
local IDENTITY_SLOTS = 4096
local IDENTITY_TTL = 300
local NEGATIVE_TTL = 15
local CACHE_HEADER = "x-shipdeck-dye-cache"
local CACHE_KEY_HEADER = "x-shipdeck-dye-cache-key"
local identity_cache = lrucache.new(IDENTITY_SLOTS)
local rule_sets = setmetatable({}, { __mode = "k" })

local plugin_name = "shipdeck-dye"

local schema = {
    type = "object",
    properties = {
        tag_header = {type = "string", default = "x-release-tag", minLength = 1},
        tag_value = {type = "string", minLength = 1},
        combine = {type = "string", enum = {"any", "all"}, default = "any"},
        identity = {
            type = "object",
            properties = {
                from = {type = "string", enum = {"bearer_jwt", "header"}},
                claim = {type = "string"},
                header = {type = "string"},
                jwt_secret = {type = "string"},
            },
            required = {"from"},
        },
        cache_ttl = {type = "integer", minimum = 1, maximum = 3600, default = 300},
        cache_epoch = {type = "integer", minimum = 0, default = 0},
        cache_purge_key = {type = "string"},
        rules = {
            type = "array",
            minItems = 1,
            items = {
                type = "object",
                properties = {
                    type = {type = "string"},
                    uids = {type = "array", items = {type = "string"}},
                    accounts = {type = "array", items = {type = "string"}},
                },
                required = {"type"},
            },
        },
    },
    required = {"tag_value", "identity", "rules"},
}

local _M = {
    version = 0.1,
    -- 低于 proxy-rewrite(1008)，最后写 Header，避免无条件盖标把判定结果盖掉。
    priority = 990,
    name = plugin_name,
    schema = schema,
}

function _M.check_schema(conf)
    return core.schema.check(schema, conf)
end

local function header_value(ctx, name)
    local value = core.request.header(ctx, name)
    if type(value) == "table" then
        return value[1]
    end
    return value
end

local function cache_ttl(payload, cap)
    local ttl = cap or IDENTITY_TTL
    local exp = tonumber(payload and payload.exp)
    if not exp then
        return ttl
    end
    local remain = exp - ngx.time()
    if remain <= 0 then
        return nil
    end
    if remain < ttl then
        return remain
    end
    return ttl
end

local function configured_ttl(conf)
    local ttl = tonumber(conf and conf.cache_ttl) or IDENTITY_TTL
    if ttl < 1 or ttl > 3600 then
        return IDENTITY_TTL
    end
    return ttl
end

local function verify_uid(secret, token, claim, cap)
    local verified = jwt:verify(secret, token)
    if not verified or not verified.verified or type(verified.payload) ~= "table" then
        return nil
    end
    local value = verified.payload[claim]
    if value == nil then
        return nil
    end
    local ttl = cache_ttl(verified.payload, cap)
    if not ttl then
        return nil
    end
    return tostring(value), ttl
end

local function cache_key(conf, secret, token, claim)
    local epoch = tonumber(conf and conf.cache_epoch) or 0
    return ngx.md5(tostring(epoch) .. ":" .. claim .. ":" .. secret .. ":" .. token)
end

local function purge_authorized(conf, directive)
    local expect = conf and conf.cache_purge_key
    if type(expect) ~= "string" or expect == "" or not directive then
        return false
    end
    return directive.key == expect
end

local function identity_from_token(conf, secret, token, claim, directive)
    local key = cache_key(conf, secret, token, claim)
    local skip_read = false
    if purge_authorized(conf, directive) then
        if directive.action == "purge" and identity_cache then
            identity_cache:flush_all()
            skip_read = true
        elseif directive.action == "bypass" then
            skip_read = true
        end
    end
    if identity_cache and not skip_read then
        local hit = identity_cache:get(key)
        if hit == false then
            return nil
        end
        if hit ~= nil then
            return hit
        end
    end
    local uid, ttl = verify_uid(secret, token, claim, configured_ttl(conf))
    if not identity_cache then
        return uid
    end
    if not uid then
        identity_cache:set(key, false, NEGATIVE_TTL)
        return nil
    end
    identity_cache:set(key, uid, ttl)
    return uid
end

local function take_cache_directive(ctx)
    local action = header_value(ctx, CACHE_HEADER)
    local key = header_value(ctx, CACHE_KEY_HEADER)
    core.request.set_header(ctx, CACHE_HEADER, nil)
    core.request.set_header(ctx, CACHE_KEY_HEADER, nil)
    if type(action) ~= "string" then
        return nil
    end
    action = string.lower(action)
    if action ~= "purge" and action ~= "bypass" then
        return nil
    end
    return { action = action, key = key }
end

local function identity_of(conf, ctx, directive)
    local identity = conf.identity or {}
    if identity.from == "header" then
        return header_value(ctx, identity.header or "X-Gray-Uid")
    end
    local auth = header_value(ctx, "Authorization")
    if type(auth) ~= "string" then
        return nil
    end
    local token = auth:match("^[Bb]earer%s+(%S+)")
    local secret = identity.jwt_secret
    if not token or type(secret) ~= "string" or secret == "" then
        return nil
    end
    return identity_from_token(conf, secret, token, identity.claim or "sub", directive)
end

local function members_of(rule)
    local cached = rule_sets[rule]
    if cached then
        return cached
    end
    local set = {}
    for _, item in ipairs(rule.uids or {}) do
        set[item] = true
    end
    for _, item in ipairs(rule.accounts or {}) do
        set[item] = true
    end
    rule_sets[rule] = set
    return set
end

local function rule_hit(rule, uid)
    if type(rule) ~= "table" or uid == nil or uid == "" then
        return false
    end
    if rule.type ~= "user_id" and rule.type ~= "user_whitelist" then
        return false
    end
    return members_of(rule)[uid] == true
end

function _M.rewrite(conf, ctx)
    local header = conf.tag_header or "x-release-tag"
    local directive = take_cache_directive(ctx)
    core.request.set_header(ctx, header, nil)
    local uid = identity_of(conf, ctx, directive)
    local combine = conf.combine or "any"
    local admitted = combine == "all"
    local rules = conf.rules or {}
    if #rules == 0 then
        admitted = false
    end
    for _, rule in ipairs(rules) do
        local hit = rule_hit(rule, uid)
        if combine == "any" and hit then
            admitted = true
            break
        end
        if combine == "all" and not hit then
            admitted = false
            break
        end
    end
    if admitted and type(conf.tag_value) == "string" and conf.tag_value ~= "" then
        core.request.set_header(ctx, header, conf.tag_value)
    end
end

return _M

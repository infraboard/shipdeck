local core = require("apisix.core")

-- 白名单盖标。先丢掉客户端自带的 x-release-tag，命中后只盖这一个标签。
-- 静态 Header 直接比头。JWT 用 JWKS 本地验签后读规则上的 claim，不拿 token 换身份。
-- 用户中心规则在请求路径上只和已缓存的成员列表比较。拉取失败且没有上一份列表时不盖标。
-- 命中后若本场临时槽的 upstream 已在，把这次请求交给它。
-- 路由匹配发生在插件之前，第二条路由的 vars 看不到刚盖上的标签。
-- 临时槽 upstream 不存在时留在当前线上。验签失败或内存为空时不盖标，也不返回 5xx。
local plugin_name = "shipdeck-admit"
local TAG = "x-release-tag"
local JWKS_TTL = 300
local DIRECTORY_TTL = 60

local schema = {
    type = "object",
    properties = {
        route_id = {type = "string"},
        gateway_id = {type = "string"},
        snapshot_uri = {type = "string"},
        ack_uri = {type = "string"},
        token = {type = "string"},
        instance_id = {type = "string"},
        jwks_uri = {type = "string"},
        directory_uri = {type = "string"},
        directory_token = {type = "string"},
        poll_interval = {type = "integer", minimum = 1, maximum = 300, default = 5},
        rules = {type = "array"},
    },
}

local _M = {
    version = 0.1,
    -- 低于 shipdeck-dye(990)，后写标签。没有命中时请求上不留标签。
    priority = 980,
    name = plugin_name,
    schema = schema,
}

local gateways = {}
local jwks_cache = {}
local directory_cache = {}

local function header_value(ctx, name)
    local value = core.request.header(ctx, name)
    if type(value) == "table" then
        return value[1]
    end
    return value
end

local function contains(values, want)
    if type(values) ~= "table" or want == nil or want == "" then
        return false
    end
    for _, item in ipairs(values) do
        if item == want then
            return true
        end
    end
    return false
end

local function rules_of(conf)
    local gw = conf.gateway_id and gateways[conf.gateway_id]
    if gw and gw.rules then
        return gw.rules
    end
    return conf.rules or {}
end

local function b64url_decode(raw)
    if type(raw) ~= "string" or raw == "" then
        return nil
    end
    local s = raw:gsub("-", "+"):gsub("_", "/")
    local pad = #s % 4
    if pad > 0 then
        s = s .. string.rep("=", 4 - pad)
    end
    return ngx.decode_base64(s)
end

local function der_len(n)
    if n < 128 then
        return string.char(n)
    end
    local bytes = {}
    while n > 0 do
        table.insert(bytes, 1, string.char(n % 256))
        n = math.floor(n / 256)
    end
    return string.char(0x80 + #bytes) .. table.concat(bytes)
end

local function der_int(raw)
    if raw:byte(1) >= 128 then
        raw = "\0" .. raw
    end
    return string.char(0x02) .. der_len(#raw) .. raw
end

local function der_seq(body)
    return string.char(0x30) .. der_len(#body) .. body
end

local function der_bitstring(body)
    return string.char(0x03) .. der_len(#body + 1) .. "\0" .. body
end

local RSA_OID = "\x30\x0d\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x01\x01\x05\x00"

local function jwk_rsa_pem(n, e)
    local nb = b64url_decode(n)
    local eb = b64url_decode(e)
    if not nb or not eb or #nb == 0 or #eb == 0 then
        return nil
    end
    local spki = der_seq(RSA_OID .. der_bitstring(der_seq(der_int(nb) .. der_int(eb))))
    local encoded = ngx.encode_base64(spki)
    local lines = {}
    for i = 1, #encoded, 64 do
        lines[#lines + 1] = encoded:sub(i, i + 63)
    end
    return "-----BEGIN PUBLIC KEY-----\n" .. table.concat(lines, "\n") .. "\n-----END PUBLIC KEY-----\n"
end

local function load_jwks(uri)
    if type(uri) ~= "string" or uri == "" then
        return nil
    end
    local hit = jwks_cache[uri]
    if hit and ngx.time() - hit.at < JWKS_TTL then
        return hit.by_kid
    end
    local ok, http = pcall(require, "resty.http")
    if not ok then
        return hit and hit.by_kid or nil
    end
    local httpc = http.new()
    httpc:set_timeout(1000)
    local res = httpc:request_uri(uri, {method = "GET"})
    if not res or res.status ~= 200 then
        return hit and hit.by_kid or nil
    end
    local body = core.json.decode(res.body)
    local by_kid = {}
    for _, key in ipairs((body and body.keys) or {}) do
        if type(key) == "table" and key.kty == "RSA" and key.n and key.e then
            local pem = jwk_rsa_pem(key.n, key.e)
            if pem then
                by_kid[key.kid or ""] = pem
            end
        end
    end
    if next(by_kid) == nil then
        return hit and hit.by_kid or nil
    end
    jwks_cache[uri] = {at = ngx.time(), by_kid = by_kid}
    return by_kid
end

local function pem_for(keys, kid)
    if not keys then
        return nil
    end
    if keys[kid or ""] then
        return keys[kid or ""]
    end
    local pem, count = nil, 0
    for _, item in pairs(keys) do
        count = count + 1
        pem = item
    end
    if count == 1 then
        return pem
    end
    return nil
end

local function bearer_token(ctx)
    local auth = header_value(ctx, "Authorization")
    if type(auth) ~= "string" then
        return nil
    end
    return auth:match("^[Bb]earer%s+(%S+)")
end

local function claim_values(payload, name)
    if type(payload) ~= "table" or type(name) ~= "string" or name == "" then
        return nil
    end
    local value = payload[name]
    if type(value) == "string" and value ~= "" then
        return {value}
    end
    if type(value) == "number" then
        return {tostring(value)}
    end
    if type(value) ~= "table" then
        return nil
    end
    local out = {}
    for _, item in ipairs(value) do
        if type(item) == "string" and item ~= "" then
            out[#out + 1] = item
        end
    end
    if #out == 0 then
        return nil
    end
    return out
end

local function jwks_uri_of(conf)
    local gw = conf.gateway_id and gateways[conf.gateway_id]
    if gw and type(gw.jwks_uri) == "string" and gw.jwks_uri ~= "" then
        return gw.jwks_uri
    end
    if type(conf.jwks_uri) == "string" then
        return conf.jwks_uri
    end
    return ""
end

local function directory_uri_of(conf)
    local gw = conf.gateway_id and gateways[conf.gateway_id]
    if gw and type(gw.directory_uri) == "string" and gw.directory_uri ~= "" then
        return gw.directory_uri
    end
    if type(conf.directory_uri) == "string" then
        return conf.directory_uri
    end
    return ""
end

local function member_list(decoded)
    if type(decoded) ~= "table" then
        return nil
    end
    if decoded[1] ~= nil then
        return decoded
    end
    for _, key in ipairs({"items", "data", "members", "list"}) do
        if type(decoded[key]) == "table" then
            return decoded[key]
        end
    end
    if next(decoded) == nil then
        return {}
    end
    return nil
end

local function member_set(body, field)
    local decoded = core.json.decode(body)
    local list = member_list(decoded)
    if not list then
        return nil
    end
    local set = {}
    for _, item in ipairs(list) do
        local value = nil
        if type(item) == "string" then
            value = item
        elseif type(item) == "table" then
            local raw = item[field]
            if type(raw) == "string" then
                value = raw
            elseif type(raw) == "number" then
                value = tostring(raw)
            end
        end
        if type(value) == "string" and value ~= "" then
            set[value] = true
        end
    end
    return set
end

local function refresh_directory(httpc, gw)
    local uri = gw.directory_uri or ""
    if uri == "" or not httpc then
        return
    end
    local fields = {}
    for _, rule in pairs(gw.rules or {}) do
        if type(rule) == "table" and rule.mode == "user_center" and type(rule.key) == "string" and rule.key ~= "" then
            fields[rule.key] = true
        end
    end
    if next(fields) == nil then
        return
    end
    local hit = directory_cache[uri]
    if hit and ngx.time() - hit.at < DIRECTORY_TTL then
        return
    end
    local headers = {}
    if type(gw.directory_token) == "string" and gw.directory_token ~= "" then
        headers["Authorization"] = "Bearer " .. gw.directory_token
    end
    local res = httpc:request_uri(uri, {method = "GET", headers = headers})
    if not res or res.status ~= 200 then
        return
    end
    local next_fields = {}
    for field in pairs(fields) do
        local set = member_set(res.body, field)
        if not set then
            return
        end
        next_fields[field] = set
    end
    directory_cache[uri] = {at = ngx.time(), fields = next_fields}
end

local function directory_hit(conf, rule, header)
    if type(header) ~= "string" or header == "" or not contains(rule.values, header) then
        return false
    end
    local uri = directory_uri_of(conf)
    local cached = directory_cache[uri]
    local set = cached and cached.fields and cached.fields[rule.key or ""]
    return set ~= nil and set[header] == true
end

local function jwt_payload(ctx, uri)
    local token = bearer_token(ctx)
    if not token or uri == "" then
        return nil
    end
    local ok, jwt = pcall(require, "resty.jwt")
    if not ok then
        return nil
    end
    local loaded = jwt:load_jwt(token)
    if not loaded or not loaded.valid or type(loaded.header) ~= "table" then
        return nil
    end
    local alg = loaded.header.alg
    if alg ~= "RS256" and alg ~= "RS384" and alg ~= "RS512" then
        return nil
    end
    local pem = pem_for(load_jwks(uri), loaded.header.kid)
    if not pem then
        return nil
    end
    local verified = jwt:verify(pem, token)
    if not verified or not verified.verified or type(verified.payload) ~= "table" then
        return nil
    end
    return verified.payload
end

local function value_hit(values, candidates)
    if type(candidates) ~= "table" then
        return contains(values, candidates)
    end
    for _, item in ipairs(candidates) do
        if contains(values, item) then
            return true
        end
    end
    return false
end

local function match_tag(conf, ctx)
    local route = conf.route_id or ""
    local best = -1
    local tag = nil
    local payload = nil
    local payload_ready = false
    for _, rule in pairs(rules_of(conf)) do
        if type(rule) == "table" and rule.op ~= "delete" and (rule.mode == "header" or rule.mode == "jwt" or rule.mode == "user_center") then
            local same_route = route == "" or rule.route_id == route
            local pri = tonumber(rule.priority) or 0
            local hit = false
            if same_route and pri > best and rule.release_tag and rule.release_tag ~= "" then
                if rule.mode == "header" then
                    hit = contains(rule.values, header_value(ctx, rule.key or ""))
                elseif rule.mode == "jwt" then
                    if not payload_ready then
                        payload = jwt_payload(ctx, jwks_uri_of(conf))
                        payload_ready = true
                    end
                    hit = value_hit(rule.values, claim_values(payload, rule.key))
                else
                    hit = directory_hit(conf, rule, header_value(ctx, rule.key or ""))
                end
            end
            if hit then
                best = pri
                tag = rule.release_tag
            end
        end
    end
    return tag
end

local function apply_snapshot(gw, snap)
    if type(snap) ~= "table" then
        return nil
    end
    local gen = tonumber(snap.generation) or 0
    if gen < (gw.generation or 0) then
        return nil
    end
    if type(snap.jwks_uri) == "string" then
        gw.jwks_uri = snap.jwks_uri
    end
    if type(snap.directory_uri) == "string" then
        gw.directory_uri = snap.directory_uri
    end
    if type(snap.directory_token) == "string" then
        gw.directory_token = snap.directory_token
    end
    -- 世代相同不动规则，但仍回写确认，避免两分钟心跳过期后被当成未确认。
    if gen == (gw.generation or 0) then
        return gw.hashes or {}
    end
    local rules = {}
    local hashes = {}
    for _, entry in ipairs(snap.entries or {}) do
        if type(entry) == "table" and entry.op ~= "delete" and entry.id and entry.hash and entry.hash ~= "" then
            rules[entry.id] = entry
            hashes[entry.id] = entry.hash
        end
    end
    gw.generation = gen
    gw.rules = rules
    gw.hashes = hashes
    return hashes
end

local function auth_headers(conf)
    if type(conf.token) == "string" and conf.token ~= "" then
        return {["Authorization"] = "Bearer " .. conf.token, ["Content-Type"] = "application/json"}
    end
    return {["Content-Type"] = "application/json"}
end

local function pull(premature, conf)
    if premature or type(conf.snapshot_uri) ~= "string" or conf.snapshot_uri == "" then
        return
    end
    local id = conf.gateway_id or ""
    local gw = gateways[id] or {generation = 0, rules = {}}
    gateways[id] = gw
    local ok, http = pcall(require, "resty.http")
    if not ok then
        gw.pulling = false
        return
    end
    local httpc = http.new()
    httpc:set_timeout(2000)
    local res = httpc:request_uri(conf.snapshot_uri, {method = "GET", headers = auth_headers(conf)})
    gw.pulling = false
    gw.pulled_at = ngx.time()
    if not res or res.status ~= 200 then
        return
    end
    local body = core.json.decode(res.body)
    local data = body and (body.data or body) or nil
    local hashes = apply_snapshot(gw, data)
    refresh_directory(httpc, gw)
    if not hashes or type(conf.ack_uri) ~= "string" or conf.ack_uri == "" then
        return
    end
    local instance = conf.instance_id
    if type(instance) ~= "string" or instance == "" then
        instance = "worker-" .. tostring(ngx.worker.pid())
    end
    local payload = core.json.encode({
        instance_id = instance,
        generation = gw.generation,
        hashes = hashes,
    })
    httpc:request_uri(conf.ack_uri, {method = "POST", body = payload, headers = auth_headers(conf)})
end

local watched = {}

function _M.check_schema(conf)
    local ok, err = core.schema.check(schema, conf)
    if not ok then
        return false, err
    end
    if type(conf.gateway_id) == "string" and conf.gateway_id ~= ""
        and type(conf.snapshot_uri) == "string" and conf.snapshot_uri ~= "" then
        watched[conf.gateway_id] = conf
    end
    return true
end

local function schedule_pull(conf)
    if type(conf.snapshot_uri) ~= "string" or conf.snapshot_uri == "" then
        return
    end
    local id = conf.gateway_id or ""
    if id ~= "" then
        watched[id] = conf
    end
    local gw = gateways[id] or {generation = 0, rules = {}}
    gateways[id] = gw
    local interval = tonumber(conf.poll_interval) or 5
    if gw.pulling or (gw.pulled_at and ngx.time() - gw.pulled_at < interval) then
        return
    end
    gw.pulling = true
    local ok, err = ngx.timer.at(0, pull, conf)
    if not ok then
        gw.pulling = false
        core.log.error("shipdeck-admit pull: ", err)
    end
end

local function start_pull_timer()
    if _M._pull_timer then
        return
    end
    local ok, err = ngx.timer.every(5, function(premature)
        if premature then
            return
        end
        for _, conf in pairs(watched) do
            schedule_pull(conf)
        end
    end)
    if not ok then
        core.log.error("shipdeck-admit pull timer: ", err)
        return
    end
    _M._pull_timer = true
end

-- APISIX 3 启动 worker 时调用 init，不调用插件的 init_worker。
-- 定时器必须放在 init，否则只有请求打到入口才会拉一次名单。
function _M.init()
    start_pull_timer()
end

function _M.init_worker()
    start_pull_timer()
end

-- ============================================================================
-- 内网信任（A）+ 签名校验扩展点（B）
--
-- 背景：插件原本**无条件**剥掉客户端自带的 x-release-tag（防伪造）。
-- 但服务间调用（A→B）走入口域名、通常**不带 uid**，若重新求值必然判为"非灰度"
-- ⇒ 落到正式槽（真实故障：带着合法灰度标记的请求仍 502）。
-- 因此引入**信任边界**：
--   A（本次）：来自**可信内网**的请求，携带的标记被信任，直接透传到灰度上游；
--   B（预留）：在 verify_tag 里做签名校验（HMAC 等），公网请求凭签名也可信。
-- 注意：**绝不能**无条件信任客户端标记 —— 那等于任何人加个头就能进灰度。
-- ============================================================================

local CIDR_CACHE_TTL = 5
local _cidr_cache = {at = 0, list = {}}

local function ip_to_int(ip)
    local a, b, c, d = tostring(ip):match("^(%d+)%.(%d+)%.(%d+)%.(%d+)$")
    if not a then
        return nil
    end
    a, b, c, d = tonumber(a), tonumber(b), tonumber(c), tonumber(d)
    if a > 255 or b > 255 or c > 255 or d > 255 then
        return nil
    end
    return ((a * 256 + b) * 256 + c) * 256 + d
end

-- 纯算术实现（OpenResty 的 Lua 5.1 没有位运算）
local function in_cidr(ip, cidr)
    local net, bits = tostring(cidr):match("^([%d%.]+)/(%d+)$")
    if not net then
        return ip == cidr
    end
    bits = tonumber(bits)
    local i, n = ip_to_int(ip), ip_to_int(net)
    if not i or not n or bits < 0 or bits > 32 then
        return false
    end
    local size = 2 ^ (32 - bits)
    return (i - i % size) == (n - n % size)
end

local function parse_cidrs(raw)
    local list = {}
    for item in tostring(raw or ""):gmatch("[^,;%s]+") do
        list[#list + 1] = item
    end
    return list
end

local function read_cidr_file()
    local f = io.open("/usr/local/apisix/conf/shipdeck-internal-cidrs.txt", "r")
    if not f then
        return ""
    end
    local content = f:read("*a")
    f:close()
    return content or ""
end

-- trusted_cidrs 可信来源网段。优先级：插件配置 > 环境变量 > 文件。
-- 都为空 ⇒ **没有任何来源被信任**（保持原有的防伪行为）。
-- 带短 TTL 缓存：运维改文件后无需 reload 即可生效（也让灰度自测可以现场切换）。
local function trusted_cidrs(conf)
    local now = ngx.now()
    if now - _cidr_cache.at < CIDR_CACHE_TTL then
        return _cidr_cache.list
    end
    local raw = (conf and conf.internal_cidrs) or os.getenv("SHIPDECK_INTERNAL_CIDRS") or read_cidr_file()
    _cidr_cache = {at = now, list = parse_cidrs(raw)}
    return _cidr_cache.list
end

local function trusted_source(conf, ctx)
    local list = trusted_cidrs(conf)
    if #list == 0 then
        return false
    end
    local ip = (ctx and ctx.var and ctx.var.remote_addr) or ngx.var.remote_addr
    if not ip then
        return false
    end
    -- IPv4-mapped（::ffff:1.2.3.4）归一化
    ip = tostring(ip):gsub("^::ffff:", "")
    for _, cidr in ipairs(list) do
        if in_cidr(ip, cidr) then
            return true
        end
    end
    return false
end

-- verify_tag 标记可信性校验（B 的扩展点）。
--
-- 现在：A 阶段只依赖"来源可信"（trusted_source），这里恒为真；
-- 将来：conf.tag_verify = "hmac" 时在此验签（平台签发标记，插件验签），
--       届时**公网请求**只要签名正确也可信，不再依赖来源网段。
local function verify_tag(conf, ctx, tag)
    local mode = tostring((conf and conf.tag_verify) or "none"):lower()
    if mode == "hmac" then
        -- TODO(B)：按 conf.tag_verify_key 验签；未实现前**不放行**（宁可保守）
        return false
    end
    _ = ctx
    _ = tag
    return true
end

-- known_tag 该标记是否是平台为**本路由**已发布的标记。
--
-- 为什么必须校验：只按"来源可信"透传时，**拼错的标记也会静默进灰度** ——
-- 这类静默偏差最难排查（用户以为在测正式，其实一直在灰度）。
-- 依据就是平台自己下发的规则：规则的 release_tag 才是"本路由合法的灰度标记"。
local function known_tag(conf, tag)
    tag = tostring(tag or "")
    if tag == "" then
        return false
    end
    local route = conf.route_id or ""
    for _, rule in pairs(rules_of(conf)) do
        if type(rule) == "table" and rule.op ~= "delete" and rule.release_tag == tag then
            if route == "" or rule.route_id == route then
                return true
            end
        end
    end
    return false
end

-- passthrough_gray 把已带合法标记的请求交给灰度上游（与命中路径共用同一套动作）。
local function passthrough_gray(conf, ctx, tag)
    core.request.set_header(ctx, TAG, tag)
    local route_id = conf.route_id
    if type(route_id) ~= "string" or route_id == "" then
        return
    end
    local upstream = require("apisix.upstream")
    local gray_id = route_id .. "--gray"
    if upstream.get_by_id(gray_id) then
        ctx.upstream_id = gray_id
    end
end

function _M.rewrite(conf, ctx)
    -- 先看请求是否**已经带着**标记：服务间调用会带上（平台已把标记注入工作负载）。
    -- 只有"来源可信 + 校验通过"才认，否则照旧剥掉 —— 防伪造的边界在这里。
    local incoming = core.request.header(ctx, TAG)
    if incoming and incoming ~= "" and trusted_source(conf, ctx) and known_tag(conf, incoming)
        and verify_tag(conf, ctx, incoming) then
        core.log.info("shipdeck-admit passthrough tag=", incoming, " from=", ngx.var.remote_addr)
        passthrough_gray(conf, ctx, incoming)
        schedule_pull(conf)
        return
    end

    core.request.set_header(ctx, TAG, nil)
    schedule_pull(conf)
    local tag = match_tag(conf, ctx)
    if not tag then
        return
    end
    core.request.set_header(ctx, TAG, tag)
    local route_id = conf.route_id
    if type(route_id) ~= "string" or route_id == "" then
        return
    end
    local upstream = require("apisix.upstream")
    local gray_id = route_id .. "--gray"
    if upstream.get_by_id(gray_id) then
        ctx.upstream_id = gray_id
    end
end

return _M

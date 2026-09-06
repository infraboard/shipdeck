# 发布会话（release_session）

人工介入的发布工作区：蓝绿 / 金丝雀 / 灰度的切流与验证都在会话动作里完成；Pipeline 只负责开会话并等待办结。

流量执行面见 [../traffic/DESIGN.md](../traffic/DESIGN.md)；网关登记见 [../gateway/DESIGN.md](../gateway/DESIGN.md)。

## 流量相关动作

| 会话类型 | 动作 | 说明 |
|----------|------|------|
| `blue_green` / `gray` | `switch_traffic` | 切到 **serving** 槽（`slot_a`/`slot_b` 或 `blue`/`green`）；**禁止** `gray`/`pre_release` |
| `canary` | `promote_weight` | `0..100`；未传 weight 时 +10%；`0%` 回滚 |
| `gray` | `apply_whitelist` | 高优先级旁路 Route；空名单关闭旁路；回写临时槽 Policy |
| canary/gray/blue_green | `sync_gateway_tag` | APISIX 注入 `x-release-tag` |

切流顺序：**Admin 成功后再改 `is_active`**。灰度办结/取消会释放旁路与临时单元（失败保留 Id 可重试）。

## 本地联调

```bash
./server/scripts/apisix-dev-up.sh
# 启动 devops-server 后：
make smoke-apisix-gateway
make smoke-apisix-session-gray       # 白名单 + 切流 + 办结
make smoke-apisix-session-canary     # 调权 20% → 0% + Observe
make smoke-apisix-session-bluegreen  # 切 green + is_active + Observe
```

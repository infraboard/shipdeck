# 应用接入：全链路染色

平台在部署时注入标准环境变量（见 [DESIGN.md](./DESIGN.md) §4）。应用需将 `MDEPLOY_RELEASE_TAG` 写入注册中心 metadata，并在 RPC/HTTP 出站时透传同一 tag。

## 标准 env（平台注入）

| 变量 | 说明 |
|------|------|
| `MDEPLOY_RELEASE_TAG` | 会话级染色主键；stable 部署为 `stable` |
| `MDEPLOY_SLOT_ROLE` | 槽位角色 `a` / `b` / `gray` / `pre_release` |
| `MDEPLOY_LANE_ID` | 泳道 ID |
| `MDEPLOY_SERVICE_ID` | 服务 ID |
| `MDEPLOY_REGISTRY_*` | 注册中心设施与 provider 信息 |

Provider 连接 env（按设施 provider 展开）：`NACOS_*`、`CONSUL_*`、`EUREKA_*`。

## Spring Cloud + Nacos

**注册 metadata**（`application.yml` 或 ConfigBlock）：

```yaml
spring:
  cloud:
    nacos:
      discovery:
        metadata:
          release-tag: ${MDEPLOY_RELEASE_TAG}
```

**消费侧**：使用 Spring Cloud LoadBalancer 自定义 `RequestContext` 或传递 Header `x-release-tag`，与入站 tag 一致时再路由到带相同 metadata 的实例。

**链路透传 Filter 示例（概念）**：

```java
// 入站：读 x-release-tag 或 MDEPLOY_RELEASE_TAG，写入 ThreadLocal / Reactor Context
// 出站 Feign：RequestInterceptor 添加 x-release-tag
```

## Dubbo

**Provider 注册 tag**：

```yaml
dubbo:
  provider:
    parameters:
      release.tag: ${MDEPLOY_RELEASE_TAG}
```

**消费**：启用 `TagRouter` 或 `ConditionRouter`，tag 与当前 Context 中的 release tag 一致。

## 自研服务

1. 启动时读取 `MDEPLOY_RELEASE_TAG`，注册实例 metadata `release_tag=<value>`。
2. HTTP 网关（APISIX）可选注入 `x-release-tag: <release_tag>`；服务 Middleware 写入 RPC Context。
3. 客户端选实例时过滤 metadata；出站调用携带同一 tag。

## DeployUnit ConfigBlock 示例

在部署单元「环境变量 / ConfigBlock」中可映射框架专用键（平台不强制）：

```yaml
# Spring 占位符引用平台 env
SPRING_CLOUD_NACOS_DISCOVERY_METADATA_RELEASE_TAG: ${MDEPLOY_RELEASE_TAG}
```

## 多服务全链路（ReleaseProgram）与预发串链

创建 **全链路发布**（ReleaseProgram）后，各成员的 ReleaseSession 共享同一 `release_tag`。每个服务部署到 canary / gray / 蓝绿槽时都会带上该 tag。这只用于**正式阶段**工作台。

**预发**不创建 Program。同一发版单、同一环境的预发槽共享 `chain_tag_pre`，注入规则相同：应用侧仍是 **入站 tag → 出站 tag**。人从入口服务的 `pre.` Host 进来；下游靠 tag 选预发实例，不要指望每个服务单独打开预发域名就自动成链。见 [apprelease/DESIGN.md](../apprelease/DESIGN.md) §4.6.11.3。

| 场景 | 平台侧 | 应用侧 |
|------|--------|--------|
| 东西向 RPC/HTTP | 各 Session `deploy.roll` 注入相同 `MDEPLOY_RELEASE_TAG` | 注册 metadata + 消费侧按 tag 选实例 |
| 南北向入口（可选） | 入口路由上的网关白名单规则盖 `x-release-tag`（gateway §9）。立即同步后等规则已生效 | 入站 Middleware 读 Header 写入 Context |

**排障（Program 级）**：在 **全链路发布工作台** 查看成员矩阵与各 Session 的 inject 预览；单成员仍用下方 Session 级 API。

## 排障

- `GET /discovery/inject_preview?release_session_id=&deploy_unit_id=`  
- `GET /release_session/{id}/inject_preview?deploy_unit_id=`  

预览本次 `deploy.roll` 将合并注入的 env 键值。

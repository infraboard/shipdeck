# 全链路染色（discovery）

设计文档：[DESIGN.md](./DESIGN.md) · 全链路编排：[RELEASE_PROGRAM.md](./RELEASE_PROGRAM.md) · 应用接入：[APPLICATION.md](./APPLICATION.md)

**一句话**：环境登记 Nacos / Consul / Eureka（`kind=service_registry`）；应用自选设施；ReleaseSession / **ReleaseProgram（全链路发布）** 发 `release_tag`；部署时注入 env；路由由应用框架 + 注册中心 metadata 完成。

与 [traffic](../traffic/DESIGN.md)（APISIX 边缘切流）正交。

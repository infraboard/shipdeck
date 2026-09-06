// Package authz 提供「有效授权」解析与判定辅助。
//
// 使用边界（AUTHZ_DESIGN.md §1.1）：
//   - 供 token/middleware 与各模块 **api** Handler（资源级校验）使用；
//   - 禁止在业务 **impl** 中调用做平台 RBAC，以免内部互调被权限卡住。
package authz

// Package plugins 内嵌 shipdeck 自研 APISIX 插件的源码。
//
// 为什么内嵌、而不是让网关镜像或宿主机目录自带：
// 插件必须与**平台版本一致**。历史上真的踩过「平台已升级、网关还在跑旧插件」——
// 表现为灰度名单同步失败、worker 莫名离线，排查代价很高。
// 内嵌 + 由应用配置下发，可以让「平台版本 ↔ 插件内容」成为同一份来源。
package plugins

import _ "embed"

//go:embed shipdeck-admit.lua
var admitLua string

//go:embed shipdeck-dye.lua
var dyeLua string

// AdmitLua 灰度/白名单插件源码（shipdeck-admit）。
func AdmitLua() string { return admitLua }

// DyeLua 流量染色插件源码（shipdeck-dye）。
func DyeLua() string { return dyeLua }

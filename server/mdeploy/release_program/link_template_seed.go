package releaseprogram

import (
	"fmt"
	"strings"
	"time"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
)

// BuiltinSeedKey 内置模板短键（写入 DB 时会拼成「namespace:key」作为主键，避免跨空间撞 PRIMARY）。
const (
	BuiltinSeedParallelCanary = "parallel-canary"
	BuiltinSeedStaged3Tier    = "staged-3tier"
	BuiltinSeedBlueGreenDual  = "blue-green-dual"
)

// BuiltinLinkTemplateID 生成租户内稳定、全局唯一的内置模板 Id。
func BuiltinLinkTemplateID(namespace, seedKey string) string {
	ns := strings.TrimSpace(namespace)
	key := strings.TrimSpace(seedKey)
	if ns == "" || key == "" {
		return key
	}
	id := ns + ":" + key
	// id 列 varchar(64)；超长时截断 namespace 前缀，保留完整 seed key
	const maxLen = 64
	if len(id) <= maxLen {
		return id
	}
	keep := maxLen - 1 - len(key)
	if keep < 1 {
		return key
	}
	if keep > len(ns) {
		keep = len(ns)
	}
	return ns[:keep] + ":" + key
}

// BuiltinLinkTemplateSeeds 租户首次使用时的默认模板骨架（Id 不含 namespace，写入前由 Ensure 填入）。
func BuiltinLinkTemplateSeeds() []LinkTemplateRecord {
	now := time.Now()
	mk := func(id, name, desc, sessionType, entryPhase string, members []LinkTemplateMember) LinkTemplateRecord {
		return LinkTemplateRecord{
			Id:                 id,
			CreateAt:           now,
			Name:               name,
			Description:        desc,
			DefaultSessionType: sessionType,
			Members:            members,
			EntryPhase:         entryPhase,
		}
	}
	return []LinkTemplateRecord{
		mk(
			BuiltinSeedParallelCanary,
			"并行金丝雀（2 服务）",
			"order 均为 0，两服务并行推进",
			string(releasesession.SESSION_CANARY),
			"",
			[]LinkTemplateMember{
				{Order: 0, Phase: "core", RoleLabel: "服务 A"},
				{Order: 0, Phase: "core", RoleLabel: "服务 B"},
			},
		),
		mk(
			BuiltinSeedStaged3Tier,
			"分层推进（基础 → 核心 → 入口）",
			"order 1/2/3 顺序约束；入口 phase=edge 可设 entry",
			string(releasesession.SESSION_CANARY),
			"edge",
			[]LinkTemplateMember{
				{Order: 1, Phase: "bootstrap", RoleLabel: "基础服务"},
				{Order: 2, Phase: "core", RoleLabel: "核心业务"},
				{Order: 3, Phase: "edge", RoleLabel: "入口 / 网关"},
			},
		),
		mk(
			BuiltinSeedBlueGreenDual,
			"双服务蓝绿",
			"两服务同 order 蓝绿切换",
			string(releasesession.SESSION_BLUE_GREEN),
			"",
			[]LinkTemplateMember{
				{Order: 0, Phase: "core", RoleLabel: "服务 A"},
				{Order: 0, Phase: "core", RoleLabel: "服务 B"},
			},
		),
	}
}

// MaterializeBuiltinSeeds 为指定 namespace 生成可入库的种子行（主键 = namespace:seedKey）。
func MaterializeBuiltinSeeds(namespace string) []LinkTemplateRecord {
	namespace = strings.TrimSpace(namespace)
	seeds := BuiltinLinkTemplateSeeds()
	out := make([]LinkTemplateRecord, 0, len(seeds))
	now := time.Now()
	for _, seed := range seeds {
		row := seed
		row.Id = BuiltinLinkTemplateID(namespace, seed.Id)
		row.Namespace = namespace
		row.CreateAt = now
		row.CreateBy = "system"
		if row.Id == "" {
			panic(fmt.Sprintf("empty builtin link template id for key %q", seed.Id))
		}
		out = append(out, row)
	}
	return out
}

package gateway

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	AdmitModeHeader     = "header"
	AdmitModeJWT        = "jwt"
	AdmitModeUserCenter = "user_center"

	AdmitSourceSession = "session"
	AdmitSourceProgram = "program"

	AdmitPrioritySession = 1
	AdmitPriorityProgram = 2

	AdmitDesiredActive = "active"
	AdmitDesiredDelete = "delete"

	AdmitStatusPending       = "pending"
	AdmitStatusEffective     = "effective"
	AdmitStatusUpdatePending = "update_pending"
	AdmitStatusDeletePending = "delete_pending"
	AdmitStatusDeleted       = "deleted"

	MaxAdmitValues = 200
)

// AdmitKey 网关在当前模式下登记的一个匹配键。
type AdmitKey struct {
	Name        string `json:"name" description:"头名、claim 或用户中心字段"`
	Description string `json:"description" description:"给发布人看的说明"`
	Default     bool   `json:"default" description:"不选 key 时用这一条"`
}

// AdmitConfig 网关当前启用的白名单模式。一个网关一行。
type AdmitConfig struct {
	GatewayId      string     `json:"gateway_id" gorm:"column:gateway_id;type:varchar(64);primaryKey" description:"网关设施 Id"`
	Mode           string     `json:"mode" gorm:"column:mode;type:varchar(32)" description:"header|jwt|user_center"`
	Keys           []AdmitKey `json:"keys" gorm:"column:keys;serializer:json;type:json" description:"当前模式的 key"`
	JwksUri        string     `json:"jwks_uri,omitempty" gorm:"column:jwks_uri;type:varchar(512)" description:"JWT 模式的 JWKS 地址。本地验签，不换身份"`
	DirectoryUri   string     `json:"directory_uri,omitempty" gorm:"column:directory_uri;type:varchar(512)" description:"用户中心成员列表地址"`
	DirectoryToken string     `json:"directory_token,omitempty" gorm:"column:directory_token;type:varchar(2048)" description:"拉取成员列表的 Bearer。请求路径不使用"`
	// DirectoryTokenSet 详情只告诉页面已经配过凭证。明文只留在库里和给插件的快照里。
	DirectoryTokenSet bool       `json:"directory_token_set,omitempty" gorm:"-" description:"是否已配置用户中心凭证"`
	Generation        int64      `json:"generation" gorm:"column:generation" description:"规则变更世代。模式编辑不加"`
	Syncing           bool       `json:"syncing" gorm:"column:syncing" description:"同步锁"`
	SyncStartedAt     *time.Time `json:"sync_started_at,omitempty" gorm:"column:sync_started_at"`
	LastSyncError     string     `json:"last_sync_error,omitempty" gorm:"column:last_sync_error;type:varchar(512)"`
	LastSyncAt        *time.Time `json:"last_sync_at,omitempty" gorm:"column:last_sync_at"`
}

func (AdmitConfig) TableName() string { return "mdeploy_gateway_admit_configs" }

// AdmitRule 一条发版写入的白名单。插件内存尚未接入时，状态停在未生效或删除未生效。
type AdmitRule struct {
	Id         string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	GatewayId  string     `json:"gateway_id" gorm:"column:gateway_id;type:varchar(64);index:idx_admit_rule_gw;uniqueIndex:uk_admit_rule_source" description:"网关设施 Id"`
	RouteId    string     `json:"route_id" gorm:"column:route_id;type:varchar(128)" description:"作用路由。单服务用泳道 Id，全链路用入口泳道 Id"`
	Source     string     `json:"source" gorm:"column:source;type:varchar(16);uniqueIndex:uk_admit_rule_source" description:"session|program"`
	SourceId   string     `json:"source_id" gorm:"column:source_id;type:varchar(64);uniqueIndex:uk_admit_rule_source"`
	Priority   int        `json:"priority" gorm:"column:priority" description:"全链路高于单会话"`
	Mode       string     `json:"mode" gorm:"column:mode;type:varchar(32)" description:"保存时记下的模式"`
	Key        string     `json:"key" gorm:"column:key;type:varchar(128)" description:"保存时记下的 key"`
	Values     []string   `json:"values" gorm:"column:values;serializer:json;type:json"`
	ReleaseTag string     `json:"release_tag" gorm:"column:release_tag;type:varchar(128)"`
	Hash       string     `json:"hash" gorm:"column:hash;type:varchar(64)" description:"内容 hash，不含世代"`
	Desired    string     `json:"desired" gorm:"column:desired;type:varchar(16)" description:"active|delete"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty" gorm:"column:deleted_at" description:"全部实例确认删除的时间。物理清理不加世代"`
	Status     string     `json:"status" gorm:"-" description:"由清单和插件确认算出"`
}

func (AdmitRule) TableName() string { return "mdeploy_gateway_admit_rules" }

// AdmitMemory 插件确认。未确认时 Acked=false，不能把「内存里没有」当成已删除。
type AdmitMemory struct {
	Acked bool
	Hash  string
}

type AdmitOverlap struct {
	RuleId   string   `json:"rule_id"`
	Source   string   `json:"source"`
	SourceId string   `json:"source_id"`
	Values   []string `json:"values"`
	Message  string   `json:"message"`
}

func AdmitPriority(source string) int {
	if source == AdmitSourceProgram {
		return AdmitPriorityProgram
	}
	return AdmitPrioritySession
}

func NormalizeAdmitValues(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func ValidateAdmitKeys(keys []AdmitKey) error {
	if len(keys) == 0 {
		return exception.NewBadRequest("请至少登记一个 key")
	}
	seen := map[string]struct{}{}
	defaults := 0
	for _, key := range keys {
		name := strings.TrimSpace(key.Name)
		if name == "" {
			return exception.NewBadRequest("key 名称不能为空")
		}
		if _, ok := seen[name]; ok {
			return exception.NewBadRequest("key %s 重复", name)
		}
		seen[name] = struct{}{}
		desc := strings.TrimSpace(key.Description)
		if desc == "" {
			return exception.NewBadRequest("请为 %s 写一句说明", name)
		}
		if strings.EqualFold(name, "X-Gray-Uid") && !strings.Contains(desc, "业务") {
			return exception.NewBadRequest("X-Gray-Uid 的说明必须写明它是业务用户 id")
		}
		if key.Default {
			defaults++
		}
	}
	if defaults != 1 {
		return exception.NewBadRequest("请指定唯一的默认 key")
	}
	return nil
}

// ValidateAdmitJwks JWT 模式必须给出可拉取的 JWKS。其它模式不看这个地址。
func ValidateAdmitJwks(mode, uri string) error {
	if mode != AdmitModeJWT {
		return nil
	}
	uri = strings.TrimSpace(uri)
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return exception.NewBadRequest("JWT 模式需要填写 http 或 https 的 JWKS 地址")
	}
	return nil
}

// ValidateAdmitDirectory 用户中心模式必须给出成员列表地址。凭证可空。
func ValidateAdmitDirectory(mode, uri string) error {
	if mode != AdmitModeUserCenter {
		return nil
	}
	uri = strings.TrimSpace(uri)
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return exception.NewBadRequest("用户中心模式需要填写 http 或 https 的成员列表地址")
	}
	return nil
}

func NormalizeAdmitKeys(keys []AdmitKey) []AdmitKey {
	out := make([]AdmitKey, 0, len(keys))
	for _, key := range keys {
		out = append(out, AdmitKey{
			Name:        strings.TrimSpace(key.Name),
			Description: strings.TrimSpace(key.Description),
			Default:     key.Default,
		})
	}
	return out
}

func DefaultAdmitKey(keys []AdmitKey) (AdmitKey, bool) {
	for _, key := range keys {
		if key.Default && strings.TrimSpace(key.Name) != "" {
			return key, true
		}
	}
	return AdmitKey{}, false
}

func ResolveAdmitKey(keys []AdmitKey, selected string) (string, error) {
	selected = strings.TrimSpace(selected)
	if selected == "" {
		key, ok := DefaultAdmitKey(keys)
		if !ok {
			return "", exception.NewBadRequest("网关还没有默认 key")
		}
		return key.Name, nil
	}
	for _, key := range keys {
		if key.Name == selected {
			return key.Name, nil
		}
	}
	return "", exception.NewBadRequest("key %s 不在网关已登记的列表里", selected)
}

func AdmitContentHash(mode, route, key, tag string, priority int, values []string) string {
	values = NormalizeAdmitValues(values)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n%s\n%d\n%s\n", mode, route, key, priority, tag)
	for _, v := range values {
		b.WriteString(v)
		b.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func AdmitRuleStatus(desired, contentHash string, mem AdmitMemory) string {
	if desired == AdmitDesiredDelete {
		if mem.Acked && mem.Hash == "" {
			return AdmitStatusDeleted
		}
		return AdmitStatusDeletePending
	}
	if !mem.Acked || mem.Hash == "" {
		return AdmitStatusPending
	}
	if mem.Hash == contentHash {
		return AdmitStatusEffective
	}
	return AdmitStatusUpdatePending
}

// AdmitModeSwitchBlocked 还有规则不是已删除时，不能换模式。
func AdmitModeSwitchBlocked(rules []AdmitRule) bool {
	for _, rule := range rules {
		if rule.Status == "" {
			rule.Status = AdmitRuleStatus(rule.Desired, rule.Hash, AdmitMemory{})
		}
		if rule.Status != AdmitStatusDeleted {
			return true
		}
	}
	return false
}

// CheckAdmitOverlaps 同级抢同一个值则拒绝；全链路与单会话重叠则提示，以全链路为准。
func CheckAdmitOverlaps(existing []AdmitRule, incoming AdmitRule) error {
	var reject []string
	for _, rule := range existing {
		if rule.Desired == AdmitDesiredDelete {
			continue
		}
		if rule.Source == incoming.Source && rule.SourceId == incoming.SourceId {
			continue
		}
		if rule.RouteId != incoming.RouteId || rule.Key != incoming.Key {
			continue
		}
		hit := intersectValues(rule.Values, incoming.Values)
		if len(hit) == 0 {
			continue
		}
		if rule.Priority == incoming.Priority {
			reject = append(reject, fmt.Sprintf("%s 已被 %s %s 占用", strings.Join(hit, "、"), sourceLabel(rule.Source), rule.SourceId))
		}
	}
	if len(reject) > 0 {
		return exception.NewBadRequest("%s", strings.Join(reject, "；"))
	}
	return nil
}

func AdmitOverlapWarnings(existing []AdmitRule, incoming AdmitRule) []AdmitOverlap {
	var out []AdmitOverlap
	for _, rule := range existing {
		if rule.Desired == AdmitDesiredDelete {
			continue
		}
		if rule.Source == incoming.Source && rule.SourceId == incoming.SourceId {
			continue
		}
		if rule.RouteId != incoming.RouteId || rule.Key != incoming.Key || rule.Priority == incoming.Priority {
			continue
		}
		hit := intersectValues(rule.Values, incoming.Values)
		if len(hit) == 0 {
			continue
		}
		msg := fmt.Sprintf("值 %s 与%s %s 重叠，命中时以全链路的标签为准", strings.Join(hit, "、"), sourceLabel(rule.Source), rule.SourceId)
		out = append(out, AdmitOverlap{
			RuleId:   rule.Id,
			Source:   rule.Source,
			SourceId: rule.SourceId,
			Values:   hit,
			Message:  msg,
		})
	}
	return out
}

func sourceLabel(source string) string {
	if source == AdmitSourceProgram {
		return "全链路"
	}
	return "发布会话"
}

func intersectValues(a, b []string) []string {
	set := map[string]struct{}{}
	for _, v := range a {
		set[v] = struct{}{}
	}
	var out []string
	for _, v := range b {
		if _, ok := set[v]; ok {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

type SaveAdmitModeRequest struct {
	GatewayId      string     `json:"gateway_id"`
	Namespace      string     `json:"-"`
	Mode           string     `json:"mode"`
	Keys           []AdmitKey `json:"keys"`
	JwksUri        string     `json:"jwks_uri,omitempty"`
	DirectoryUri   string     `json:"directory_uri,omitempty"`
	DirectoryToken string     `json:"directory_token,omitempty"`
}

type UpsertAdmitRuleRequest struct {
	GatewayId  string   `json:"gateway_id"`
	Namespace  string   `json:"-"`
	RouteId    string   `json:"route_id"`
	Source     string   `json:"source"`
	SourceId   string   `json:"source_id"`
	Key        string   `json:"key"`
	Values     []string `json:"values"`
	ReleaseTag string   `json:"release_tag"`
}

type MarkDeleteAdmitRuleRequest struct {
	GatewayId string `json:"gateway_id"`
	Namespace string `json:"-"`
	Source    string `json:"source"`
	SourceId  string `json:"source_id"`
}

type AdmitRuleSaveResult struct {
	Rule        *AdmitRule     `json:"rule"`
	Warnings    []AdmitOverlap `json:"warnings,omitempty"`
	SyncMessage string         `json:"sync_message,omitempty"`
	SyncFailed  bool           `json:"sync_failed,omitempty"`
}

type AdmitRuleView struct {
	Rule       *AdmitRule `json:"rule"`
	Generation int64      `json:"generation"`
	Syncing    bool       `json:"syncing"`
	LastError  string     `json:"last_error,omitempty"`
	Missing    []string   `json:"missing,omitempty"`
}

type AdmitSyncStep struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Text  string `json:"text"`
}

type AdmitSyncReadout struct {
	Phase    string          `json:"phase"`
	Headline string          `json:"headline"`
	Steps    []AdmitSyncStep `json:"steps"`
}

type AdmitView struct {
	Config    *AdmitConfig      `json:"config"`
	Rules     []AdmitRule       `json:"rules"`
	Effective int               `json:"effective"`
	Unsynced  int               `json:"unsynced"`
	Syncing   bool              `json:"syncing"`
	LastError string            `json:"last_error,omitempty"`
	Missing   []string          `json:"missing,omitempty"`
	Nodes     []AdmitNodeReport `json:"nodes,omitempty"`
	Sync      AdmitSyncReadout  `json:"sync"`
}

func ValidateAdmitMode(mode string) error {
	switch mode {
	case AdmitModeHeader, AdmitModeJWT, AdmitModeUserCenter:
		return nil
	default:
		return exception.NewBadRequest("白名单模式必须是静态 Header、JWT 或用户中心")
	}
}

// CopyAdmitModeRequest 把「白名单识别方式」从一个网关实例搬到另一个实例（**A35** ✓）。
type CopyAdmitModeRequest struct {
	Namespace     string
	FromGatewayId string
	ToGatewayId   string
}

// CopyAdmitModeResult 搬运结果（带**人话原因** ✓，便于调用方透出到动作消息/UI ✓）。
type CopyAdmitModeResult struct {
	Carried bool   `json:"carried"`
	Mode    string `json:"mode,omitempty"`
	Keys    int    `json:"keys"`
	Reason  string `json:"reason,omitempty"`
}

// PlanAdmitModeCarry 纯函数 ✓：决定「这次搬家要不要写、能不能写」。
//
// 归属层是**环境** ✓：识别方式（用哪个请求头/令牌字段认人 ✓）是环境的灰度语义 ✓，
// 不该随网关实例漂移 ✗ —— 网关搬家后若 mode/keys 不跟过去 ⇒ 规则根本建不出来 ✗、
// 会话只能安全降级成「流量留在当前线上」 ✓ ⇒ 灰度**静默失效** ✗（= A35 的现场 ✓）。
//
// 三条保守规则（宁可不写也不猜 ✓）：
//  1. 来源没启用白名单 ⇒ 无可搬运 ✓；
//  2. 目标已是**同一**识别方式 ⇒ 幂等，不重复写 ✓；
//  3. 目标已启用**别的**识别方式 ⇒ **不覆盖** ✗（不拿一次网关迁移顺手改掉别人的人工配置 ✓），
//     只回一条原因要求人工确认 ✓。
func PlanAdmitModeCarry(src, dst *AdmitConfig) (bool, string) {
	srcMode := ""
	if src != nil {
		srcMode = strings.TrimSpace(src.Mode)
	}
	dstMode := ""
	if dst != nil {
		dstMode = strings.TrimSpace(dst.Mode)
	}
	switch {
	case srcMode == "":
		return false, "来源网关没有启用白名单模式，无需搬运"
	case dstMode == srcMode:
		return false, fmt.Sprintf("目标网关已是同一识别方式（%s），无需搬运", srcMode)
	case dstMode != "":
		return false, fmt.Sprintf("目标网关已启用识别方式 %s（来源为 %s），已跳过搬运，请人工确认是否切换", dstMode, srcMode)
	}
	return true, ""
}

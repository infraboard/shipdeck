package gateway

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	AdmitOpUpsert = "upsert"
	AdmitOpDelete = "delete"

	AdmitSyncLease     = 30 * time.Second
	AdmitInstanceFresh = 2 * time.Minute
	AdmitRetryInterval = 2 * time.Minute
	AdmitDeleteKeep    = 7 * 24 * time.Hour
)

// AdmitSnapshotEntry 插件快照里的一条。删除未生效只带 id 和删除。
type AdmitSnapshotEntry struct {
	Id         string   `json:"id"`
	Op         string   `json:"op"`
	RouteId    string   `json:"route_id,omitempty"`
	Mode       string   `json:"mode,omitempty"`
	Key        string   `json:"key,omitempty"`
	Values     []string `json:"values,omitempty"`
	ReleaseTag string   `json:"release_tag,omitempty"`
	Priority   int      `json:"priority,omitempty"`
	Hash       string   `json:"hash,omitempty"`
}

type AdmitSnapshot struct {
	Generation     int64                `json:"generation"`
	JwksUri        string               `json:"jwks_uri,omitempty"`
	DirectoryUri   string               `json:"directory_uri,omitempty"`
	DirectoryToken string               `json:"directory_token,omitempty"`
	Entries        []AdmitSnapshotEntry `json:"entries"`
}

// AdmitInstanceView 一个数据面实例对当前世代的确认。
type AdmitInstanceView struct {
	InstanceId string
	Generation int64
	Hashes     map[string]string
	SeenAt     time.Time
}

type AdmitInstance struct {
	Id         string            `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	GatewayId  string            `json:"gateway_id" gorm:"column:gateway_id;type:varchar(64);uniqueIndex:uk_admit_inst"`
	InstanceId string            `json:"instance_id" gorm:"column:instance_id;type:varchar(128);uniqueIndex:uk_admit_inst"`
	Generation int64             `json:"generation" gorm:"column:generation"`
	Hashes     map[string]string `json:"hashes" gorm:"column:hashes;serializer:json;type:json"`
	SeenAt     time.Time         `json:"seen_at" gorm:"column:seen_at"`
}

func (AdmitInstance) TableName() string { return "mdeploy_gateway_admit_instances" }

type AdmitAckRequest struct {
	GatewayId  string            `json:"gateway_id"`
	Namespace  string            `json:"-"`
	InstanceId string            `json:"instance_id"`
	Generation int64             `json:"generation"`
	Hashes     map[string]string `json:"hashes"`
}

type AdmitSyncResult struct {
	Syncing    bool     `json:"syncing"`
	Message    string   `json:"message"`
	Generation int64    `json:"generation"`
	Missing    []string `json:"missing,omitempty"`
	LastError  string   `json:"last_error,omitempty"`
}

// AdmitSyncBusy 锁还在租约内时，后来的同步不再开第二次。
func AdmitSyncBusy(syncing bool, started time.Time, now time.Time) bool {
	if !syncing || started.IsZero() {
		return false
	}
	return now.Sub(started) < AdmitSyncLease
}

// AdmitMountFailed 下发网关这一步已经失败，不是还在等确认。
func AdmitMountFailed(lastError string) bool {
	text := strings.TrimSpace(lastError)
	return text != "" && !strings.Contains(text, "全部实例确认")
}

// ShouldRetryAdmitSync 后台定时是否再开一轮：锁空闲，且上次失败或还有未生效规则。
func ShouldRetryAdmitSync(syncing bool, started time.Time, lastError string, unsynced int, now time.Time) bool {
	if AdmitSyncBusy(syncing, started, now) {
		return false
	}
	if strings.TrimSpace(lastError) != "" {
		return true
	}
	return unsynced > 0
}

// AdmitUnsyncedCount 未生效、更新未生效、删除未生效的条数。
func AdmitUnsyncedCount(rules []AdmitRule) int {
	n := 0
	for _, rule := range rules {
		switch rule.Status {
		case AdmitStatusEffective, AdmitStatusDeleted:
		default:
			n++
		}
	}
	return n
}

// BuildAdmitSnapshot 已删除的规则不进快照。要生效的是正文，删除未生效的是墓碑。
func BuildAdmitSnapshot(generation int64, jwksURI, directoryURI, directoryToken string, rules []AdmitRule) AdmitSnapshot {
	snap := AdmitSnapshot{
		Generation: generation, JwksUri: strings.TrimSpace(jwksURI),
		DirectoryUri: strings.TrimSpace(directoryURI), DirectoryToken: strings.TrimSpace(directoryToken),
		Entries: []AdmitSnapshotEntry{},
	}
	for _, rule := range rules {
		if rule.Desired == AdmitDesiredDelete && rule.DeletedAt != nil && !rule.DeletedAt.IsZero() {
			continue
		}
		if rule.Desired == AdmitDesiredDelete {
			snap.Entries = append(snap.Entries, AdmitSnapshotEntry{Id: rule.Id, Op: AdmitOpDelete})
			continue
		}
		snap.Entries = append(snap.Entries, AdmitSnapshotEntry{
			Id: rule.Id, Op: AdmitOpUpsert, RouteId: rule.RouteId, Mode: rule.Mode,
			Key: rule.Key, Values: rule.Values, ReleaseTag: rule.ReleaseTag,
			Priority: rule.Priority, Hash: rule.Hash,
		})
	}
	return snap
}

// ApplyAdmitSnapshot 世代不比内存新则整份丢掉。新世代以快照里要生效的规则为准，
// 墓碑和已从快照拿掉的规则都离开内存。hash 没变的规则只保留原值。
func ApplyAdmitSnapshot(memGen int64, memory map[string]string, snap AdmitSnapshot) (map[string]string, int64, bool) {
	if snap.Generation <= memGen {
		return memory, memGen, false
	}
	next := map[string]string{}
	for _, entry := range snap.Entries {
		if entry.Op == AdmitOpDelete || entry.Id == "" {
			continue
		}
		next[entry.Id] = entry.Hash
	}
	return next, snap.Generation, true
}

// FoldAdmitStatus 已生效或已删除要求每个仍在线的实例都确认了当前世代。
// 没有实例确认时保持未生效或删除未生效。返回还没确认的实例。
func FoldAdmitStatus(generation int64, rules []AdmitRule, instances []AdmitInstanceView, now time.Time) ([]AdmitRule, []string) {
	live := make([]AdmitInstanceView, 0, len(instances))
	for _, inst := range instances {
		if inst.InstanceId == "" || now.Sub(inst.SeenAt) > AdmitInstanceFresh {
			continue
		}
		live = append(live, inst)
	}
	var missing []string
	for _, inst := range live {
		if inst.Generation != generation {
			missing = append(missing, inst.InstanceId)
		}
	}
	out := make([]AdmitRule, len(rules))
	for i, rule := range rules {
		out[i] = rule
		out[i].Status = statusFromLive(generation, rule, live)
	}
	return out, missing
}

// AdmitNodeReport 一个网关节点最近一次回报。超过两分钟不再算在线。
type AdmitNodeReport struct {
	Id         string    `json:"id"`
	Generation int64     `json:"generation"`
	SeenAt     time.Time `json:"seen_at"`
	Live       bool      `json:"live"`
	Current    bool      `json:"current"`
}

func SummarizeAdmitNodes(generation int64, instances []AdmitInstanceView, now time.Time) []AdmitNodeReport {
	out := make([]AdmitNodeReport, 0, len(instances))
	for _, inst := range instances {
		if inst.InstanceId == "" || inst.SeenAt.IsZero() {
			continue
		}
		live := now.Sub(inst.SeenAt) <= AdmitInstanceFresh
		out = append(out, AdmitNodeReport{
			Id: inst.InstanceId, Generation: inst.Generation, SeenAt: inst.SeenAt,
			Live: live, Current: live && inst.Generation == generation,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SeenAt.After(out[j].SeenAt) })
	return out
}

func statusFromLive(generation int64, rule AdmitRule, live []AdmitInstanceView) string {
	if len(live) == 0 {
		return AdmitRuleStatus(rule.Desired, rule.Hash, AdmitMemory{})
	}
	allCurrent := true
	match := 0
	stale := 0
	present := 0
	for _, inst := range live {
		if inst.Generation != generation {
			allCurrent = false
		}
		hash, ok := inst.Hashes[rule.Id]
		if !ok {
			continue
		}
		present++
		if hash == rule.Hash {
			match++
		} else {
			stale++
		}
	}
	if rule.Desired == AdmitDesiredDelete {
		if allCurrent && present == 0 {
			return AdmitStatusDeleted
		}
		return AdmitStatusDeletePending
	}
	if allCurrent && match == len(live) && stale == 0 {
		return AdmitStatusEffective
	}
	if !allCurrent || stale > 0 || (match > 0 && match < len(live)) {
		return AdmitStatusUpdatePending
	}
	return AdmitStatusPending
}

// AdmitPurgeIDs 只清理已删除且超过 7 天的记录。调用方不得因此增加世代号。
func AdmitPurgeIDs(rules []AdmitRule, now time.Time) []string {
	var ids []string
	for _, rule := range rules {
		if rule.Desired != AdmitDesiredDelete || rule.DeletedAt == nil || rule.DeletedAt.IsZero() {
			continue
		}
		if now.Sub(*rule.DeletedAt) >= AdmitDeleteKeep {
			ids = append(ids, rule.Id)
		}
	}
	return ids
}

// MatchHeaderStamp 静态 Header 命中后只返回要盖的标签。不选上游。
// 同一路由上优先级高的规则先匹配，一次请求只返回一个值。
func MatchHeaderStamp(route, headerName, headerValue string, rules []AdmitRule) (string, bool) {
	headerName = stringsTrim(headerName)
	headerValue = stringsTrim(headerValue)
	if headerName == "" || headerValue == "" {
		return "", false
	}
	bestPri := -1
	tag := ""
	for _, rule := range rules {
		if rule.Desired == AdmitDesiredDelete || rule.Mode != AdmitModeHeader {
			continue
		}
		if rule.RouteId != route || rule.Key != headerName {
			continue
		}
		if !containsValue(rule.Values, headerValue) {
			continue
		}
		if rule.Priority > bestPri {
			bestPri = rule.Priority
			tag = rule.ReleaseTag
		}
	}
	if tag == "" {
		return "", false
	}
	return tag, true
}

// MatchJwtStamp 本地验签之后，按规则上记下的 claim 匹配。不访问用户中心。
// 同一路由上优先级高的规则先匹配，一次请求只返回一个值。
func MatchJwtStamp(route, claim, claimValue string, rules []AdmitRule) (string, bool) {
	claim = stringsTrim(claim)
	claimValue = stringsTrim(claimValue)
	if claim == "" || claimValue == "" {
		return "", false
	}
	bestPri := -1
	tag := ""
	for _, rule := range rules {
		if rule.Desired == AdmitDesiredDelete || rule.Mode != AdmitModeJWT {
			continue
		}
		if rule.RouteId != route || rule.Key != claim {
			continue
		}
		if !containsValue(rule.Values, claimValue) {
			continue
		}
		if rule.Priority > bestPri {
			bestPri = rule.Priority
			tag = rule.ReleaseTag
		}
	}
	if tag == "" {
		return "", false
	}
	return tag, true
}

func containsValue(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func stringsTrim(s string) string {
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n') {
		j--
	}
	return s[i:j]
}

const (
	admitSyncDone    = "done"
	admitSyncCurrent = "current"
	admitSyncFailed  = "failed"
	admitSyncPending = "pending"
)

// BuildAdmitSyncReadout 把这一轮同步折成四步，给放行名单直接看。不另记一份过程日志。
func BuildAdmitSyncReadout(mode string, generation int64, syncing bool, lastError string, missing []string, effective, unsynced int) AdmitSyncReadout {
	lastError = strings.TrimSpace(lastError)
	mountFailed := lastError != "" && !strings.Contains(lastError, "全部实例确认")
	ackFailed := strings.Contains(lastError, "全部实例确认")
	confirmed := mode != "" && unsynced == 0 && !syncing && lastError == "" && (effective > 0 || generation > 0)
	phase := "waiting"
	headline := "已开始同步，还在等网关确认。确认前名单不会生效。"
	switch {
	case strings.TrimSpace(mode) == "":
		phase = "idle"
		headline = "还没有设置识别方式，暂时不能同步。"
	case mountFailed:
		phase = "mount_failed"
		headline = "名单没有下发到网关，所以还不会生效。"
	case syncing:
		phase = "syncing"
		headline = "正在同步到网关。这一轮结束前，再点也只会提示正在同步。"
	case ackFailed:
		phase = "ack_failed"
		if len(missing) > 0 {
			headline = "还有在线节点没有确认这次名单。"
		} else {
			headline = "名单没生效，是因为没有在线的网关节点确认。"
		}
	case confirmed:
		phase = "confirmed"
		headline = "网关已确认，名单可以生效。"
	case unsynced > 0 && len(missing) > 0:
		phase = "waiting"
		headline = "还有网关节点没有确认这次名单。"
	case unsynced > 0:
		phase = "waiting"
		headline = "网关还没有确认这次名单。"
	default:
		phase = "idle"
		headline = "还没有需要同步的名单。"
	}
	return AdmitSyncReadout{
		Phase: phase, Headline: headline,
		Steps: []AdmitSyncStep{
			admitStepStarted(mode, generation, syncing, lastError),
			admitStepMounted(phase, lastError),
			admitStepAck(phase, lastError, missing),
			admitStepRules(phase, effective, unsynced),
		},
	}
}

func admitStepStarted(mode string, generation int64, syncing bool, lastError string) AdmitSyncStep {
	if strings.TrimSpace(mode) == "" && generation == 0 && !syncing && lastError == "" {
		return AdmitSyncStep{Name: "开始同步", State: admitSyncPending, Text: "还没开始"}
	}
	return AdmitSyncStep{Name: "开始同步", State: admitSyncDone, Text: "已开始"}
}

func admitSyncPlain(lastError string) string {
	switch {
	case strings.Contains(lastError, "全部实例确认"):
		return "网关没有在规定时间内确认这次名单。"
	case strings.Contains(lastError, "回调地址"):
		return "网关还连不上平台，名单下发不了。请联系管理员检查连接。"
	case strings.Contains(lastError, "令牌"), strings.Contains(lastError, "鉴权"):
		return "网关还没有访问凭证，确认不了这次名单。请联系管理员。"
	case strings.Contains(lastError, "部署单元"):
		return "这条入口还没有部署单元，名单下发不了。"
	case lastError != "":
		return "名单没有下发到网关。"
	default:
		return ""
	}
}

func admitStepMounted(phase, lastError string) AdmitSyncStep {
	switch phase {
	case "idle":
		return AdmitSyncStep{Name: "下发网关", State: admitSyncPending, Text: "还没到这一步"}
	case "mount_failed":
		return AdmitSyncStep{Name: "下发网关", State: admitSyncFailed, Text: admitSyncPlain(lastError)}
	default:
		return AdmitSyncStep{Name: "下发网关", State: admitSyncDone, Text: "已下发到网关入口"}
	}
}

func admitStepAck(phase, lastError string, missing []string) AdmitSyncStep {
	switch phase {
	case "idle", "mount_failed":
		return AdmitSyncStep{Name: "网关确认", State: admitSyncPending, Text: "还没到这一步"}
	case "ack_failed":
		text := admitSyncPlain(lastError)
		if len(missing) > 0 {
			text = text + "这些节点还没确认：" + strings.Join(missing, "、")
		}
		return AdmitSyncStep{Name: "网关确认", State: admitSyncFailed, Text: text}
	case "confirmed":
		return AdmitSyncStep{Name: "网关确认", State: admitSyncDone, Text: "网关已确认"}
	default:
		text := "还没有节点确认。节点会自己来拉名单。点刷新看最新结果，不会再开一轮。"
		if len(missing) > 0 {
			text = "这些节点还没确认：" + strings.Join(missing, "、")
		}
		return AdmitSyncStep{Name: "网关确认", State: admitSyncCurrent, Text: text}
	}
}

func admitStepRules(phase string, effective, unsynced int) AdmitSyncStep {
	text := "已生效 " + strconv.Itoa(effective) + " 条，还有 " + strconv.Itoa(unsynced) + " 条没生效"
	switch phase {
	case "confirmed":
		return AdmitSyncStep{Name: "名单状态", State: admitSyncDone, Text: text}
	case "mount_failed", "ack_failed":
		return AdmitSyncStep{Name: "名单状态", State: admitSyncFailed, Text: text + "。原因见上面一步"}
	case "syncing", "waiting":
		return AdmitSyncStep{Name: "名单状态", State: admitSyncCurrent, Text: text}
	default:
		return AdmitSyncStep{Name: "名单状态", State: admitSyncPending, Text: text}
	}
}

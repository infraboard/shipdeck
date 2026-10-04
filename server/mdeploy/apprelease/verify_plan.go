package apprelease

import (
	"strings"
	"time"
)

const SuiteVerifyJobName = "suite_verify"

const (
	NoteNoSuiteLocation      = "无入口"
	NoteSuiteLocationMissing = "还没配套件位置"
	NoteBuildEvidence        = "已有构建证据"
	NotePhaseEvidence        = "已有符合本阶段的证据"
	NoteEvidenceWrongPhase   = "已有证据，但不是这一阶段的"
	NoteMissingCommand       = "契约没有这条命令"
)

// SuiteCheckout 交给测试插件的检出参数。不含命令，不含账号明文。
type SuiteCheckout struct {
	RepoURL  string
	GitRef   string
	Path     string
	Kind     string
	External bool
}

// ResolveSuiteCheckout 按套件位置和这次制品决定克隆哪次提交。
// ownRepo 为所属应用仓库。artifactSHA / artifactRef 来自制品质。locationRef 已填则钉住。
func ResolveSuiteCheckout(kind, locationRepo, locationPath, locationRef, ownRepo, artifactSHA, artifactRef, appBranch string) SuiteCheckout {
	repo := strings.TrimSpace(locationRepo)
	external := SuiteRepoExternal(repo, ownRepo)
	if repo == "" {
		repo = strings.TrimSpace(ownRepo)
	}
	ref := strings.TrimSpace(locationRef)
	if ref == "" && !external {
		ref = strings.TrimSpace(artifactSHA)
		if ref == "" {
			ref = strings.TrimSpace(artifactRef)
		}
		if ref == "" {
			ref = strings.TrimSpace(appBranch)
		}
	}
	path := strings.TrimSpace(locationPath)
	return SuiteCheckout{
		RepoURL:  repo,
		GitRef:   ref,
		Path:     path,
		Kind:     strings.ToLower(strings.TrimSpace(kind)),
		External: external,
	}
}

// TrackTargetMode 没有发布阶段时，gray 打候选，其余读作正式、打公网入口。
func TrackTargetMode(step TRACK_STEP) string {
	return TrackTargetModeForPhase("", step)
}

// TrackTargetModeForPhase 预发打预发入口，灰度打候选，正式打公网。旧单没有阶段时沿用轨上的 step。
func TrackTargetModeForPhase(phase string, step TRACK_STEP) string {
	switch RELEASE_PHASE(strings.ToLower(strings.TrimSpace(phase))) {
	case RELEASE_PHASE_PRE:
		return "pre"
	case RELEASE_PHASE_GRAY:
		return "candidate"
	case RELEASE_PHASE_FORMAL:
		return "public"
	}
	normalized, err := NormalizeTrackStep(step)
	if err == nil {
		switch normalized {
		case TRACK_STEP_PRE:
			return "pre"
		case TRACK_STEP_GRAY:
			return "candidate"
		}
	}
	return "public"
}

// VerifyAccountEnvType 回归账号按环境类型取绑定。生产用生产，预发用预发，其余用测试。
func VerifyAccountEnvType(envType string) string {
	switch strings.ToLower(strings.TrimSpace(envType)) {
	case "prod":
		return "prod"
	case "pre":
		return "pre"
	default:
		return "test"
	}
}

// NormalizeSuiteRepo 用来判断两个地址是不是同一个仓库。去掉末尾斜杠和 .git，不改克隆时用的原文。
func NormalizeSuiteRepo(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, "/")
	if strings.HasSuffix(strings.ToLower(s), ".git") {
		s = s[:len(s)-4]
	}
	return strings.ToLower(s)
}

// SuiteRepoExternal 位置上写了仓库，且和所属应用不是同一个地址。空仓库表示就在应用仓库里。
func SuiteRepoExternal(locationRepo, ownRepo string) bool {
	repo := strings.TrimSpace(locationRepo)
	if repo == "" {
		return false
	}
	return NormalizeSuiteRepo(repo) != NormalizeSuiteRepo(ownRepo)
}

// ExternalSuiteGroupKey 同一阶段、同一条轨里，外部仓库按地址、目录和钉住的 ref 合并成一次运行。
func ExternalSuiteGroupKey(repo, path, ref string) string {
	return strings.Join([]string{
		NormalizeSuiteRepo(repo),
		strings.Trim(strings.TrimSpace(path), "/"),
		strings.TrimSpace(ref),
	}, "\n")
}

// ExternalSuiteSubjectKey 外部套件这一次运行的主体名。同一地址得到同一个名字，方便再次运行对上上一轮。
func ExternalSuiteSubjectKey(repo, path, ref string) string {
	base := NormalizeSuiteRepo(repo)
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	if base == "" {
		base = "suite"
	}
	parts := []string{"ext", base}
	if p := strings.Trim(strings.TrimSpace(path), "/"); p != "" && p != "." {
		parts = append(parts, strings.ReplaceAll(p, "/", "-"))
	}
	if r := strings.TrimSpace(ref); r != "" {
		parts = append(parts, r)
	}
	return strings.Join(parts, ":")
}

// TrackSuiteOwner 功能、接口在服务上；端到端、集成、压测、安全在应用上。
func TrackSuiteOwner(trackKey string) string {
	switch strings.ToLower(strings.TrimSpace(trackKey)) {
	case string(TRACK_KEY_FUNCTIONAL), string(TRACK_KEY_API):
		return "service"
	default:
		return "application"
	}
}

// MemberSuiteGap 成员没配这种套件、且不会因此让整行必选时，记「无入口」。
// 核心成员让接口、端到端、集成、压测、安全在没位置时仍然必选，这时不记「无入口」。
func MemberSuiteGap(trackKey, criticality string, located bool) string {
	if located || memberRequiresSuite(trackKey, criticality) {
		return ""
	}
	return NoteNoSuiteLocation
}

// MemberRequiresSuite 这个成员没配位置时，整行必须停在待完成，不能当成无入口放过。
func MemberRequiresSuite(trackKey, criticality string, located bool) bool {
	return !located && memberRequiresSuite(trackKey, criticality)
}

func memberRequiresSuite(trackKey, criticality string) bool {
	if strings.ToLower(strings.TrimSpace(criticality)) != "critical" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(trackKey)) {
	case string(TRACK_KEY_API), string(TRACK_KEY_E2E), string(TRACK_KEY_INTEGRATION), string(TRACK_KEY_LOADTEST), string(TRACK_KEY_SECURITY):
		return true
	default:
		return false
	}
}

// AcceptedEvidenceNote 成功证据打在构建期还是打在本阶段。
func AcceptedEvidenceNote(payload map[string]any) string {
	if evidenceEnvironment(payload) == "" {
		return NoteBuildEvidence
	}
	return NotePhaseEvidence
}

// MissingVerifyCommand 契约没有这条命令。这种结果不执行，也不把轨判失败。
func MissingVerifyCommand(summary string) bool {
	summary = strings.TrimSpace(summary)
	return strings.Contains(summary, NoteMissingCommand) || strings.Contains(summary, "verify.yaml has no command")
}

func evidenceEnvironment(payload map[string]any) string {
	if payload == nil {
		return ""
	}
	v, _ := payload["environment_id"].(string)
	return strings.TrimSpace(v)
}

// PhaseEntryMember 这一阶段某个发版成员有没有入口。没有端口的成员不参与入口。
type PhaseEntryMember struct {
	Name string
	Port *int
	URL  string
}

// PublicEntryRequired 有端口、并且这一阶段的单元有南北向入口时，才要求访问地址。
// 没有端口的，以及没有对外服务的，不参与入口。
func PublicEntryRequired(port *int, serving bool) bool {
	return serving && port != nil && *port > 0
}

// MissingPhaseEntries 有端口、但这一阶段没有地址的成员。没有端口的不参与。
func MissingPhaseEntries(members []PhaseEntryMember) []string {
	var missing []string
	seen := map[string]struct{}{}
	for _, member := range members {
		if member.Port == nil || *member.Port <= 0 {
			continue
		}
		if strings.TrimSpace(member.URL) != "" {
			continue
		}
		name := strings.TrimSpace(member.Name)
		if name == "" {
			name = "未命名服务"
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		missing = append(missing, name)
	}
	return missing
}

// TrackNeedsDeployedURL 功能测试默认认构建证据。契约若写了 needs_url，由插件对着环境再跑。
// 接口、端到端、集成、压测、安全默认要打已部署入口。
func TrackNeedsDeployedURL(trackKey string) bool {
	switch strings.ToLower(strings.TrimSpace(trackKey)) {
	case string(TRACK_KEY_FUNCTIONAL):
		return false
	default:
		return true
	}
}

// MiscKindForTrack security 写成 dast，其余与轨 key 相同。
func MiscKindForTrack(trackKey string) string {
	switch strings.ToLower(strings.TrimSpace(trackKey)) {
	case string(TRACK_KEY_SECURITY):
		return "dast"
	default:
		return strings.ToLower(strings.TrimSpace(trackKey))
	}
}

func finishTrackRun(run *TrackRun) {
	if run == nil || run.FinishedAt != nil {
		return
	}
	now := time.Now()
	run.FinishedAt = &now
}

// SettleRunningRun 把还在跑的记录收成通过或失败。任务还没结束、也还没有本阶段证据时保持 running。
func SettleRunningRun(run TrackRun, taskComplete, taskOK bool, evidenceNote, failNote string) (TrackRun, bool) {
	if run.Status != "running" {
		return run, false
	}
	if note := strings.TrimSpace(evidenceNote); note != "" {
		run.Status = "passed"
		run.Note = note
		finishTrackRun(&run)
		return run, true
	}
	if !taskComplete {
		return run, false
	}
	if MissingVerifyCommand(failNote) {
		run.Status = "not_run"
		run.Note = NoteMissingCommand
		finishTrackRun(&run)
		return run, true
	}
	run.Status = "failed"
	finishTrackRun(&run)
	note := ShortVerifyNote(failNote)
	if note == "" {
		if taskOK {
			note = "跑完了，但没有本阶段的成功证据"
		} else {
			note = "验证没有跑完"
		}
	}
	run.Note = note
	return run, true
}

// ShortVerifyNote 把插件摘要收成轨上能看的一句。不带命令，也不带账号。
func ShortVerifyNote(summary string) string {
	summary = strings.TrimSpace(summary)
	switch {
	case summary == "":
		return ""
	case strings.Contains(summary, "还没有这一阶段的入口地址"):
		return "还没有这一阶段的入口地址"
	case strings.Contains(summary, "missing verify account"):
		return "缺回归账号"
	}
	runes := []rune(summary)
	if len(runes) > 80 {
		return string(runes[:80])
	}
	return summary
}

// EvidenceMatchesTrack 本阶段是否承认这条 misc 证据。
// needsURL 为假时，没有环境的构建期成功证据也算。
// 预发或灰度的记录不能当成正式通过。
func EvidenceMatchesTrack(miscKind, environmentID, phase string, payload map[string]any, wantKind, wantEnv, wantPhase string, needsURL bool) bool {
	if !strings.EqualFold(strings.TrimSpace(miscKind), MiscKindForTrack(wantKind)) {
		return false
	}
	gotEnv := strings.TrimSpace(environmentID)
	gotPhase := ""
	if payload != nil {
		if v, ok := payload["environment_id"].(string); ok && strings.TrimSpace(v) != "" {
			gotEnv = strings.TrimSpace(v)
		}
		if v, ok := payload["phase"].(string); ok {
			gotPhase = strings.TrimSpace(v)
		}
	}
	if gotPhase == "" || gotPhase == string(TRACK_STEP_STAGE) {
		gotPhase = string(TRACK_STEP_FORMAL)
	}
	wantPhase = strings.TrimSpace(wantPhase)
	if wantPhase == "" || wantPhase == string(TRACK_STEP_STAGE) {
		wantPhase = string(TRACK_STEP_FORMAL)
	}
	if !strings.EqualFold(gotPhase, wantPhase) {
		return false
	}
	if !needsURL {
		if gotEnv == "" {
			return true
		}
	}
	return gotEnv != "" && gotEnv == strings.TrimSpace(wantEnv)
}

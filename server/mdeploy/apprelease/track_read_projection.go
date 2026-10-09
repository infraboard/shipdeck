package apprelease

// 读路径「验证轨」投影（一职责一入口 ✓）。
//
// 为什么要有它（实测 ✓，2026-10-08）：一次发版单详情响应 236.9 KB，其中
//
//	stages[1].tracks（**非焦点**阶段）  174.8 KB  ← 占 74% ✗
//	runs[]                              186 条     ← 只渲染其中 35 条 / 55.6 KB ✗
//
// 而模板里阶段卡体只渲染**焦点阶段**（`v-for="(record, idx) in [selectedStage]"` ✓）、
// 每条轨只渲染**每个主体最新一条未作废运行** ✓ ⇒ 绝大部分字节前端从不渲染 ✗。
//
// 语义（**与既有判据同源 ✓，不新造规则 ✗**）：
//   - 「每个主体最新一条未作废运行」= 后端 `latestRunStatus` / `subjectRunPassed`
//     （`impl/verify_run.go` ✓）= 前端 `latestTrackRuns`（`ApplicationReleaseDetailPage.vue` ✓）
//     = 设计 §580「同一条轨只追加运行。失败也留。**办结看每个主体最新一条未作废的运行**」✓。
//   - 旧运行**仍然追加保存在库里** ✓（§580「失败也留」✓）；「只供回看」（§570 ✓）改由
//     只读历史接口按需取 ✓，不在详情首屏里下水 ✗。
//
// 注意：本文件只做**读时的响应投影** ✓，不改写库里的 runs ✗ ——
// `SetStageTracks` 是「整表替换」但会用 `tracks[i].Runs = old.Runs` 从库里取回运行记录 ✓
// （`impl/apprelease.go` ✓），所以投影不会让运行历史丢失 ✓。

// TrackReadProjection 详情读投影的结果。
type TrackReadProjection struct {
	// Stages 投影后的阶段副本（**只有 FocusStageKey 那个带 tracks / phases[].tracks**）。
	Stages []ReleaseStage
	// FocusStageKey 本次下发验证轨的阶段。
	FocusStageKey string
	// Folded 焦点阶段的验证轨是否被折叠过（= 库里有更多运行，前端应给「历次运行」入口）。
	Folded bool
}

// ProjectTrackReads 把发版单阶段投影成「详情首屏需要的验证轨」：
//   - 只有 focusStageKey 那个阶段下发验证轨（模板只渲染焦点阶段 ✓）；
//   - 焦点阶段的每条轨只留「每个主体最新一条未作废运行」；
//   - 非焦点阶段连**已废弃**的 `phases[].tracks` 也一起收起来（避免历史载体把字节又带回来 ✗）。
//
// 注意 `phases[].tracks` 只折叠 runs、保留轨道本身：`phaseOpenBlock` 读的是
// `track.required` / `track.status`（不是 runs ✓），所以折叠不影响它的判断 ✓。
//
// 返回的是**副本** ✓：调用方手里的 rel 不被改写（写路径仍拿完整数据 ✓）。
func ProjectTrackReads(stages []ReleaseStage, focusStageKey string) TrackReadProjection {
	if len(stages) == 0 {
		return TrackReadProjection{}
	}
	out := TrackReadProjection{
		Stages:        make([]ReleaseStage, len(stages)),
		FocusStageKey: focusStageKey,
	}
	copy(out.Stages, stages)
	for i := range out.Stages {
		if out.Stages[i].StageKey != focusStageKey {
			out.Stages[i].Tracks = nil
			out.Stages[i].Phases = foldPhaseTracks(out.Stages[i].Phases, true)
			continue
		}
		folded, dropped := FoldTrackRunHistory(out.Stages[i].Tracks)
		out.Stages[i].Tracks = folded
		out.Stages[i].Phases = foldPhaseTracks(out.Stages[i].Phases, false)
		if dropped {
			out.Folded = true
		}
	}
	return out
}

// LatestRunPerSubject 只保留每个主体**最后一条未作废**的运行，并保持原有先后顺序。
//
// 主体为空（`subject` 缺省）的运行视为各自独立的一条：后端 `latestRunStatus` 只在
// 主体匹配时取用 ⇒ 无需为它们去重（保留全部，按主体取用时取不到它们）。
func LatestRunPerSubject(runs []TrackRun) []TrackRun {
	if len(runs) == 0 {
		return nil
	}
	lastIdx := map[string]int{}
	for i := range runs {
		if runs[i].Superseded || runs[i].Subject == "" {
			continue
		}
		lastIdx[runs[i].Subject] = i
	}
	out := make([]TrackRun, 0, len(runs))
	for i := range runs {
		run := runs[i]
		if run.Superseded {
			continue
		}
		if run.Subject == "" {
			out = append(out, run)
			continue
		}
		if lastIdx[run.Subject] == i {
			out = append(out, run)
		}
	}
	return out
}

// FoldTrackRunHistory 返回（折叠后的轨副本 ✓，是否真的丢了运行 ✓）——
// **折叠规则的唯一实现** ✓：详情读投影与「切焦点按需取」都走它（不各写一份 ✗）。
// 轨道自身的 status / required / note / decided_* 一律保留 ✓（它们不是运行记录）。
func FoldTrackRunHistory(tracks []ReleaseStageTrack) ([]ReleaseStageTrack, bool) {
	if len(tracks) == 0 {
		return nil, false
	}
	out := make([]ReleaseStageTrack, len(tracks))
	copy(out, tracks)
	dropped := false
	for i := range out {
		full := len(out[i].Runs)
		out[i].Runs = LatestRunPerSubject(out[i].Runs)
		if len(out[i].Runs) < full {
			dropped = true
		}
	}
	return out, dropped
}

// foldPhaseTracks 处理**已废弃**的 `phases[].tracks`：
//   - drop=true（非焦点阶段）⇒ 整个收起来，不占详情字节；
//   - drop=false（焦点阶段）⇒ 只折叠 runs、**保留轨道本身** —— `phaseOpenBlock` 读的是
//     `track.required` / `track.status`（不是 runs ✓），折叠不影响它的判断 ✓。
func foldPhaseTracks(phases []ReleasePhase, drop bool) []ReleasePhase {
	if len(phases) == 0 {
		return phases
	}
	out := make([]ReleasePhase, len(phases))
	copy(out, phases)
	for i := range out {
		if drop {
			out[i].Tracks = nil
			continue
		}
		out[i].Tracks, _ = FoldTrackRunHistory(out[i].Tracks)
	}
	return out
}

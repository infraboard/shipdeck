package impl

import (
	"strings"
	"testing"
)

// 会话正在灰度阶段 ⇒ 不据此下结论（返回空串，由原有判据继续）。
func TestGrayLinkPhaseMessageInGrayPhase(t *testing.T) {
	if got := grayLinkPhaseMessage("gray", []string{"pre", "gray", "formal"}, []string{"pre"}); got != "" {
		t.Fatalf("灰度阶段不应产出阶段说明，got %q", got)
	}
}

// 旧会话没记阶段 ⇒ 不据此下结论（防误报"没有灰度"）。
func TestGrayLinkPhaseMessageLegacySessionWithoutPhase(t *testing.T) {
	if got := grayLinkPhaseMessage("", []string{"pre", "gray", "formal"}, nil); got != "" {
		t.Fatalf("阶段信息不足时不应下结论，got %q", got)
	}
}

// 真实故障复现（2026-10-08）：会话已进正式、白名单按设计清理，
// 但 gray_link 仍报"插件还没确认" ⇒ 用户以为是插件坏了。
func TestGrayLinkPhaseMessageFinishedGrayPhase(t *testing.T) {
	got := grayLinkPhaseMessage("formal", []string{"pre", "gray", "formal"}, []string{"pre", "gray"})
	if got == "" {
		t.Fatal("已离开灰度阶段必须说明链路已关闭，不能沿用'插件没确认'")
	}
	if !strings.Contains(got, "灰度阶段已结束") {
		t.Fatalf("说明应点明灰度已结束，got %q", got)
	}
}

// 本场发布没有灰度阶段 ⇒ 说明"没有灰度白名单可测"。
func TestGrayLinkPhaseMessageNoGrayPhase(t *testing.T) {
	got := grayLinkPhaseMessage("formal", []string{"formal"}, nil)
	if !strings.Contains(got, "没有灰度阶段") {
		t.Fatalf("无灰度阶段应如实说明，got %q", got)
	}
}

// 还没到灰度（如预发）⇒ 说明"尚未进入灰度"。
func TestGrayLinkPhaseMessageBeforeGrayPhase(t *testing.T) {
	got := grayLinkPhaseMessage("pre", []string{"pre", "gray", "formal"}, nil)
	if !strings.Contains(got, "尚未进入灰度") {
		t.Fatalf("未进入灰度应如实说明，got %q", got)
	}
}

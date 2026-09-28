package airesource

import "strings"

// MergePlatformIntoBaselines 代码内置 ∪ 平台覆盖（同 key 平台赢）。
func MergePlatformIntoBaselines(builtin, platform []*Resource) []*Resource {
	overlayByKey := map[string]*Resource{}
	for _, o := range platform {
		if o == nil {
			continue
		}
		overlayByKey[o.MergeKey()] = o
	}
	seen := map[string]struct{}{}
	out := make([]*Resource, 0, len(builtin)+len(platform))
	for _, b := range builtin {
		if b == nil || !b.Enabled {
			continue
		}
		if o := overlayByKey[b.MergeKey()]; o != nil {
			if !o.Enabled && IsSafetyFloor(b.Kind, b.Audience, b.LogicalName) {
				out = append(out, b)
			} else {
				out = append(out, o)
			}
		} else {
			out = append(out, b)
		}
		seen[b.MergeKey()] = struct{}{}
	}
	for _, o := range platform {
		if o == nil || !o.Enabled {
			continue
		}
		if _, ok := seen[o.MergeKey()]; ok {
			continue
		}
		out = append(out, o)
	}
	return out
}

// ComposeHits 三层合并：内置 → 平台 → 空间（空间赢）。
func ComposeHits(builtin, platform, space []*Resource, audience, kind, query string, includeBody bool) []*Hit {
	return MergeHits(MergePlatformIntoBaselines(builtin, platform), space, audience, kind, query, includeBody)
}

// AppendPeerTitles 指定工种时补上其它工种标题（无正文），避免完全看不见邻工种手册。
func AppendPeerTitles(builtin, platform, space []*Resource, audience, kind, query string, primary []*Hit) []*Hit {
	audience = strings.TrimSpace(audience)
	if audience == "" || audience == AudienceAll {
		return primary
	}
	seen := map[string]struct{}{}
	for _, h := range primary {
		if h == nil {
			continue
		}
		seen[h.Kind+"/"+h.LogicalName+"/"+h.Audience] = struct{}{}
	}
	merged := MergePlatformIntoBaselines(builtin, platform)
	for _, other := range JobAudiences() {
		if other == audience {
			continue
		}
		for _, h := range MergeHits(merged, space, other, kind, query, false) {
			if h == nil || h.Audience == AudienceAll || !h.Enabled {
				continue
			}
			key := h.Kind + "/" + h.LogicalName + "/" + h.Audience
			if _, ok := seen[key]; ok {
				continue
			}
			h.Body = ""
			h.BodyElided = true
			seen[key] = struct{}{}
			primary = append(primary, h)
		}
	}
	return primary
}

func MergeHits(baselines, overlays []*Resource, audience, kind, query string, includeBody bool) []*Hit {
	overlayByKey := map[string]*Resource{}
	for _, o := range overlays {
		if o == nil {
			continue
		}
		overlayByKey[o.MergeKey()] = o
	}

	seen := map[string]struct{}{}
	out := make([]*Hit, 0, len(baselines)+len(overlays))

	for _, b := range baselines {
		if b == nil {
			continue
		}
		if kind != "" && b.Kind != kind {
			continue
		}
		if !MatchesAudienceFilter(b.Audience, audience) {
			continue
		}
		h := hitFromBaseline(b)
		if o := overlayByKey[b.MergeKey()]; o != nil {
			if !o.Enabled && IsSafetyFloor(b.Kind, b.Audience, b.LogicalName) {
				// 全员底线忽略停用覆盖，继续用基线。
			} else {
				applyOverlay(h, o)
			}
		}
		if !matchQuery(h, query) {
			continue
		}
		if !includeBody {
			h.Body = ""
		}
		seen[b.MergeKey()] = struct{}{}
		out = append(out, h)
	}

	for _, o := range overlays {
		if o == nil {
			continue
		}
		if kind != "" && o.Kind != kind {
			continue
		}
		if !MatchesAudienceFilter(o.Audience, audience) {
			continue
		}
		if _, ok := seen[o.MergeKey()]; ok {
			continue
		}
		h := hitFromOverlay(o)
		if !matchQuery(h, query) {
			continue
		}
		if !includeBody {
			h.Body = ""
		}
		out = append(out, h)
	}
	return out
}

func hitFromBaseline(b *Resource) *Hit {
	builtinID := BaselineID(b.Kind, b.Audience, b.LogicalName)
	h := &Hit{
		ID:            b.ID,
		OwnerScope:    OwnerScopeRole,
		Kind:          b.Kind,
		LogicalName:   b.LogicalName,
		Audience:      b.Audience,
		Consume:       b.Consume,
		GrantHint:     b.GrantHint,
		Title:         b.Title,
		Body:          b.Body,
		Revision:      b.Revision,
		Enabled:       b.Enabled,
		Overridden:    false,
		BaselineID:    builtinID,
		BaselineTitle: b.Title,
	}
	if builtin := BaselineByID(builtinID); builtin != nil {
		h.BaselineTitle = builtin.Title
	} else if IsPlatformResource(b) {
		h.BaselineID = ""
	}
	if IsPlatformResource(b) {
		h.PlatformEdited = true
		h.PlatformID = b.ID
	}
	return h
}

func applyOverlay(h *Hit, o *Resource) {
	h.ID = o.ID
	h.OwnerScope = OwnerScopeNamespace
	h.Namespace = o.Namespace
	h.Title = o.Title
	h.Body = o.Body
	h.Consume = o.Consume
	h.GrantHint = o.GrantHint
	h.Revision = o.Revision
	h.Enabled = o.Enabled
	h.Overridden = true
	h.OverlayID = o.ID
}

func hitFromOverlay(o *Resource) *Hit {
	return &Hit{
		ID:          o.ID,
		OwnerScope:  OwnerScopeNamespace,
		Namespace:   o.Namespace,
		Kind:        o.Kind,
		LogicalName: o.LogicalName,
		Audience:    o.Audience,
		Consume:     o.Consume,
		GrantHint:   o.GrantHint,
		Title:       o.Title,
		Body:        o.Body,
		Revision:    o.Revision,
		Enabled:     o.Enabled,
		Overridden:  false,
		OverlayID:   o.ID,
	}
}

func FindHit(hits []*Hit, id string) *Hit {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	for _, h := range hits {
		if h == nil {
			continue
		}
		if h.ID == id || h.BaselineID == id || h.PlatformID == id || h.OverlayID == id {
			return h
		}
	}
	return nil
}

func matchQuery(h *Hit, query string) bool {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" || h == nil {
		return true
	}
	blob := strings.ToLower(h.Title + "\n" + h.Body + "\n" + h.Kind + " " + h.Audience)
	return strings.Contains(blob, q)
}

package deploystats

import "math"

// ClassifyHealth 窗口内异常规则（无模型）。基线算不出时只用绝对阈值。
func ClassifyHealth(window, baseline Counters) (HEALTH, string) {
	failRate := window.FailRate()
	rbRate := window.RollbackRate()
	baseFail := baseline.FailRate()
	if window.Failed >= 3 && failRate != nil {
		thr := 0.10
		if baseFail != nil {
			thr = math.Max(0.10, 2*(*baseFail))
		}
		if *failRate > thr {
			return HEALTH_ABNORMAL, "失败次数偏高"
		}
	}
	if window.RollbackSuccess >= 2 && rbRate != nil && *rbRate > 0.15 {
		return HEALTH_ABNORMAL, "回滚偏多"
	}
	if baseline.ForwardTerminal >= 5 && window.ForwardTerminal >= baseline.ForwardTerminal*2 &&
		window.ForwardTerminal >= 10 {
		return HEALTH_BUSY, "部署明显多于上一窗口"
	}
	return HEALTH_STEADY, ""
}

func FillTrend(fromDate, toDate string, byDate map[string]Counters) []DayPoint {
	out := make([]DayPoint, 0, 32)
	if fromDate == "" || toDate == "" {
		return out
	}
	cur := fromDate
	for i := 0; i < 400; i++ {
		c := byDate[cur]
		out = append(out, DayPoint{Date: cur, Counters: c})
		if cur >= toDate {
			break
		}
		next, err := nextDate(cur)
		if err != nil {
			break
		}
		cur = next
	}
	return out
}

func nextDate(ymd string) (string, error) {
	t, err := parseDate(ymd)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02"), nil
}

func AttachTop(parentKey func(*NamedRow) string, parents, children []*NamedRow, limit int) {
	if limit <= 0 {
		limit = 5
	}
	buckets := map[string][]*NamedRow{}
	for _, c := range children {
		if c == nil {
			continue
		}
		k := parentKey(c)
		buckets[k] = append(buckets[k], c)
	}
	for _, p := range parents {
		if p == nil {
			continue
		}
		items := buckets[p.Key]
		if len(items) > limit {
			items = items[:limit]
		}
		p.Apps = items
	}
}

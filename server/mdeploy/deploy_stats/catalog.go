package deploystats

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type Catalog struct {
	Windows            []*catalog.Option `json:"windows"`
	Sorts              []*catalog.Option `json:"sorts"`
	Health             []*catalog.Option `json:"health"`
	DefaultWindow      string            `json:"default_window"`
	DefaultSort        string            `json:"default_sort"`
	IdleAfterDays      int               `json:"idle_after_days"`
	RankingLimit       int               `json:"ranking_limit"`
	AppsTopLimit       int               `json:"apps_top_limit"`
	CompareTrendLimit  int               `json:"compare_trend_limit"`
	CompareTrendMetric string            `json:"compare_trend_metric"`
}

func DefaultCatalog() *Catalog {
	return &Catalog{
		DefaultWindow:      string(WINDOW_DEFAULT),
		DefaultSort:        string(SORT_DEFAULT),
		IdleAfterDays:      14,
		RankingLimit:       100,
		AppsTopLimit:       5,
		CompareTrendLimit:  5,
		CompareTrendMetric: "forward_terminal",
		Windows: []*catalog.Option{
			catalog.Opt(string(WINDOW_1D), "当天", catalog.Hint("热路径，约 3 分钟延迟")),
			catalog.Opt(string(WINDOW_7D), "近 7 天"),
			catalog.Opt(string(WINDOW_30D), "近 30 天"),
			catalog.Opt(string(WINDOW_90D), "近 90 天"),
		},
		Sorts: []*catalog.Option{
			catalog.Opt(string(SORT_DEPLOYS), "本期部署"),
			catalog.Opt(string(SORT_FAIL), "失败次数"),
			catalog.Opt(string(SORT_ROLLBACK), "回滚率"),
			catalog.Opt(string(SORT_UNITS), "单元数"),
			catalog.Opt(string(SORT_IDLE), "最久未成功部署"),
		},
		Health: []*catalog.Option{
			catalog.Opt(string(HEALTH_ABNORMAL), "异常", catalog.Color("orangered"),
				catalog.Desc("失败偏高或回滚偏多")),
			catalog.Opt(string(HEALTH_BUSY), "忙碌", catalog.Color("arcoblue"),
				catalog.Desc("部署明显多于基线但未达异常")),
			catalog.Opt(string(HEALTH_STEADY), "平稳", catalog.Color("green")),
		},
	}
}

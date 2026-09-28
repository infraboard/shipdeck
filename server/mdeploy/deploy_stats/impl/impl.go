package impl

import (
	"context"
	"strings"
	"time"

	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/mcron"
	"github.com/rs/zerolog"
	"golang.org/x/sync/singleflight"
)

func init() {
	ioc.Controller().Registry(&ServiceImpl{
		Timezone:             "Asia/Shanghai",
		HotTTLSeconds:        180,
		ColdTTLSeconds:       1800,
		IdleAfterDays:        14,
		RetentionDailyMonths: 25,
		SealCron:             "0 25 0 * * *",
		SealRetryCron:        "0 30 1,6 * * *",
		PurgeCron:            "0 40 3 * * *",
		BackfillDays:         90,
		RankingLimit:         100,
		AppsTopLimit:         5,
		CompareTrendLimit:    5,
	})
}

var _ deploystats.Service = (*ServiceImpl)(nil)

type ServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
	sf  singleflight.Group

	Timezone             string `json:"timezone" toml:"timezone"`
	HotTTLSeconds        int    `json:"hot_ttl_seconds" toml:"hot_ttl_seconds"`
	ColdTTLSeconds       int    `json:"cold_ttl_seconds" toml:"cold_ttl_seconds"`
	IdleAfterDays        int    `json:"idle_after_days" toml:"idle_after_days"`
	RetentionDailyMonths int    `json:"retention_daily_months" toml:"retention_daily_months"`
	SealCron             string `json:"seal_cron" toml:"seal_cron"`
	SealRetryCron        string `json:"seal_retry_cron" toml:"seal_retry_cron"`
	PurgeCron            string `json:"purge_cron" toml:"purge_cron"`
	BackfillDays         int    `json:"backfill_days" toml:"backfill_days"`
	RankingLimit         int    `json:"ranking_limit" toml:"ranking_limit"`
	AppsTopLimit         int    `json:"apps_top_limit" toml:"apps_top_limit"`
	CompareTrendLimit    int    `json:"compare_trend_limit" toml:"compare_trend_limit"`
}

func (i *ServiceImpl) Name() string { return deploystats.APP_NAME }

func (i *ServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if strings.TrimSpace(i.Timezone) == "" {
		i.Timezone = "Asia/Shanghai"
	}
	if i.HotTTLSeconds <= 0 {
		i.HotTTLSeconds = 180
	}
	if i.ColdTTLSeconds <= 0 {
		i.ColdTTLSeconds = 1800
	}
	if i.IdleAfterDays <= 0 {
		i.IdleAfterDays = 14
	}
	if i.RetentionDailyMonths <= 0 {
		i.RetentionDailyMonths = 25
	}
	if i.RankingLimit <= 0 {
		i.RankingLimit = 100
	}
	if i.AppsTopLimit <= 0 {
		i.AppsTopLimit = 5
	}
	if i.CompareTrendLimit <= 0 {
		i.CompareTrendLimit = 5
	}
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&deploystats.DailyFact{}, &deploystats.OccupancyDaily{}); err != nil {
			i.log.Error().Err(err).Msg("auto migrate deploy stats tables failed")
			return err
		}
	}
	if i.SealCron != "" {
		_, _ = mcron.Get().AddFunc(i.SealCron, func() {
			i.sealYesterday(context.Background())
		})
	}
	if i.SealRetryCron != "" {
		_, _ = mcron.Get().AddFunc(i.SealRetryCron, func() {
			i.sealYesterday(context.Background())
		})
	}
	if i.PurgeCron != "" {
		_, _ = mcron.Get().AddFunc(i.PurgeCron, func() {
			if err := i.PurgeDaily(context.Background()); err != nil {
				i.log.Warn().Err(err).Msg("purge deploy stats daily failed")
			}
		})
	}
	go i.backfillRecent()
	return nil
}

func (i *ServiceImpl) Catalog() *deploystats.Catalog {
	c := deploystats.DefaultCatalog()
	c.IdleAfterDays = i.IdleAfterDays
	c.RankingLimit = i.RankingLimit
	c.AppsTopLimit = i.AppsTopLimit
	c.CompareTrendLimit = i.CompareTrendLimit
	return c
}

func (i *ServiceImpl) loc() *time.Location {
	return deploystats.LoadLocation(i.Timezone)
}

func (i *ServiceImpl) backfillRecent() {
	if i.BackfillDays <= 0 {
		return
	}
	time.Sleep(3 * time.Second)
	loc := i.loc()
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	for d := i.BackfillDays; d >= 1; d-- {
		day := today.AddDate(0, 0, -d).Format("2006-01-02")
		if err := i.SealDay(context.Background(), day); err != nil {
			i.log.Warn().Err(err).Str("day", day).Msg("backfill seal day failed")
		}
	}
}

func (i *ServiceImpl) sealYesterday(ctx context.Context) {
	loc := i.loc()
	now := time.Now().In(loc)
	yesterday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -1)
	if err := i.SealDay(ctx, yesterday.Format("2006-01-02")); err != nil {
		i.log.Warn().Err(err).Msg("seal yesterday failed")
	}
}

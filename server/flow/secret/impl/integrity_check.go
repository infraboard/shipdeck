package impl

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	secretintegrity "github.com/infraboard/shipdeck/server/flow/secret/integrity"

	"github.com/infraboard/shipdeck/server/flow/secret/storage"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// 密钥存储完整性巡检。
//
// 为什么需要：dev Vault 数据丢失过一次，结果 **22 条密钥记录里只有极少数还有数据**，
// 而故障在**完全无关的功能**（灰度白名单）里以 `vault 路径不存在` 出现 —— 延迟、难关联。
// "记录还在、数据没了"这种漂移必须由**平台主动发现**，而不是等某个功能偶然踩到。
//
// 与"平台记录必须反映现实"这条主线同源（副本数回写、装后对账都是同一类）。

// integrityInterval 巡检周期（环境变量 SECRET_INTEGRITY_INTERVAL，默认 30 分钟）。
//
// 巡检要逐条读存储，周期太短会给密钥库带来无谓压力；默认 30 分钟足够发现"数据丢了"。
func integrityInterval() time.Duration {
	if v := strings.TrimSpace(os.Getenv("SECRET_INTEGRITY_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= 5*time.Second {
			return d
		}
	}
	return 30 * time.Minute
}

// startIntegrityCheck 启动巡检（延迟起步，避开启动竞争）。
func (i *SecretServiceImpl) startIntegrityCheck() {
	interval := integrityInterval()
	i.log.Info().Dur("interval", interval).Msg("secret storage integrity check started")
	go func() {
		time.Sleep(45 * time.Second)
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			i.checkSecretStorageIntegrity(ctx)
			cancel()
			time.Sleep(interval)
		}
	}()
}

// checkSecretStorageIntegrity 跑一轮巡检：逐条读存储，汇总"记录在、数据无"的缺口。
func (i *SecretServiceImpl) checkSecretStorageIntegrity(ctx context.Context) {
	if i.store == nil {
		return
	}
	records := []secret.Secret{}
	// 只查未删除的记录（已删除的密钥本来就不该在存储里）
	if err := datasource.DBFromCtx(ctx).Model(&secret.Secret{}).Find(&records).Error; err != nil {
		i.log.Warn().Err(err).Msg("integrity check: 读取密钥记录失败")
		return
	}

	probes := make([]secretintegrity.ProbeResult, 0, len(records))
	unavailable := 0
	for idx := range records {
		rec := records[idx]
		engine := strings.TrimSpace(string(rec.StoragePolicy.Engine))
		ref := strings.TrimSpace(rec.StoragePolicy.EngineRef)
		item := secretintegrity.Record{
			SecretId:    rec.Id,
			Namespace:   rec.Namespace,
			Name:        rec.SecretName,
			StorageKind: engine,
		}
		if ref == "" {
			// 历史记录可能没写存储位置 —— **不能因此跳过**（真实缺陷：我第一版跳过它们，
			// 结果巡检报 5 条、而直接核对 Vault 是 11 条 ✗ 漏报）。
			// 按平台既有约定推导路径：<前缀>/<namespace>/<id>，与"直接核对"同一口径。
			ref = fmt.Sprintf("%s/%s", strings.TrimSpace(rec.Namespace), rec.Id)
		}
		be, err := i.store.Get(engine)
		if err != nil {
			// 引擎未启用 ⇒ 巡检未完成，不算缺口（避免把配置问题误报成数据丢失）
			unavailable++
			continue
		}
		_, gerr := be.Get(ctx, ref, "", storage.GetOptions{})
		if gerr != nil && !isNotFoundErr(gerr) {
			// 连不上 / 权限 / 超时 ⇒ 巡检未完成，不算缺口
			unavailable++
		}
		// 统一用 RefInput 的约定构造路径键：<namespace>/<id>
		item.Namespace = strings.TrimSpace(rec.Namespace)
		probes = append(probes, secretintegrity.ProbeResult{Record: item, Err: gerr})
	}

	gaps := secretintegrity.Gaps(probes, isNotFoundErr)
	if len(gaps) == 0 {
		i.log.Info().Int("checked", len(probes)).Int("skipped", unavailable).
			Msg("secret storage integrity: 一致")
		return
	}
	msg := secretintegrity.Summary(gaps)
	// 一并报出"未能确认"的条数：区分「确认丢失」与「读不到/不在此后端」——
	// 否则运维看到"7 条缺口"却不知道还有多少条没判（我自己就先困惑过一次 ✗）。
	if unavailable > 0 {
		msg += fmt.Sprintf("；另有 %d 条本次未能确认（后端不可用或未启用，不计为缺口）", unavailable)
	}
	i.log.Error().Int("gaps", len(gaps)).Int("unconfirmed", unavailable).Str("detail", msg).
		Msg("secret storage integrity: 发现缺口")
	for _, g := range gaps {
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(g.Record.Namespace).
			SetType("secret.storage.missing").
			SetResourceKind("secret").
			SetResourceName(g.Record.Name).
			SetMessage(fmt.Sprintf("密钥 %s（%s）在平台有记录但存储里没有数据：读写它会报「路径不存在」；需要重建该密钥",
				g.Record.Name, g.Record.SecretId)))
	}
}

// isNotFoundErr 把后端的"不存在"翻译出来（用于区分"数据丢"与"后端不可用"）。
func isNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "路径不存在") || strings.Contains(m, "not found") || strings.Contains(m, "404")
}

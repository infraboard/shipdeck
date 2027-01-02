package impl

import (
	"context"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// countingLogger 统计一次请求里实际打到 DB 的语句条数（只读断言用，不看内容）。
type countingLogger struct {
	logger.Interface
	n int
}

func (l *countingLogger) Trace(_ context.Context, _ time.Time, _ func() (string, int64), _ error) {
	l.n++
}

func qualityCacheTestCtx(t *testing.T) (context.Context, *countingLogger) {
	t.Helper()
	cl := &countingLogger{Interface: logger.Default.LogMode(logger.Silent)}
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{Logger: cl})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&artifact.ArtifactQualityProfile{},
		&artifact.SpaceQualityPolicy{},
		&artifact.ArtifactQualityEnvSettings{},
	); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db), cl
}

// 未打开缓存时必须回退直查（写路径语义不变）。
func TestWithQualityReadCacheIsIdempotent(t *testing.T) {
	t.Parallel()

	if artifact.QualityReadCacheFromCtx(context.Background()) != nil {
		t.Fatal("cache must be nil when not opened")
	}
	ctx := artifact.WithQualityReadCache(context.Background())
	ctx2 := artifact.WithQualityReadCache(ctx)
	if artifact.QualityReadCacheFromCtx(ctx) != artifact.QualityReadCacheFromCtx(ctx2) {
		t.Fatal("nested WithQualityReadCache must reuse the same cache")
	}
}

// 就绪核算的核心证据：同一读请求里，档位 / 空间策略 / 环境门禁各只查一次 ✓。
// 这正是原先把 mflow_artifact_quality_profiles 放大成 147 条的原因 ✗。
func TestQualityReadCacheDedupsProfilePolicyEnv(t *testing.T) {
	t.Parallel()

	svc := &ArtifactServiceImpl{}
	base, cl := qualityCacheTestCtx(t)
	ctx := artifact.WithQualityReadCache(base)

	// 首次：种子档位 + 空间策略/环境门禁各查一次（并落缓存）。
	if _, err := svc.GetQualityProfile(ctx, artifact.ProfileCriticalityHigh); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.loadSpaceQualityPolicy(ctx, "ns-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{EnvironmentId: "env-1"}); err != nil {
		t.Fatal(err)
	}

	mark := cl.n
	if _, err := svc.GetQualityProfile(ctx, artifact.ProfileCriticalityHigh); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.loadSpaceQualityPolicy(ctx, "ns-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{EnvironmentId: "env-1"}); err != nil {
		t.Fatal(err)
	}
	if delta := cl.n - mark; delta != 0 {
		t.Fatalf("cached reads must not touch DB again, got %d queries", delta)
	}
}

// 反证：没有缓存时同一档位会被反复查 —— 证明「便宜」来自缓存，而不是恰好没有查询。
func TestQualityReadWithoutCacheStillQueries(t *testing.T) {
	t.Parallel()

	svc := &ArtifactServiceImpl{}
	base, cl := qualityCacheTestCtx(t)

	if _, err := svc.GetQualityProfile(base, artifact.ProfileCriticalityHigh); err != nil {
		t.Fatal(err)
	}
	mark := cl.n
	if _, err := svc.GetQualityProfile(base, artifact.ProfileCriticalityHigh); err != nil {
		t.Fatal(err)
	}
	if cl.n == mark {
		t.Fatal("without read cache the profile must be re-queried")
	}
}

// 不同 key 是不同事实：不同 namespace / 不同环境必须各查一次，不能被缓存串味。
func TestQualityReadCacheKeysAreScoped(t *testing.T) {
	t.Parallel()

	svc := &ArtifactServiceImpl{}
	base, cl := qualityCacheTestCtx(t)
	ctx := artifact.WithQualityReadCache(base)

	if _, err := svc.loadSpaceQualityPolicy(ctx, "ns-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{EnvironmentId: "env-1"}); err != nil {
		t.Fatal(err)
	}

	mark := cl.n
	if _, err := svc.loadSpaceQualityPolicy(ctx, "ns-2"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetQualityEnvSettings(ctx, &artifact.GetQualityEnvSettingsRequest{EnvironmentId: "env-2"}); err != nil {
		t.Fatal(err)
	}
	if cl.n == mark {
		t.Fatal("different namespace/environment must not reuse cached values")
	}
}

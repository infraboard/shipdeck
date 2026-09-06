package usage

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/mcube/v2/ioc/config/redis"
	"github.com/rs/zerolog"
)

var (
	defaultRecorder *Recorder
	recorderOnce    sync.Once
)

// Recorder 异步写 Redis；满缓冲丢弃，不阻塞鉴权。
type Recorder struct {
	ch      chan Event
	dropped atomic.Uint64
	log     *zerolog.Logger
	stop    chan struct{}
	wg      sync.WaitGroup
}

func GetRecorder() *Recorder {
	recorderOnce.Do(func() {
		defaultRecorder = NewRecorder()
		defaultRecorder.Start()
	})
	return defaultRecorder
}

func NewRecorder() *Recorder {
	return &Recorder{
		ch:   make(chan Event, ChanBuf),
		stop: make(chan struct{}),
		log:  log.Sub("cred_usage_recorder"),
	}
}

func (r *Recorder) Start() {
	r.wg.Add(2)
	go r.worker()
	go r.worker()
}

func (r *Recorder) Stop() {
	close(r.stop)
	r.wg.Wait()
}

// Observe 非阻塞投递。
func (r *Recorder) Observe(ev Event) {
	if r == nil || ev.TokenID == 0 {
		return
	}
	if ev.At.IsZero() {
		ev.At = time.Now()
	}
	if ev.Kind == "" {
		ev.Kind = "api_token"
	}
	select {
	case r.ch <- ev:
	default:
		r.dropped.Add(1)
	}
}

func (r *Recorder) Dropped() uint64 { return r.dropped.Load() }

func (r *Recorder) worker() {
	defer r.wg.Done()
	for {
		select {
		case <-r.stop:
			return
		case ev := <-r.ch:
			if err := r.writeRedis(context.Background(), ev); err != nil {
				r.log.Debug().Err(err).Uint64("token_id", ev.TokenID).Msg("cred usage redis write failed")
			}
		}
	}
}

func (r *Recorder) writeRedis(ctx context.Context, ev Event) error {
	client := redis.Client()
	if client == nil {
		return nil
	}
	hk := HashKey(ev.TokenID)
	rk := RecentKey(ev.TokenID)
	at := FormatTime(ev.At)
	pipe := client.Pipeline()

	if ev.Denied {
		pipe.HIncrBy(ctx, hk, FieldDeny, 1)
		pipe.HSet(ctx, hk, FieldLastAt, at, FieldLastIP, ev.IP, FieldLastMethod, ev.Method, FieldLastPath, truncate(ev.Path, 256), FieldLastUA, TruncateUA(ev.UserAgent))
		pipe.HSetNX(ctx, hk, FieldFirstAt, at)
		line := RecentCall{
			Time:   at,
			IP:     ev.IP,
			Method: ev.Method,
			Path:   truncate(ev.Path, 256),
			Status: 403,
			Denied: true,
		}.MarshalJSONLine()
		pipe.LPush(ctx, rk, line)
		pipe.LTrim(ctx, rk, 0, RecentCap-1)
	} else {
		pipe.HIncrBy(ctx, hk, FieldReq, 1)
		if ev.Status >= 400 {
			pipe.HIncrBy(ctx, hk, FieldErr, 1)
		} else {
			pipe.HIncrBy(ctx, hk, FieldOK, 1)
		}
		pipe.HSet(ctx, hk, FieldLastAt, at, FieldLastIP, ev.IP, FieldLastMethod, ev.Method, FieldLastPath, truncate(ev.Path, 256), FieldLastUA, TruncateUA(ev.UserAgent))
		pipe.HSetNX(ctx, hk, FieldFirstAt, at)
		line := RecentCall{
			Time:   at,
			IP:     ev.IP,
			Method: ev.Method,
			Path:   truncate(ev.Path, 256),
			Status: ev.Status,
		}.MarshalJSONLine()
		pipe.LPush(ctx, rk, line)
		pipe.LTrim(ctx, rk, 0, RecentCap-1)
	}
	if ev.Namespace != "" {
		pipe.HSet(ctx, hk, "ns", ev.Namespace, "kind", ev.Kind)
	}
	pipe.SAdd(ctx, RedisDirty, strconv.FormatUint(ev.TokenID, 10))
	_, err := pipe.Exec(ctx)
	return err
}

// ClearHot 吊销时清理热数据（保留 DB 历史）。
func ClearHot(ctx context.Context, tokenID uint64) {
	client := redis.Client()
	if client == nil || tokenID == 0 {
		return
	}
	_ = client.Del(ctx, HashKey(tokenID), RecentKey(tokenID)).Err()
	_ = client.SRem(ctx, RedisDirty, strconv.FormatUint(tokenID, 10)).Err()
}

func init() {
	ioc.Controller().Registry(&bootstrapRecorder{})
}

type bootstrapRecorder struct{ ioc.ObjectImpl }

func (b *bootstrapRecorder) Name() string { return "credential_usage_recorder_boot" }
func (b *bootstrapRecorder) Init() error {
	_ = GetRecorder()
	return nil
}

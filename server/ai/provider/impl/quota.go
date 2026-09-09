package impl

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/shipdeck/server/ai/provider"
)

type quotaBucket struct {
	minuteKey string
	minuteCnt int
	dayKey    string
	dayTokens int
	inflight  int
}

type userInflight struct {
	n int
}

// memoryQuota 单机内存限额（多副本需网关或后续 Redis）。
type memoryQuota struct {
	mu    sync.Mutex
	space map[string]*quotaBucket
	user  map[string]*userInflight
	pol   provider.QuotaPolicy
}

func newMemoryQuota(pol provider.QuotaPolicy) *memoryQuota {
	return &memoryQuota{
		space: map[string]*quotaBucket{},
		user:  map[string]*userInflight{},
		pol:   pol,
	}
}

func (q *memoryQuota) policy() provider.QuotaPolicy {
	if q == nil {
		return provider.QuotaPolicy{}
	}
	return q.pol
}

func (q *memoryQuota) begin(_ context.Context, namespace, subjectID string, estimateTokens int, pol provider.QuotaPolicy) (func(int), error) {
	if q == nil {
		return func(int) {}, nil
	}
	namespace = strings.TrimSpace(namespace)
	if namespace == "" {
		namespace = "_"
	}
	subjectID = strings.TrimSpace(subjectID)
	if subjectID == "" {
		subjectID = "_"
	}
	if estimateTokens <= 0 {
		estimateTokens = 1024
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now().UTC()
	minKey := now.Format("200601021504")
	dayKey := now.Format("20060102")

	b := q.space[namespace]
	if b == nil {
		b = &quotaBucket{}
		q.space[namespace] = b
	}
	if b.minuteKey != minKey {
		b.minuteKey = minKey
		b.minuteCnt = 0
	}
	if b.dayKey != dayKey {
		b.dayKey = dayKey
		b.dayTokens = 0
	}

	if pol.SpaceRPM > 0 && b.minuteCnt >= pol.SpaceRPM {
		return nil, fmt.Errorf("%w: space rpm %d/%d", provider.ErrQuotaExceeded, b.minuteCnt, pol.SpaceRPM)
	}
	if pol.SpaceDailyTokens > 0 && b.dayTokens+estimateTokens > pol.SpaceDailyTokens {
		return nil, fmt.Errorf("%w: space daily tokens %d+%d > %d", provider.ErrQuotaExceeded, b.dayTokens, estimateTokens, pol.SpaceDailyTokens)
	}
	if pol.MaxInflightPerSpace > 0 && b.inflight >= pol.MaxInflightPerSpace {
		return nil, fmt.Errorf("%w: space inflight %d/%d", provider.ErrQuotaExceeded, b.inflight, pol.MaxInflightPerSpace)
	}

	ukey := namespace + "|" + subjectID
	u := q.user[ukey]
	if u == nil {
		u = &userInflight{}
		q.user[ukey] = u
	}
	if pol.MaxInflightPerUser > 0 && u.n >= pol.MaxInflightPerUser {
		return nil, fmt.Errorf("%w: user inflight %d/%d", provider.ErrQuotaExceeded, u.n, pol.MaxInflightPerUser)
	}

	b.minuteCnt++
	b.inflight++
	u.n++
	est := estimateTokens

	return func(usedTokens int) {
		q.mu.Lock()
		defer q.mu.Unlock()
		bb := q.space[namespace]
		if bb != nil && bb.inflight > 0 {
			bb.inflight--
		}
		uu := q.user[ukey]
		if uu != nil && uu.n > 0 {
			uu.n--
		}
		if usedTokens < 0 {
			return
		}
		add := usedTokens
		if add == 0 {
			add = est
		}
		if bb != nil {
			today := time.Now().UTC().Format("20060102")
			if bb.dayKey != today {
				bb.dayKey = today
				bb.dayTokens = 0
			}
			bb.dayTokens += add
		}
	}, nil
}

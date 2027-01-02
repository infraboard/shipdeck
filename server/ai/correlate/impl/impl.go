package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/infraboard/shipdeck/server/ai/correlate"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&CorrelateServiceImpl{})
}

var _ correlate.Service = (*CorrelateServiceImpl)(nil)

type CorrelateServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *CorrelateServiceImpl) Name() string { return correlate.APP_NAME }

func (i *CorrelateServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	return nil
}

func (i *CorrelateServiceImpl) Correlate(ctx context.Context, in *correlate.Request) (*correlate.Result, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	out := &correlate.Result{
		WindowStart: in.WindowStart,
		WindowEnd:   in.WindowEnd,
		Candidates:  []correlate.Candidate{},
		Notes:       []string{},
	}

	q := releasesession.NewQueryReleaseSessionRequest()
	*q.PageRequest = *request.NewPageRequest(50, 1)
	q.Namespace = in.Namespace
	q.ServiceId = in.ServiceID
	q.EnvironmentId = in.EnvironmentID

	set, err := releasesession.GetService().QueryReleaseSession(ctx, q)
	if err != nil {
		out.Notes = append(out.Notes, "发布会话查询失败："+err.Error())
		return out, nil
	}
	if set == nil || len(set.Items) == 0 {
		out.Notes = append(out.Notes, "时间窗内未找到匹配的发布会话（请确认 service_id / environment_id）")
		return out, nil
	}

	for _, sess := range set.Items {
		if sess == nil {
			continue
		}
		if !inWindow(sess.CreateAt, in.WindowStart, in.WindowEnd) {
			continue
		}
		c := correlate.Candidate{
			Kind:          "release_session",
			ID:            sess.Id,
			Label:         fmt.Sprintf("%s / %s", sess.SessionType, sess.Status),
			Status:        string(sess.Status),
			UIPath:        "/ops/release-sessions/" + sess.Id,
			CreateAt:      sess.CreateAt,
			ServiceID:     sess.ServiceId,
			EnvironmentID: sess.EnvironmentId,
			ArtifactID:    sess.ArtifactId,
			Digest:        strings.TrimSpace(sess.ArtifactRef),
		}
		if aid := strings.TrimSpace(sess.ArtifactId); aid != "" {
			if art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(aid)); aerr == nil && art != nil {
				if c.Digest == "" {
					c.Digest = art.Digest
				}
				c.GitSHA = art.GitSha
				c.GitRef = art.GitRef
				c.Repository = art.Repository
				if c.Digest == "" {
					c.Digest = art.Digest
				}
			}
		}
		out.Candidates = append(out.Candidates, c)
	}

	if len(out.Candidates) == 0 {
		out.Notes = append(out.Notes, fmt.Sprintf(
			"找到会话但不在窗口 [%s, %s] 内",
			in.WindowStart.Format(time.RFC3339), in.WindowEnd.Format(time.RFC3339)))
	}
	return out, nil
}

func inWindow(t, start, end time.Time) bool {
	if t.IsZero() {
		return false
	}
	if !start.IsZero() && t.Before(start) {
		return false
	}
	if !end.IsZero() && t.After(end) {
		return false
	}
	return true
}

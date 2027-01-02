package assistant

import (
	"context"
	"io"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// FetchReportExcerpt 经 OpenEvidenceReport 读全文，截断 + 脱敏后返回（§9.4）。
func FetchReportExcerpt(ctx context.Context, in *ReportExcerptRequest) (*ReportExcerptResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	body, contentType, _, meta, err := artifact.GetService().OpenEvidenceReport(ctx, in.EvidenceID)
	if err != nil {
		if exception.IsNotFoundError(err) && strings.TrimSpace(meta.Id) != "" {
			return &ReportExcerptResponse{
				EvidenceID: in.EvidenceID,
				HasReport:  false,
				ReportURI:  artifact.StableEvidenceReportPath(in.EvidenceID),
			}, nil
		}
		return nil, err
	}
	defer body.Close()

	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		metaNS := strings.TrimSpace(meta.Namespace)
		if metaNS == "" && strings.TrimSpace(meta.ArtifactId) != "" {
			if art, aerr := artifact.GetService().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(meta.ArtifactId)); aerr == nil && art != nil {
				metaNS = strings.TrimSpace(art.Namespace)
			}
		}
		if metaNS != "" && metaNS != ns {
			return nil, exception.NewNotFound("evidence %s not found", in.EvidenceID)
		}
	}

	// 多读一点 UTF-8 余量，再按 rune 截断
	limit := in.MaxChars*4 + 1
	if limit < in.MaxChars {
		limit = in.MaxChars
	}
	raw, readErr := io.ReadAll(io.LimitReader(body, int64(limit)))
	if readErr != nil {
		return nil, exception.NewInternalServerError("read evidence report: %s", readErr.Error())
	}
	excerpt, truncated := TruncateAndRedactLog(string(raw), in.MaxChars)
	if len(raw) >= limit {
		truncated = true
	}
	return &ReportExcerptResponse{
		EvidenceID:  in.EvidenceID,
		ContentType: contentType,
		Excerpt:     excerpt,
		Truncated:   truncated,
		Chars:       len([]rune(excerpt)),
		ReportURI:   firstNonEmpty(strings.TrimSpace(meta.ReportURI), artifact.StableEvidenceReportPath(in.EvidenceID)),
		HasReport:   true,
	}, nil
}

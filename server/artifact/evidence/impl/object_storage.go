package impl

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// CreateEvidenceUploadURL 为证据报告对象生成上传预签名 URL。
func (i *ServiceImpl) CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	access, err := facility.ResolveObjectStorageAccess(ctx, in.EnvironmentID, in.FacilityRef)
	if err != nil {
		return nil, err
	}
	if in.ContentLength > 0 && access.MaxUploadBytes > 0 && in.ContentLength > access.MaxUploadBytes {
		return nil, exception.NewBadRequest(
			"content_length %d 超过设施上限 max_upload_bytes=%d",
			in.ContentLength, access.MaxUploadBytes,
		)
	}

	scope := in.Digest
	if scope == "" {
		scope = in.BuildId
	}
	key := artifact.BuildReportObjectKey(
		in.Namespace, in.EnvironmentID, scope, string(in.Kind), in.PipelineTaskId, in.Filename,
	)
	if access.KeyPrefix != "" {
		key = strings.Trim(access.KeyPrefix, "/") + "/" + key
	}
	bucket := access.BucketReports
	rawRef := facility.FormatOSFRef(in.EnvironmentID, access.Facility.Id, bucket, key)

	ttl := time.Duration(access.PresignPutTTL) * time.Second
	url, hdr, err := access.PresignPut(ctx, bucket, key, in.ContentType, ttl)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{}
	for k := range hdr {
		headers[k] = hdr.Get(k)
	}
	return &artifact.CreateEvidenceUploadURLResponse{
		RawRef:     rawRef,
		UploadURL:  url,
		Headers:    headers,
		ExpiresAt:  time.Now().Add(ttl),
		Bucket:     bucket,
		ObjectKey:  key,
		FacilityID: access.Facility.Id,
	}, nil
}

type evidenceReportRow struct {
	// Meta：证据元数据。
	Meta artifact.EvidenceMeta
	// Kind：类型。
	Kind artifact.EVIDENCE_KIND
	// Namespace：所属空间 code。
	Namespace string
}

func (i *ServiceImpl) loadEvidenceMetaByID(ctx context.Context, evidenceID string) (*evidenceReportRow, error) {
	evidenceID = strings.TrimSpace(evidenceID)
	if evidenceID == "" {
		return nil, exception.NewBadRequest("evidence_id is required")
	}
	db := datasource.DBFromCtx(ctx)
	try := []struct {
		kind artifact.EVIDENCE_KIND
		get  func() (artifact.EvidenceMeta, error)
	}{
		{artifact.EVIDENCE_UNIT_TEST, func() (artifact.EvidenceMeta, error) {
			var row artifact.UnitTestEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_COVERAGE, func() (artifact.EvidenceMeta, error) {
			var row artifact.CoverageEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_CODE_QUALITY, func() (artifact.EvidenceMeta, error) {
			var row artifact.CodeQualityEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_SAST, func() (artifact.EvidenceMeta, error) {
			var row artifact.SastEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_SCA, func() (artifact.EvidenceMeta, error) {
			var row artifact.ScaEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_IMAGE_SCAN, func() (artifact.EvidenceMeta, error) {
			var row artifact.ImageScanEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_SBOM, func() (artifact.EvidenceMeta, error) {
			var row artifact.SbomEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_PROVENANCE, func() (artifact.EvidenceMeta, error) {
			var row artifact.ProvenanceEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_IAC_PLAN, func() (artifact.EvidenceMeta, error) {
			var row artifact.IacPlanEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_PLUGIN, func() (artifact.EvidenceMeta, error) {
			var row artifact.PluginEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_SIGNATURE, func() (artifact.EvidenceMeta, error) {
			var row artifact.SignatureEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
		{artifact.EVIDENCE_MISC, func() (artifact.EvidenceMeta, error) {
			var row artifact.MiscEvidence
			err := db.Where("id = ?", evidenceID).First(&row).Error
			return row.EvidenceMeta, err
		}},
	}
	for _, L := range try {
		meta, err := L.get()
		if err == gorm.ErrRecordNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		return &evidenceReportRow{Meta: meta, Kind: L.kind, Namespace: meta.Namespace}, nil
	}
	return nil, exception.NewNotFound("evidence %s not found", evidenceID)
}

func (i *ServiceImpl) resolveAccessForRawRef(ctx context.Context, rawRef, fallbackEnvID string) (*facility.ObjectStorageAccess, string, string, error) {
	scheme, osf, bucket, key, err := facility.ParseObjectRef(rawRef)
	if err != nil {
		return nil, "", "", err
	}
	var access *facility.ObjectStorageAccess
	switch scheme {
	case "osf":
		access, err = facility.ResolveObjectStorageAccess(ctx, osf.EnvironmentID, osf.FacilityID)
	case "s3":
		env := strings.TrimSpace(fallbackEnvID)
		if env == "" {
			return nil, "", "", exception.NewBadRequest("s3:// raw_ref 需要环境上下文；请使用 osf:// 引用")
		}
		access, err = facility.ResolveObjectStorageAccess(ctx, env, "")
	default:
		return nil, "", "", exception.NewBadRequest("unsupported raw_ref")
	}
	if err != nil {
		return nil, "", "", err
	}
	return access, bucket, key, nil
}

// GetEvidenceReportURL 返回证据报告的短时读取 URL。
func (i *ServiceImpl) GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	row, err := i.loadEvidenceMetaByID(ctx, in.EvidenceID)
	if err != nil {
		return nil, err
	}
	var reports []artifact.EvidenceReport
	if err := datasource.DBFromCtx(ctx).Where("evidence_id = ?", row.Meta.Id).Order("sort_order ASC, name ASC").Find(&reports).Error; err != nil {
		return nil, err
	}
	ref, err := artifact.SelectReportRawRef(row.Meta.RawRef, reports, in.Name)
	if err != nil {
		return nil, err
	}

	fallbackEnv := ""
	if row.Meta.ArtifactId != "" {
		if art, e := i.reader().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(row.Meta.ArtifactId)); e == nil && art != nil {
			fallbackEnv = art.EnvironmentId
		}
	}
	access, bucket, key, err := i.resolveAccessForRawRef(ctx, ref, fallbackEnv)
	if err != nil {
		return nil, err
	}
	ttl := time.Duration(access.PresignGetTTL) * time.Second
	url, err := access.PresignGet(ctx, bucket, key, ttl)
	if err != nil {
		return nil, err
	}
	return &artifact.EvidenceReportURLResponse{
		URL:       url,
		ExpiresAt: time.Now().Add(ttl),
		RawRef:    ref,
		Mode:      "presign",
	}, nil
}

// OpenEvidenceReport 控制面拉取对象流（反代用）。打开主报告。
func (i *ServiceImpl) OpenEvidenceReport(ctx context.Context, evidenceID string) (body io.ReadCloser, contentType string, contentLength int64, meta artifact.EvidenceMeta, err error) {
	return i.OpenEvidenceReportNamed(ctx, evidenceID, "")
}

// OpenEvidenceReportNamed name 为空打开主报告，否则按 reports.name 打开其中一份。
func (i *ServiceImpl) OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (body io.ReadCloser, contentType string, contentLength int64, meta artifact.EvidenceMeta, err error) {
	row, err := i.loadEvidenceMetaByID(ctx, evidenceID)
	if err != nil {
		return nil, "", 0, artifact.EvidenceMeta{}, err
	}
	var reports []artifact.EvidenceReport
	if err := datasource.DBFromCtx(ctx).Where("evidence_id = ?", row.Meta.Id).Order("sort_order ASC, name ASC").Find(&reports).Error; err != nil {
		return nil, "", 0, row.Meta, err
	}
	ref, err := artifact.SelectReportRawRef(row.Meta.RawRef, reports, name)
	if err != nil {
		return nil, "", 0, row.Meta, err
	}
	fallbackEnv := ""
	if row.Meta.ArtifactId != "" {
		if art, e := i.reader().DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(row.Meta.ArtifactId)); e == nil && art != nil {
			fallbackEnv = art.EnvironmentId
		}
	}
	access, bucket, key, err := i.resolveAccessForRawRef(ctx, ref, fallbackEnv)
	if err != nil {
		return nil, "", 0, row.Meta, err
	}
	body, contentType, contentLength, err = access.GetObject(ctx, bucket, key)
	if err != nil {
		return nil, "", 0, row.Meta, err
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return body, contentType, contentLength, row.Meta, nil
}

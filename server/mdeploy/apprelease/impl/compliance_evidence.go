package impl

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

// ExportComplianceEvidence 聚合一次发版的只读证据包；不改任何业务状态。
func (i *ApplicationReleaseServiceImpl) ExportComplianceEvidence(ctx context.Context, in *apprelease.ExportComplianceEvidenceRequest) (*apprelease.ComplianceEvidencePackage, error) {
	if in == nil {
		return nil, nil
	}
	in.Namespace = strings.TrimSpace(in.Namespace)
	in.ApplicationReleaseId = strings.TrimSpace(in.ApplicationReleaseId)
	if err := in.Validate(); err != nil {
		return nil, err
	}
	detail, err := i.DescribeApplicationRelease(ctx, &apprelease.DescribeApplicationReleaseRequest{
		ApplicationReleaseId: in.ApplicationReleaseId,
		Namespace:            in.Namespace,
	})
	if err != nil {
		return nil, err
	}
	// 详情接口会按焦点阶段裁剪验证轨；证据包要完整阶段与轨，用同一发版单的未投影数据替换。
	if full, ferr := i.getById(ctx, in.ApplicationReleaseId, in.Namespace); ferr == nil && full != nil {
		detail.ApplicationRelease = full
	}
	pkg := &apprelease.ComplianceEvidencePackage{
		SchemaVersion: apprelease.ComplianceEvidenceSchemaVersion,
		GeneratedAt:   time.Now(),
		Namespace:     in.Namespace,
		ReleaseId:     in.ApplicationReleaseId,
		Release:       detail,
	}

	approvalReq := apprelease.NewQueryApprovalTicketRequest()
	approvalReq.Namespace = in.Namespace
	approvalReq.ApplicationReleaseId = in.ApplicationReleaseId
	approvalReq.PageSize = 500
	approvals, aerr := i.QueryApprovalTicket(ctx, approvalReq)
	if aerr != nil {
		pkg.Warnings = append(pkg.Warnings, "审批记录读取失败: "+aerr.Error())
	} else if approvals != nil {
		pkg.Approvals = approvals.Items
	}

	// 从所有阶段绑定中去重制品；不依赖前端当前焦点阶段。
	seen := map[string]bool{}
	for _, stage := range detail.Stages {
		for _, b := range stage.Bindings {
			id := strings.TrimSpace(b.ArtifactId)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			item, ierr := i.complianceArtifact(ctx, in.Namespace, id)
			if ierr != nil {
				pkg.Warnings = append(pkg.Warnings, "制品 "+id+" 证据读取失败: "+ierr.Error())
				continue
			}
			pkg.Artifacts = append(pkg.Artifacts, item)
		}
	}
	return pkg, nil
}

func (i *ApplicationReleaseServiceImpl) complianceArtifact(ctx context.Context, namespace, artifactID string) (apprelease.ComplianceArtifactEvidence, error) {
	artSvc := artifact.GetService()
	art, err := artSvc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: artifactID, Namespace: namespace})
	if err != nil {
		return apprelease.ComplianceArtifactEvidence{}, err
	}
	bundle, err := artSvc.ListArtifactEvidence(ctx, &artifact.ListArtifactEvidenceRequest{
		ArtifactId: artifactID,
		Namespace:  art.Namespace,
	})
	if err != nil {
		return apprelease.ComplianceArtifactEvidence{}, err
	}
	ev := make([]*artifact.EvidenceSummary, 0, len(bundle.Latest))
	for _, item := range bundle.Latest {
		if item != nil {
			ev = append(ev, item)
		}
	}
	sort.SliceStable(ev, func(i, j int) bool {
		if ev[i].Kind != ev[j].Kind {
			return ev[i].Kind < ev[j].Kind
		}
		return ev[i].Id < ev[j].Id
	})
	return apprelease.ComplianceArtifactEvidence{
		ArtifactId:    art.Id,
		ServiceId:     art.ServiceId,
		EnvironmentId: art.EnvironmentId,
		Digest:        art.Digest,
		Name:          art.Name,
		Repository:    art.Repository,
		Tag:           art.Tag,
		Evidence:      ev,
	}, nil
}

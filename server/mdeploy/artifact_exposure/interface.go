package artifactexposure

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
)

const APP_NAME = "artifact_exposure"

const (
	DefaultStaleAfterSeconds = 300
	DefaultPageSize          = 50
	MaxPageSize              = 200
	MaxDigests               = 200
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 是制品运行时暴露面的只读聚合查询能力。
type Service interface {
	Query(ctx context.Context, in *QueryRequest) (*QueryResponse, error)
}

type QueryRequest struct {
	Namespace         string   `json:"-"`
	Digests           []string `json:"digests"`
	EnvironmentIds    []string `json:"environment_ids,omitempty"`
	IncludeInstances  bool     `json:"include_instances"`
	IncludeInactive   bool     `json:"include_inactive"`
	PageNumber        int      `json:"page_number,omitempty"`
	PageSize          int      `json:"page_size,omitempty"`
	StaleAfterSeconds int      `json:"-"`
}

var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func (r *QueryRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	digests := make([]string, 0, len(r.Digests))
	seen := map[string]struct{}{}
	for _, d := range r.Digests {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "" {
			continue
		}
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		digests = append(digests, d)
	}
	r.Digests = digests
	r.EnvironmentIds = normalizeIDs(r.EnvironmentIds)
	if r.PageNumber <= 0 {
		r.PageNumber = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = DefaultPageSize
	}
	if r.PageSize > MaxPageSize {
		r.PageSize = MaxPageSize
	}
	if r.StaleAfterSeconds <= 0 {
		r.StaleAfterSeconds = DefaultStaleAfterSeconds
	}
}

func normalizeIDs(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, id := range in {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func (r *QueryRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if len(r.Digests) == 0 {
		return exception.NewBadRequest("digests is required")
	}
	if len(r.Digests) > MaxDigests {
		return exception.NewBadRequest("too many digests: max %d", MaxDigests)
	}
	for _, d := range r.Digests {
		if !digestPattern.MatchString(d) {
			return exception.NewBadRequest("invalid digest: %s", d)
		}
	}
	return nil
}

// BatchQueryRequest 是 /artifact/runtime-exposures/batch 的 HTTP 输入；namespace 来自登录上下文。
type BatchQueryRequest struct {
	ArtifactIds      []string `json:"artifact_ids,omitempty"`
	Digests          []string `json:"digests,omitempty"`
	EnvironmentIds   []string `json:"environment_ids,omitempty"`
	IncludeInstances bool     `json:"include_instances"`
	IncludeInactive  bool     `json:"include_inactive"`
	PageNumber       int      `json:"page_number,omitempty"`
	PageSize         int      `json:"page_size,omitempty"`
}

type QueryResponse struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Items       []*DigestExposure `json:"items"`
}

type DigestExposure struct {
	Digest             string               `json:"digest"`
	RelatedArtifactIds []string             `json:"related_artifact_ids"`
	Summary            Summary              `json:"summary"`
	Deployments        []DeploymentExposure `json:"deployments"`
	Unresolved         []UnresolvedExposure `json:"unresolved,omitempty"`
	PageNumber         int                  `json:"page_number"`
	PageSize           int                  `json:"page_size"`
	TotalDeployments   int                  `json:"total_deployments"`
	Truncated          bool                 `json:"truncated"`
}

type Summary struct {
	ExactDeployments       int      `json:"exact_deployments"`
	SuspectedDeployments   int      `json:"suspected_deployments"`
	DesiredOnlyDeployments int      `json:"desired_only_deployments"`
	ExactRunningInstances  int      `json:"exact_running_instances"`
	ReadyInstances         int      `json:"ready_instances"`
	ActiveEntrypoints      int      `json:"active_entrypoints"`
	StaleInstances         int      `json:"stale_instances"`
	UnresolvedInstances    int      `json:"unresolved_instances"`
	Coverage               Coverage `json:"coverage"`
}

type Coverage struct {
	ObservedInstances int        `json:"observed_instances"`
	TotalInstances    int        `json:"total_instances"`
	LastObservedAt    *time.Time `json:"last_observed_at,omitempty"`
}

type DeploymentExposure struct {
	DeployUnitId       string             `json:"deploy_unit_id"`
	DeployUnitName     string             `json:"deploy_unit_name"`
	ServiceId          string             `json:"service_id"`
	ServiceName        string             `json:"service_name,omitempty"`
	EnvironmentId      string             `json:"environment_id"`
	EnvironmentName    string             `json:"environment_name,omitempty"`
	SlotRole           string             `json:"slot_role,omitempty"`
	Phase              string             `json:"phase,omitempty"`
	DesiredArtifactId  string             `json:"desired_artifact_id,omitempty"`
	MatchedArtifactIds []string           `json:"matched_artifact_ids,omitempty"`
	Match              Match              `json:"match"`
	InstanceCount      int                `json:"instance_count"`
	ReadyInstanceCount int                `json:"ready_instance_count"`
	Instances          []InstanceExposure `json:"instances,omitempty"`
	Entrypoints        Entrypoints        `json:"entrypoints"`
}

type Match struct {
	Confidence string `json:"confidence"` // exact | suspected | desired_only
	Basis      string `json:"basis"`      // observed_digest | image_tag | workload_desired
	Digest     string `json:"digest,omitempty"`
}

type InstanceExposure struct {
	Id         string             `json:"id"`
	Status     string             `json:"status"`
	Ready      bool               `json:"ready"`
	NodeName   string             `json:"node_name,omitempty"`
	PodName    string             `json:"pod_name,omitempty"`
	Address    string             `json:"address,omitempty"`
	ObservedAt *time.Time         `json:"observed_at,omitempty"`
	Stale      bool               `json:"stale"`
	Images     []ImageObservation `json:"images"`
}

type ImageObservation struct {
	Container      string    `json:"container"`
	ContainerType  string    `json:"container_type,omitempty"`
	Image          string    `json:"image,omitempty"`
	ImageId        string    `json:"image_id,omitempty"`
	ObservedDigest string    `json:"observed_digest,omitempty"`
	ObservedAt     time.Time `json:"observed_at"`
}

type Entrypoints struct {
	Declared []Entrypoint `json:"declared"`
	Active   []Entrypoint `json:"active"`
}

type Entrypoint struct {
	Type              string `json:"type,omitempty"`
	Scope             string `json:"scope"` // external | internal | unknown
	Host              string `json:"host,omitempty"`
	Path              string `json:"path,omitempty"`
	Protocol          string `json:"protocol,omitempty"`
	URL               string `json:"url,omitempty"`
	Ports             []int  `json:"ports,omitempty"`
	GatewayFacilityId string `json:"gateway_facility_id,omitempty"`
	Evidence          string `json:"evidence"`
	Reachability      string `json:"reachability"` // unverified (no active probing in v1)
}

type UnresolvedExposure struct {
	DeployUnitId  string `json:"deploy_unit_id"`
	ServiceId     string `json:"service_id"`
	EnvironmentId string `json:"environment_id"`
	Reason        string `json:"reason"`
	InstanceCount int    `json:"instance_count"`
}

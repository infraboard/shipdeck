package facility

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// OSFRef 平台稳定对象引用 osf://{env}/{facility}/{bucket}/{key...}
type OSFRef struct {
	EnvironmentID string
	FacilityID    string
	Bucket        string
	Key           string
}

func (r OSFRef) String() string {
	key := strings.TrimLeft(r.Key, "/")
	return fmt.Sprintf("osf://%s/%s/%s/%s",
		url.PathEscape(r.EnvironmentID),
		url.PathEscape(r.FacilityID),
		url.PathEscape(r.Bucket),
		key,
	)
}

// FormatOSFRef 生成 osf:// 引用（key 可含 /，不做整体 PathEscape）。
func FormatOSFRef(environmentID, facilityID, bucket, key string) string {
	key = strings.TrimLeft(strings.TrimSpace(key), "/")
	return fmt.Sprintf("osf://%s/%s/%s/%s",
		strings.TrimSpace(environmentID),
		strings.TrimSpace(facilityID),
		strings.TrimSpace(bucket),
		key,
	)
}

// ParseObjectRef 解析 osf:// 或 s3://。
func ParseObjectRef(raw string) (scheme string, osf *OSFRef, bucket, key string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, "", "", exception.NewBadRequest("raw_ref is empty")
	}
	u, e := url.Parse(raw)
	if e != nil {
		return "", nil, "", "", exception.NewBadRequest("invalid raw_ref: %s", e)
	}
	switch strings.ToLower(u.Scheme) {
	case "osf":
		// osf://env/facility/bucket/key...
		host := u.Host // environment_id when written as osf://env/...
		path := strings.TrimPrefix(u.Path, "/")
		parts := strings.SplitN(path, "/", 3)
		envID := host
		facID, buck, k := "", "", ""
		if envID == "" && len(parts) >= 1 {
			// osf:///env/facility/... 少见；或 osf://env/facility/... 时 Host=env Path=/facility/bucket/key
			envID = parts[0]
			parts = parts[1:]
		}
		if len(parts) >= 1 {
			facID = parts[0]
		}
		if len(parts) >= 2 {
			rest := parts[1]
			if len(parts) >= 3 {
				rest = parts[1] + "/" + parts[2]
			}
			bp := strings.SplitN(rest, "/", 2)
			buck = bp[0]
			if len(bp) > 1 {
				k = bp[1]
			}
		}
		if envID == "" || facID == "" || buck == "" || k == "" {
			return "", nil, "", "", exception.NewBadRequest("osf raw_ref 须为 osf://{env}/{facility}/{bucket}/{key}")
		}
		ref := &OSFRef{EnvironmentID: envID, FacilityID: facID, Bucket: buck, Key: k}
		return "osf", ref, buck, k, nil
	case "s3":
		// s3://bucket/key
		buck := u.Host
		k := strings.TrimPrefix(u.Path, "/")
		if buck == "" || k == "" {
			return "", nil, "", "", exception.NewBadRequest("s3 raw_ref 须为 s3://{bucket}/{key}")
		}
		return "s3", nil, buck, k, nil
	default:
		return "", nil, "", "", exception.NewBadRequest("unsupported raw_ref scheme: %s", u.Scheme)
	}
}

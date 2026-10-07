package facility

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/infraboard/mcube/v2/exception"

	"github.com/infraboard/shipdeck/server/flow/secret"
)

// Object storage Facility labels（与 OBJECT_STORAGE_DESIGN §2.2 一致）。
const (
	LabelS3Region          = "s3_region"
	LabelS3ForcePathStyle  = "s3_force_path_style"
	LabelBucketReports     = "bucket_reports"
	LabelBucketStatic      = "bucket_static"
	LabelBucketPackages    = "bucket_packages"
	LabelKeyPrefix         = "key_prefix"
	LabelPresignEndpoint   = "presign_endpoint"
	LabelPresignGetTTLSec  = "presign_get_ttl_sec"
	LabelPresignPutTTLSec  = "presign_put_ttl_sec"
	LabelMaxUploadBytes    = "max_upload_bytes"
	LabelDefault           = "default"
)

const (
	DefaultS3Region         = "us-east-1"
	DefaultPresignGetTTLSec = 600
	DefaultPresignPutTTLSec = 900
	DefaultMaxUploadBytes   = 100 * 1024 * 1024 // 100MiB
	DefaultReportsBucket    = "shipdeck-reports"
)

// ObjectStorageAccess 解析后的环境对象存储接入。
type ObjectStorageAccess struct {
	Facility   *Facility
	// AgentEndpoint Agent 预签名 PUT 使用的 S3 Host（Facility.address）。
	AgentEndpoint string
	// ControlEndpoint 控制面 GetObject / 浏览器预签名 GET（presign_endpoint||address）。
	ControlEndpoint string
	Region          string
	ForcePathStyle  bool
	BucketReports   string
	KeyPrefix       string
	PresignGetTTL   int
	PresignPutTTL   int
	MaxUploadBytes  int64
	AccessKey       string
	SecretKey       string
}

// PickObjectStorage 按环境挑选 object_storage 设施（labels.default=true 优先，否则 sort_order / 首条可用）。
func PickObjectStorage(ctx context.Context, environmentID, preferRef string) (*Facility, error) {
	environmentID = strings.TrimSpace(environmentID)
	preferRef = strings.TrimSpace(preferRef)
	if environmentID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	if preferRef != "" {
		return PickFacility(ctx, environmentID, KIND_OBJECT_STORAGE, preferRef, "")
	}

	q := NewQueryFacilityRequest()
	q.EnvironmentId = environmentID
	q.Kind = KIND_OBJECT_STORAGE
	q.PageSize = 200
	enabled := true
	q.Enabled = &enabled
	set, err := GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, err
	}

	var fallback *Facility
	for _, item := range set.Items {
		if item == nil || item.Status == STATUS_DEPRECATED {
			continue
		}
		if item.Status == STATUS_MAINTENANCE {
			if fallback == nil {
				fallback = item
			}
			continue
		}
		if item.Labels != nil && strings.EqualFold(strings.TrimSpace(item.Labels[LabelDefault]), "true") {
			return item, nil
		}
		if fallback == nil {
			fallback = item
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, exception.NewBadRequest(
		"OBJECT_STORAGE_NOT_CONFIGURED: 环境 %s 未登记可用的 object_storage 设施",
		environmentID,
	)
}

// ResolveObjectStorageAccess 解析凭证与 labels。
func ResolveObjectStorageAccess(ctx context.Context, environmentID, preferRef string) (*ObjectStorageAccess, error) {
	ins, err := PickObjectStorage(ctx, environmentID, preferRef)
	if err != nil {
		return nil, err
	}
	return BuildObjectStorageAccess(ctx, ins)
}

// BuildObjectStorageAccess 从已选设施构建接入信息。
func BuildObjectStorageAccess(ctx context.Context, ins *Facility) (*ObjectStorageAccess, error) {
	if ins == nil {
		return nil, exception.NewBadRequest("object_storage facility is required")
	}
	if ins.Kind != KIND_OBJECT_STORAGE {
		return nil, exception.NewBadRequest("facility %s kind=%s, expect object_storage", ins.Id, ins.Kind)
	}
	agentEP := EffectiveAPIEndpoint(ins)
	if agentEP == "" {
		return nil, exception.NewBadRequest("object_storage facility %s 缺少 address/host", ins.Name)
	}
	sec, err := loadFacilitySecret(ctx, ins)
	if err != nil {
		return nil, err
	}
	ak, sk, err := parseS3Credential(sec)
	if err != nil {
		return nil, err
	}
	if ak == "" || sk == "" {
		return nil, exception.NewBadRequest("object_storage 凭证 Secret 须含 access_key 与 secret_key")
	}

	labels := ins.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	controlEP := strings.TrimSpace(labels[LabelPresignEndpoint])
	if controlEP == "" {
		controlEP = agentEP
	}

	forcePath := true
	if v := strings.TrimSpace(labels[LabelS3ForcePathStyle]); v != "" {
		forcePath = parseBoolLabel(v, true)
	}

	region := strings.TrimSpace(labels[LabelS3Region])
	if region == "" {
		region = strings.TrimSpace(ins.Region)
	}
	if region == "" {
		region = DefaultS3Region
	}

	bucket := strings.TrimSpace(labels[LabelBucketReports])
	if bucket == "" {
		bucket = DefaultReportsBucket
	}

	return &ObjectStorageAccess{
		Facility:        ins,
		AgentEndpoint:   agentEP,
		ControlEndpoint: controlEP,
		Region:          region,
		ForcePathStyle:  forcePath,
		BucketReports:   bucket,
		KeyPrefix:       strings.Trim(strings.TrimSpace(labels[LabelKeyPrefix]), "/"),
		PresignGetTTL:   parseIntLabel(labels[LabelPresignGetTTLSec], DefaultPresignGetTTLSec),
		PresignPutTTL:   parseIntLabel(labels[LabelPresignPutTTLSec], DefaultPresignPutTTLSec),
		MaxUploadBytes:  parseInt64Label(labels[LabelMaxUploadBytes], DefaultMaxUploadBytes),
		AccessKey:       ak,
		SecretKey:       sk,
	}, nil
}

// ParseS3SecretValue 解析 Secret 明文为 AK/SK。
// 支持 JSON：{"access_key":"...","secret_key":"..."}（亦认 access_key_id / secret_access_key），
// 或两行 / 冒号分隔：access_key:secret_key。
func ParseS3SecretValue(raw []byte) (accessKey, secretKey string, err error) {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return "", "", nil
	}
	if strings.HasPrefix(s, "{") {
		var m map[string]string
		if e := json.Unmarshal([]byte(s), &m); e != nil {
			return "", "", exception.NewBadRequest("object_storage Secret JSON 无效: %s", e)
		}
		ak := firstNonEmpty(m["access_key"], m["access_key_id"], m["AccessKey"], m["AccessKeyId"])
		sk := firstNonEmpty(m["secret_key"], m["secret_access_key"], m["SecretKey"], m["SecretAccessKey"])
		return strings.TrimSpace(ak), strings.TrimSpace(sk), nil
	}
	if i := strings.IndexByte(s, ':'); i > 0 && !strings.Contains(s, "\n") {
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), nil
	}
	lines := strings.Split(s, "\n")
	if len(lines) >= 2 {
		return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1]), nil
	}
	return "", "", exception.NewBadRequest("object_storage Secret 格式无法识别，请使用 JSON access_key/secret_key")
}

// parseS3Credential 解析对象存储凭证（**两种形态都支持** ✓）：
//
//	形态 1（历史 / 手工登记）：设施自持密钥，明文本身就是 AK/SK 组合
//	  （JSON `{"access_key","secret_key"}` / `ak:sk` / 两行 ✓）；
//	形态 2（推荐 ✓）：设施直接引用**组件声明的密钥** —— 主值是 secret_key、
//	  access_key 在 `metadata` ✓（与 system_component.CredentialMetadata 同一约定 ✓）。
//
// 形态 2 是"轮换密钥自动跟随"的前提 ✓：设施与容器拿到的是**同一个密钥** ✓，
// 不再是一份不会随轮换更新的复制品 ✗。
func parseS3Credential(sec *secret.Secret) (accessKey, secretKey string, err error) {
	if sec == nil {
		return "", "", nil
	}
	raw := strings.TrimSpace(sec.SecretValue)
	// 形态 1：明文本身就是 AK/SK 组合 ⇒ 交给既有解析器（含 JSON ✓）
	if strings.HasPrefix(raw, "{") {
		return ParseS3SecretValue([]byte(raw))
	}
	// 形态 2：access_key 在 metadata、主值是 secret_key ✓
	if ak := strings.TrimSpace(sec.MetaData["access_key"]); ak != "" && raw != "" {
		return ak, raw, nil
	}
	return ParseS3SecretValue([]byte(raw))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parseBoolLabel(v string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func parseIntLabel(v string, def int) int {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func parseInt64Label(v string, def int64) int64 {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// IsObjectStorageNotConfigured 判断是否为未登记设施错误。
func IsObjectStorageNotConfigured(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "OBJECT_STORAGE_NOT_CONFIGURED")
}

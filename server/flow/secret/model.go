package secret

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

var secretNameRegex = regexp.MustCompile(`^[a-z0-9_]+$`)

const (
	EncryptTypeApp = "application"
	MaskedValue    = "******"
)

func NewSecret(spec *CreateSecretSpec) *Secret {
	if spec == nil {
		spec = NewCreateSecretSpec()
	}
	st := NormalizeStatus(spec.Status)
	if st == "" {
		st = STATUS_ACTIVE
	}
	return &Secret{
		Id:               uuid.NewString(),
		CreateAt:         time.Now(),
		CreateSecretSpec: *spec,
		SecretStatus: SecretStatus{
			Status: st,
		},
	}
}

func NewCreateSecretSpec() *CreateSecretSpec {
	return &CreateSecretSpec{
		Domain:           DOMAIN_DELIVERY,
		UpdateSecretSpec: *NewUpdateSecretSpec(),
	}
}

func NewUpdateSecretSpec() *UpdateSecretSpec {
	return &UpdateSecretSpec{
		EncryptType:   EncryptTypeApp,
		SecretKind:    KindGeneral,
		SecurityLevel: SECURITY_L1,
		SecretLabel:   map[string]string{LabelKeyKind: KindGeneral},
		AccessPolicy: AccessPolicy{
			Mode:  ACCESS_OPEN,
			Rules: []AccessRule{},
		},
		SharePolicy: SharePolicy{
			Mode:              SHARE_NONE,
			AllowedNamespaces: []string{},
		},
		StoragePolicy: StoragePolicy{
			Engine:      "",
			MaxVersions: 5,
		},
		RotationPolicy: RotationPolicy{
			Mode: ROTATION_MANUAL,
		},
		LifecyclePolicy: DefaultLifecyclePolicyForLevel(SECURITY_L1),
		SecretExtension: map[string]string{},
		MetaData:        map[string]string{},
	}
}

type CreateSecretSpec struct {
	Namespace  string `json:"namespace" gorm:"column:namespace;type:varchar(100);uniqueIndex:idx_ns_secret_name" description:"所属空间编码" diff:"-"`
	SecretName string `json:"secret_name" validate:"required" gorm:"column:secret_name;type:varchar(128);uniqueIndex:idx_ns_secret_name" diff:"-" description:"secret name"`
	CreateBy   string `json:"create_by" gorm:"column:create_by;type:varchar(60)" diff:"-" description:"创建人"`
	// Domain 产品目录归属；创建时写入，更新忽略（见 DESIGN「产品域」）
	Domain DOMAIN `json:"domain" gorm:"column:domain;type:varchar(32);index;default:delivery" diff:"产品域" description:"Domain 产品目录归属；创建时写入，更新忽略（见 DESIGN「产品域」）"`
	// Status 创建态；pending 允许空密文。写入 SecretStatus，不另落列
	Status STATUS `json:"status,omitempty" gorm:"-" description:"Status 创建态；pending 允许空密文。写入 SecretStatus，不另落列"`
	// AllowManagedPlatformCIProvision 内部：开通平台 CI 可写托管标签 / 约定名（勿经 JSON 伪造）
	AllowManagedPlatformCIProvision bool `json:"-" gorm:"-" diff:"-"`
	UpdateSecretSpec                `diff:"密钥"`
}

func (r *CreateSecretSpec) Validate() error {
	if err := r.UpdateSecretSpec.ApplyRequestSealed(); err != nil {
		return err
	}
	r.Domain = NormalizeDomain(r.Domain)
	if !IsValidDomain(r.Domain) {
		return exception.NewBadRequest("domain 无效，可选: delivery/ops")
	}
	r.UpdateSecretSpec.Normalize()
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !secretNameRegex.MatchString(r.SecretName) {
		return exception.NewBadRequest("secret_name 只能包含小写字母、数字、下划线")
	}
	st := NormalizeStatus(r.Status)
	if st != "" && !IsValidStatus(st) {
		return exception.NewBadRequest("status 无效，可选: active/pending/inactive")
	}
	if IsReferenceKind(r.SecretKind) {
		if strings.TrimSpace(r.RefSecretId) == "" {
			return exception.NewBadRequest("引用类型 Secret 必须指定 ref_secret_id")
		}
		r.SecretValue = ""
	} else if strings.TrimSpace(r.SecretValue) == "" {
		if st != STATUS_PENDING {
			return exception.NewBadRequest("secret_value is required（pending 占位除外）")
		}
	}
	if strings.TrimSpace(r.OwnerUser) == "" && strings.TrimSpace(r.CreateBy) == "" {
		return exception.NewBadRequest("owner_user 必填（缺省可用 create_by）")
	}
	return r.UpdateSecretSpec.Validate()
}

func NormalizeStatus(s STATUS) STATUS {
	return STATUS(strings.ToLower(strings.TrimSpace(string(s))))
}

func IsValidStatus(s STATUS) bool {
	switch NormalizeStatus(s) {
	case STATUS_ACTIVE, STATUS_PENDING, STATUS_INACTIVE:
		return true
	default:
		return false
	}
}

type UpdateSecretSpec struct {
	EncryptType string `json:"encrypt_type" gorm:"column:encrypt_type;type:varchar(32)" diff:"-"`
	SecretValue string `json:"secret_value" gorm:"column:secret_value;type:text" diff:"-"`
	// SecretValueSealed 请求加密：客户端用平台公钥密封的密文；与 secret_value 二选一
	SecretValueSealed *SealedField `json:"secret_value_sealed,omitempty" gorm:"-" diff:"-"`
	SecretDesc  string `json:"secret_desc" gorm:"column:secret_desc;type:text" diff:"描述"`
	SecretKind    string         `json:"secret_kind" gorm:"column:secret_kind;type:varchar(32);index;default:general" diff:"用途类型"`
	SecurityLevel SECURITY_LEVEL `json:"security_level" gorm:"column:security_level;type:varchar(32);index;default:l1" diff:"安全等级"`
	// RefSecretId 引用目标 Secret Id（仅 secret_kind=reference；一级指针，不可再指向引用）
	RefSecretId string `json:"ref_secret_id" gorm:"column:ref_secret_id;type:varchar(64);index" diff:"引用目标" description:"RefSecretId 引用目标 Secret Id（仅 secret_kind=reference；一级指针，不可再指向引用）"`
	// OwnerServiceAccountId 可选：归属的 Service Account（凭证中心 Owner；以 service_account 身份取密时始终允许）
	OwnerServiceAccountId uint64 `json:"owner_service_account_id,omitempty" gorm:"column:owner_service_account_id;index" diff:"归属服务账号" description:"归属 Service Account Id"`
	// OwnerUser 负责人（自然人；人读通知主责；默认 CreateBy）
	OwnerUser string `json:"owner_user,omitempty" gorm:"column:owner_user;type:varchar(128);index" diff:"负责人" description:"负责人用户名"`
	// MaintainerUsers 维护人（自然人列表）
	MaintainerUsers []string `json:"maintainer_users,omitempty" gorm:"column:maintainer_users;serializer:json;type:json" diff:"维护人" description:"维护人用户名列表"`
	SecretLabel map[string]string `json:"secret_label" gorm:"column:secret_label;serializer:json" diff:"标签"`
	// AccessPolicy 访问策略（本空间谁可取明文；引用类型也在本空间生效）
	AccessPolicy AccessPolicy `json:"access_policy" gorm:"column:access_policy;serializer:json;type:json" diff:"访问策略" description:"AccessPolicy 访问策略（本空间谁可取明文；引用类型也在本空间生效）"`
	// SharePolicy 跨空间引用授权（仅值类型 Secret；授权后其它空间可创建引用指针）
	SharePolicy SharePolicy `json:"share_policy" gorm:"column:share_policy;serializer:json;type:json" diff:"共享授权" description:"SharePolicy 跨空间引用授权（仅值类型 Secret；授权后其它空间可创建引用指针）"`
	// StoragePolicy 存储策略
	StoragePolicy StoragePolicy `json:"storage_policy" gorm:"column:storage_policy;serializer:json;type:json" diff:"存储策略" description:"StoragePolicy 存储策略"`
	// RotationPolicy 轮转策略
	RotationPolicy RotationPolicy `json:"rotation_policy" gorm:"column:rotation_policy;serializer:json;type:json" diff:"轮转策略" description:"RotationPolicy 轮转策略"`
	// LifecyclePolicy 凭证到期 + 通知（见 LIFECYCLE_NOTIFY_DESIGN）
	LifecyclePolicy LifecyclePolicy `json:"lifecycle_policy" gorm:"column:lifecycle_policy;serializer:json;type:json" diff:"生命周期" description:"LifecyclePolicy 到期与通知"`
	// CurrentVersion 当前版本号（与 SecretVersion 对齐）
	CurrentVersion int `json:"current_version" gorm:"column:current_version;type:int;default:1" diff:"-" description:"CurrentVersion 当前版本号（与 SecretVersion 对齐）"`
	SecretExtension map[string]string `json:"secret_extension" gorm:"column:secret_extension;serializer:json" diff:"扩展属性"`
	MetaData        map[string]string `json:"metadata" gorm:"column:metadata;serializer:json;type:json" diff:"元数据"`
}

func (r *UpdateSecretSpec) ApplyRequestSealed() error {
	if r == nil || r.SecretValueSealed == nil {
		return nil
	}
	jwe := strings.TrimSpace(r.SecretValueSealed.JWE)
	if jwe == "" {
		r.SecretValueSealed = nil
		return nil
	}
	if strings.TrimSpace(r.SecretValue) != "" {
		return exception.NewBadRequest("secret_value and secret_value_sealed are mutually exclusive")
	}
	plain, err := encryption.UnsealRequestJWE(jwe)
	if err != nil {
		return err
	}
	r.SecretValue = plain
	r.SecretValueSealed = nil
	return nil
}

func (r *UpdateSecretSpec) Validate() error {
	if r == nil {
		return nil
	}
	if err := r.ApplyRequestSealed(); err != nil {
		return err
	}
	r.Normalize()
	if !IsValidKind(r.SecretKind) {
		return exception.NewBadRequest("secret_kind 无效")
	}
	if !IsValidSecurityLevel(r.SecurityLevel) {
		return exception.NewBadRequest("security_level 无效，可选: l1/l2/l3/l4")
	}
	if IsReferenceKind(r.SecretKind) {
		if strings.TrimSpace(r.RefSecretId) == "" {
			return exception.NewBadRequest("引用类型 Secret 必须指定 ref_secret_id")
		}
		// 引用不参与本地轮转；共享授权只挂在目标上
		r.SharePolicy = SharePolicy{Mode: SHARE_NONE, AllowedNamespaces: []string{}}
		r.RotationPolicy = RotationPolicy{Mode: ROTATION_MANUAL}
		r.SecretValue = ""
	} else {
		r.RefSecretId = ""
	}
	if err := ValidatePoliciesByLevel(r.SecurityLevel, &r.AccessPolicy, &r.StoragePolicy, &r.RotationPolicy); err != nil {
		return err
	}
	if err := ValidateLifecycleForLevel(r.SecurityLevel, &r.LifecyclePolicy, &r.RotationPolicy); err != nil {
		return err
	}
	return validator.Validate(r)
}

func (r *UpdateSecretSpec) Normalize() {
	if r == nil {
		return
	}
	r.SecurityLevel = NormalizeSecurityLevel(r.SecurityLevel)
	if r.SecretLabel == nil {
		r.SecretLabel = map[string]string{}
	}
	kind := strings.TrimSpace(r.SecretKind)
	if kind == "" {
		kind = r.SecretLabel[LabelKeyKind]
	}
	kind = NormalizeKind(kind)
	r.SecretKind = kind
	r.SecretLabel[LabelKeyKind] = kind
	r.RefSecretId = strings.TrimSpace(r.RefSecretId)

	r.AccessPolicy.Normalize()
	r.SharePolicy.Normalize()
	r.StoragePolicy.Normalize()
	r.RotationPolicy.Normalize()
	r.LifecyclePolicy.Normalize()
	r.OwnerUser = strings.TrimSpace(r.OwnerUser)
	r.MaintainerUsers = NormalizeOwnerUserList(r.MaintainerUsers)
	if r.CurrentVersion <= 0 {
		r.CurrentVersion = 1
	}
	if r.SecretExtension == nil {
		r.SecretExtension = map[string]string{}
	}
	if r.MetaData == nil {
		r.MetaData = map[string]string{}
	}
}

func (r *UpdateSecretSpec) Kind() string {
	if r == nil {
		return KindGeneral
	}
	if k := strings.TrimSpace(r.SecretKind); k != "" {
		return NormalizeKind(k)
	}
	if r.SecretLabel != nil {
		return NormalizeKind(r.SecretLabel[LabelKeyKind])
	}
	return KindGeneral
}

func (r *UpdateSecretSpec) SetKind(kind string) {
	if r == nil {
		return
	}
	if r.SecretLabel == nil {
		r.SecretLabel = map[string]string{}
	}
	k := NormalizeKind(kind)
	r.SecretKind = k
	r.SecretLabel[LabelKeyKind] = k
}

type Secret struct {
	Id       string     `json:"id" gorm:"column:id;primaryKey" diff:"-" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" diff:"-" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" diff:"-" description:"更新时间"`
	UpdateBy string     `json:"update_by" gorm:"column:update_by;type:varchar(60)" diff:"-" description:"更新人"`
	CreateSecretSpec `diff:"密钥"`
	SecretStatus SecretStatus `json:"secret_status" gorm:"column:secret_status;serializer:json" diff:"-" description:"secret status"`
	// RefTarget 引用目标摘要（管理端展示；非落库）
	RefTarget *SecretRefTarget `json:"ref_target,omitempty" gorm:"-" description:"RefTarget 引用目标摘要（管理端展示；非落库）"`
	// LifecycleSummary 到期/轮转提醒投影（管理端展示；非落库）
	LifecycleSummary *LifecycleSummary `json:"lifecycle_summary,omitempty" gorm:"-" description:"生命周期摘要"`
	// LastBackendVersion 最近一次 WriteMaterial 返回的外部引擎版本（非落库）
	LastBackendVersion int `json:"-" gorm:"-" diff:"-"`
}

// SecretRefTarget 一级指针指向的目标 Secret 摘要。
type SecretRefTarget struct {
	Id         string `json:"id" description:"资源 Id"`
	Namespace  string `json:"namespace" description:"所属空间 code"`
	SecretName string `json:"secret_name" description:"secret name"`
	SecretKind string `json:"secret_kind" description:"secret kind"`
}

func (s *Secret) TableName() string { return "mflow_secrets" }

func (s *Secret) String() string { return pretty.ToJSON(s) }

func (s *Secret) Normalize() {
	if s == nil {
		return
	}
	s.Domain = NormalizeDomain(s.Domain)
	s.UpdateSecretSpec.Normalize()
}

func (s *Secret) Encrypt() error {
	// 兼容旧调用：等价于 application 引擎 WriteMaterial（无 Registry）
	plain := s.SecretValue
	return WriteMaterial(context.Background(), nil, s, plain)
}

func (s *Secret) Decrypt() error {
	return ReadMaterial(context.Background(), nil, s)
}

func (s *Secret) Desensitize() *Secret {
	if s == nil {
		return nil
	}
	cp := *s
	cp.SecretValue = MaskedValue
	if cp.MetaData == nil {
		cp.MetaData = map[string]string{}
	}
	return &cp
}

type SecretStatus struct {
	Status     STATUS `json:"status" description:"状态"`
	StatusDesc string `json:"status_desc" description:"status desc"`
}

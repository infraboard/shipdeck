package secret

import (
	"time"

	"github.com/google/uuid"
)

// SecretVersion 历史密文版本（独立表，禁止写入 Event）
type SecretVersion struct {
	Id             string         `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	SecretId       string         `json:"secret_id" gorm:"column:secret_id;type:varchar(64);index;uniqueIndex:idx_secret_ver" description:"secret Id"`
	Version        int            `json:"version" gorm:"column:version;type:int;uniqueIndex:idx_secret_ver" description:"版本"`
	SecretValue    string         `json:"-" gorm:"column:secret_value;type:text"`
	BackendVersion int            `json:"backend_version,omitempty" gorm:"column:backend_version;type:int;default:0" description:"外部引擎版本号（如 Vault KV v2）"`
	CreateAt       time.Time      `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	CreateBy       string         `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	Status         VERSION_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	Note           string         `json:"note" gorm:"column:note;type:varchar(256)"`
}

func (v *SecretVersion) TableName() string { return "mflow_secret_versions" }

// SecretVersionView 对外视图（无密文）
type SecretVersionView struct {
	Id             string         `json:"id" description:"资源 Id"`
	SecretId       string         `json:"secret_id" description:"secret Id"`
	Version        int            `json:"version" description:"版本"`
	BackendVersion int            `json:"backend_version,omitempty" description:"外部引擎版本号"`
	CreateAt       time.Time      `json:"create_at" description:"创建时间"`
	CreateBy       string         `json:"create_by" description:"创建人"`
	Status         VERSION_STATUS `json:"status" description:"状态"`
	Note           string         `json:"note" description:"备注"`
}

func (v *SecretVersion) View() *SecretVersionView {
	if v == nil {
		return nil
	}
	return &SecretVersionView{
		Id:             v.Id,
		SecretId:       v.SecretId,
		Version:        v.Version,
		BackendVersion: v.BackendVersion,
		CreateAt:       v.CreateAt,
		CreateBy:       v.CreateBy,
		Status:         v.Status,
		Note:           v.Note,
	}
}

func NewSecretVersion(secretID, cipher, createBy, note string, version int, status VERSION_STATUS) *SecretVersion {
	return &SecretVersion{
		Id:          uuid.NewString(),
		SecretId:    secretID,
		Version:     version,
		SecretValue: cipher,
		CreateAt:    time.Now(),
		CreateBy:    createBy,
		Status:      status,
		Note:        note,
	}
}

func NewSecretVersionWithBackend(secretID, cipher, createBy, note string, version, backendVersion int, status VERSION_STATUS) *SecretVersion {
	v := NewSecretVersion(secretID, cipher, createBy, note, version, status)
	v.BackendVersion = backendVersion
	return v
}

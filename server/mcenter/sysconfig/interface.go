package sysconfig

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/storagegrade"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const APP_NAME = "sysconfig"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	GetStorageRetention(ctx context.Context) (*storagegrade.RetentionConfig, error)
	UpdateStorageRetention(ctx context.Context, cfg *storagegrade.RetentionConfig, updateBy string) (*storagegrade.RetentionConfig, error)
	Get(ctx context.Context, key string) (*Config, error)
	Put(ctx context.Context, key string, value any, updateBy string) (*Config, error)
}

// Config 系统级 KV 配置。
type Config struct {
	Key      string     `gorm:"column:key;type:varchar(128);primaryKey" json:"key"`
	Value    string     `gorm:"column:value;type:json" json:"value"`
	UpdateBy string     `gorm:"column:update_by;type:varchar(100)" json:"update_by,omitempty"`
	UpdateAt *time.Time `gorm:"column:update_at;autoUpdateTime" json:"update_at,omitempty"`
	CreateAt *time.Time `gorm:"column:create_at;autoCreateTime" json:"create_at,omitempty"`
}

func (Config) TableName() string {
	return "devops_sys_configs"
}

func (c *Config) String() string {
	return pretty.ToJSON(c)
}

func (c *Config) Unmarshal(dst any) error {
	if c == nil || strings.TrimSpace(c.Value) == "" {
		return fmt.Errorf("empty config value")
	}
	return json.Unmarshal([]byte(c.Value), dst)
}

func MarshalValue(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

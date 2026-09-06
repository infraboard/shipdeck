package impl

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/storagegrade"
	"github.com/infraboard/shipdeck/server/mcenter/sysconfig"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&SysConfigServiceImpl{})
}

var _ sysconfig.Service = (*SysConfigServiceImpl)(nil)
var _ storagegrade.RetentionProvider = (*SysConfigServiceImpl)(nil)

type SysConfigServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *SysConfigServiceImpl) Name() string {
	return sysconfig.APP_NAME
}

func (i *SysConfigServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&sysconfig.Config{}); err != nil {
			return err
		}
	}
	storagegrade.SetRetentionProvider(i)
	return nil
}

func (i *SysConfigServiceImpl) Get(ctx context.Context, key string) (*sysconfig.Config, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, exception.NewBadRequest("key is required")
	}
	ins := &sysconfig.Config{}
	err := datasource.DBFromCtx(ctx).Where("`key` = ?", key).First(ins).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("config %s not found", key)
		}
		return nil, err
	}
	return ins, nil
}

func (i *SysConfigServiceImpl) Put(ctx context.Context, key string, value any, updateBy string) (*sysconfig.Config, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, exception.NewBadRequest("key is required")
	}
	raw, err := sysconfig.MarshalValue(value)
	if err != nil {
		return nil, exception.NewBadRequest("invalid value: %s", err.Error())
	}
	now := time.Now()
	ins := &sysconfig.Config{
		Key:      key,
		Value:    raw,
		UpdateBy: updateBy,
		UpdateAt: &now,
	}
	existing, err := i.Get(ctx, key)
	if err != nil {
		if exception.IsNotFoundError(err) {
			ins.CreateAt = &now
			if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
				return nil, err
			}
			return ins, nil
		}
		return nil, err
	}
	ins.CreateAt = existing.CreateAt
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *SysConfigServiceImpl) GetStorageRetention(ctx context.Context) (*storagegrade.RetentionConfig, error) {
	cfg := storagegrade.DefaultRetentionConfig()
	ins, err := i.Get(ctx, storagegrade.ConfigKeyStorageRetention)
	if err != nil {
		if exception.IsNotFoundError(err) {
			return &cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal([]byte(ins.Value), &cfg); err != nil {
		i.log.Warn().Err(err).Msg("invalid stored retention, using default")
		cfg = storagegrade.DefaultRetentionConfig()
	}
	cfg.Normalize()
	return &cfg, nil
}

func (i *SysConfigServiceImpl) UpdateStorageRetention(ctx context.Context, cfg *storagegrade.RetentionConfig, updateBy string) (*storagegrade.RetentionConfig, error) {
	if cfg == nil {
		return nil, exception.NewBadRequest("config is required")
	}
	cfg.Normalize()
	if _, err := i.Put(ctx, storagegrade.ConfigKeyStorageRetention, cfg, updateBy); err != nil {
		return nil, err
	}
	return cfg, nil
}

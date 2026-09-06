package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

func init() {
	ioc.Controller().Registry(&NamespaceServiceImpl{})
}

var _ namespace.Service = (*NamespaceServiceImpl)(nil)

type NamespaceServiceImpl struct {
	ioc.ObjectImpl
}

func (i *NamespaceServiceImpl) Init() error {
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(&namespace.Namespace{}); err != nil {
			return err
		}
	}
	ctx := context.Background()
	if err := i.ensureDefaultNamespace(ctx); err != nil {
		return err
	}
	return i.ensureSystemNamespace(ctx)
}

func (i *NamespaceServiceImpl) Name() string {
	return namespace.AppName
}

func (i *NamespaceServiceImpl) ensureDefaultNamespace(ctx context.Context) error {
	return i.ensureBuiltinNamespace(ctx, namespace.DEFAULT_NS_NAME, "公共空间", "系统默认项目空间，用于基础资源隔离")
}

func (i *NamespaceServiceImpl) ensureSystemNamespace(ctx context.Context) error {
	// 名称：系统空间；编码：system
	return i.ensureBuiltinNamespace(ctx, namespace.SYSTEM_NS_CODE, namespace.SYSTEM_NS_NAME, "平台系统空间，承载全局/平台级资源，不允许删除")
}

func (i *NamespaceServiceImpl) ensureBuiltinNamespace(ctx context.Context, code, name, desc string) error {
	db := datasource.DBFromCtx(ctx)
	ins := &namespace.Namespace{}
	err := db.Where("code = ?", code).First(ins).Error
	if err == nil {
		needSave := false
		if code == namespace.SYSTEM_NS_CODE && ins.Name != name {
			ins.Name = name
			needSave = true
		}
		// 内置标记用 code 表达，清理历史 labels.system=true
		if ins.Labels != nil {
			if _, ok := ins.Labels["system"]; ok {
				cleaned := map[string]string{}
				for k, v := range ins.Labels {
					if k == "system" {
						continue
					}
					cleaned[k] = v
				}
				ins.Labels = cleaned
				needSave = true
			}
		}
		if !needSave {
			return nil
		}
		return db.Model(ins).Select("name", "labels").Updates(ins).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	created := namespace.NewNamespace()
	created.Code = code
	created.Name = name
	created.Description = desc
	created.Enabled = true
	created.Labels = map[string]string{}
	created.CreateBy = "system"
	created.OwnerUserId = 1
	created.Extras = map[string]string{}
	return db.Create(created).Error
}

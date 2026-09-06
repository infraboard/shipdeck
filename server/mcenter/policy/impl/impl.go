package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&PolicyServiceImpl{})
}

var _ policy.Service = (*PolicyServiceImpl)(nil)

type PolicyServiceImpl struct {
	ioc.ObjectImpl
	log     *zerolog.Logger
	roleSvc role.Service
}

func (i *PolicyServiceImpl) Init() error {
	i.log = log.Sub(policy.AppName)
	i.roleSvc = role.GetService()

	if datasource.Get().AutoMigrate {
		err := datasource.DB().AutoMigrate(&policy.Policy{})
		if err != nil {
			return err
		}
	}
	return i.migrateToSingleRole(context.Background())
}

func (i *PolicyServiceImpl) Name() string {
	return policy.AppName
}

// migrateToSingleRole 将历史「一用户×空间多角色」拆成单角色行，并回填 grant_type。
func (i *PolicyServiceImpl) migrateToSingleRole(ctx context.Context) error {
	db := datasource.DBFromCtx(ctx)
	var items []*policy.Policy
	if err := db.Find(&items).Error; err != nil {
		return err
	}
	for _, item := range items {
		item.EnsureRoleIds()
		if item.GrantType == "" {
			if item.ExpiredAt != nil {
				item.GrantType = policy.GrantTemporary
			} else {
				item.GrantType = policy.GrantPermanent
			}
		}
		if item.Source == "" {
			item.Source = policy.SourceManual
		}

		if len(item.RoleIds) <= 1 {
			if item.RoleId == 0 && len(item.RoleIds) == 1 {
				item.RoleId = item.RoleIds[0]
			}
			if item.RoleId > 0 {
				item.RoleIds = []uint64{item.RoleId}
			}
			if err := db.Model(item).Select("role_id", "role_ids", "grant_type", "source").Updates(item).Error; err != nil {
				return err
			}
			continue
		}

		// 多角色：原行保留第一个，其余新建
		first := item.RoleIds[0]
		rest := item.RoleIds[1:]
		item.RoleId = first
		item.RoleIds = []uint64{first}
		if err := db.Model(item).Select("role_id", "role_ids", "grant_type", "source").Updates(item).Error; err != nil {
			return err
		}
		for _, rid := range rest {
			var count int64
			if err := db.Model(&policy.Policy{}).
				Where("user_id = ? AND namespace = ? AND role_id = ?", item.UserId, item.Namespace, rid).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			ins := policy.NewPolicy()
			ins.CreatePolicyRequest = policy.CreatePolicyRequest{
				RoleId:    rid,
				RoleIds:   []uint64{rid},
				UserId:    item.UserId,
				Namespace: item.Namespace,
				Enabled:   item.Enabled,
				GrantType: item.GrantType,
				ExpiredAt: item.ExpiredAt,
				Source:    item.Source,
				RequestId: item.RequestId,
			}
			if err := db.Create(ins).Error; err != nil {
				return err
			}
		}
		i.log.Info().
			Uint64("policy_id", item.Id).
			Uint64("user_id", item.UserId).
			Str("namespace", item.Namespace).
			Int("split", len(rest)+1).
			Msg("migrated multi-role policy")
	}
	return nil
}

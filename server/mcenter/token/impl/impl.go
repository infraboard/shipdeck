package impl

import (
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"

	// password
	_ "github.com/infraboard/shipdeck/server/mcenter/token/issuer/password"
)

func init() {
	ioc.Controller().Registry(&TokenServiceImpl{
		AutoRefresh:      true,
		RereshTTLSecond:  1 * 60 * 60,
		ExpiredTTLSecond: 1 * 60 * 60,
	})
}

var _ token.Service = (*TokenServiceImpl)(nil)

type TokenServiceImpl struct {
	ioc.ObjectImpl
	user   user.Service
	policy policy.Service
	ns     namespace.Service
	log    *zerolog.Logger

	// Password颁发的Token 过去时间由系统配置, 不允许用户自己设置
	ExpiredTTLSecond int `json:"expired_ttl_second" toml:"expired_ttl_second" yaml:"expired_ttl_second" env:"EXPIRED_TTL_SECOND" description:"Password颁发的Token 过去时间由系统配置, 不允许用户自己设置"`
	// 自动刷新, 直接刷新Token的过期时间，而不是生成一个新Token
	AutoRefresh bool `json:"auto_refresh" toml:"auto_refresh" yaml:"auto_refresh" env:"AUTO_REFRESH" description:"自动刷新, 直接刷新Token的过期时间，而不是生成一个新Token"`
	// 刷新TTL
	RereshTTLSecond uint64 `json:"refresh_ttl" toml:"refresh_ttl" yaml:"refresh_ttl" env:"REFRESH_TTL" description:"刷新TTL"`
	// Api最多多少个
	MaxActiveApiToken uint8 `json:"max_active_api_token" toml:"max_active_api_token" yaml:"max_active_api_token" env:"MAX_ACTIVE_API_TOKEN" description:"Api最多多少个"`

	refreshDuration time.Duration
	expiredDuration time.Duration
}

func (i *TokenServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	i.user = user.GetService()
	i.policy = policy.GetService()
	i.ns = namespace.GetService()
	i.refreshDuration = time.Duration(i.RereshTTLSecond) * time.Second
	i.expiredDuration = time.Duration(i.ExpiredTTLSecond) * time.Second
	if i.MaxActiveApiToken == 0 {
		i.MaxActiveApiToken = 20
	}

	if datasource.Get().AutoMigrate {
		err := datasource.DB().AutoMigrate(&token.Token{})
		if err != nil {
			return err
		}
	}
	return nil
}

func (i *TokenServiceImpl) Name() string {
	return token.AppName
}

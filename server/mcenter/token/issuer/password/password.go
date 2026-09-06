package password

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
)

func init() {
	ioc.Config().Registry(&PasswordTokenIssuer{})
}

type PasswordTokenIssuer struct {
	ioc.ObjectImpl
	user user.Service
}

func (p *PasswordTokenIssuer) Name() string {
	return "password_token_issuer"
}

func (p *PasswordTokenIssuer) Init() error {
	p.user = user.GetService()
	token.RegistryIssuer(token.ISSUER_PASSWORD, p)
	return nil
}

func (p *PasswordTokenIssuer) IssueToken(ctx context.Context, parameter token.IssueParameter) (*token.Token, error) {
	// 1. 查询用户
	uReq := user.NewDescribeUserRequestByUserName(parameter.Username())
	u, err := p.user.DescribeUser(ctx, uReq)
	if err != nil {
		if exception.IsNotFoundError(err) {
			return nil, exception.NewUnauthorized("登录失败, 用户名或者密码错误").WithData(err)
		}
		return nil, err
	}

	if u.IsServiceAccount() {
		return nil, exception.NewUnauthorized("Service Account 不允许密码登录，请使用 API Key")
	}

	// 2. 比对密码
	err = u.CheckPassword(parameter.Password())
	if err != nil {
		return nil, exception.NewUnauthorized("登录失败, 用户名或者密码错误").WithData(err)
	}

	// 3. 颁发token
	tk := token.NewToken()
	tk.UserId = u.Id
	tk.UserName = u.UserName
	tk.IsAdmin = u.IsAdmin
	tk.NamespaceName = namespace.DEFAULT_NS_NAME
	return tk, nil
}

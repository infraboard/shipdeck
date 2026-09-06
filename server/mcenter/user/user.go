package user

import (
	"context"
	"slices"
	"fmt"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "user"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

// 定义User包的能力 就是接口定义
// 站在使用放的角度来定义的   userSvc.Create(ctx, req), userSvc.DeleteUser(id)
// 接口定义好了，不要试图 随意修改接口， 要保证接口的兼容性
type Service interface {
	// 创建用户
	CreateUser(context.Context, *CreateUserRequest) (*User, error)
	// 更新用户（用户名不可改）
	UpdateUser(context.Context, *UpdateUserRequest) (*User, error)
	// 删除用户
	DeleteUser(context.Context, *DeleteUserRequest) (*User, error)
	// 查询用户详情
	DescribeUser(context.Context, *DescribeUserRequest) (*User, error)
	// 查询用户列表
	QueryUser(context.Context, *QueryUserRequest) (*types.Set[*User], error)
	// 修改密码
	ChangePassword(context.Context, *ChangePasswordRequest) error
}

func NewQueryUserRequest() *QueryUserRequest {
	return &QueryUserRequest{
		PageRequest: request.NewDefaultPageRequest(),
		UserIds:     []uint64{},
	}
}

type QueryUserRequest struct {
	*request.PageRequest
	UserIds          []uint64 `form:"user" json:"user"`
	UserKind         string   `form:"user_kind" json:"user_kind"`
	PrimaryNamespace string   `form:"primary_namespace" json:"primary_namespace"`
}

func (r *QueryUserRequest) AddUser(userIds ...uint64) *QueryUserRequest {
	for _, uid := range userIds {
		if !slices.Contains(r.UserIds, uid) {
			r.UserIds = append(r.UserIds, uid)
		}
	}
	return r
}

func NewDescribeUserRequestById(id string) *DescribeUserRequest {
	return &DescribeUserRequest{
		DescribeValue: id,
	}
}

func NewDescribeUserRequestByUserName(username string) *DescribeUserRequest {
	return &DescribeUserRequest{
		DescribeBy:    DESCRIBE_BY_USERNAME,
		DescribeValue: username,
	}
}

// 同时支持通过Id来查询，也要支持通过username来查询
type DescribeUserRequest struct {
	DescribeBy    DESCRIBE_BY `json:"describe_by"`
	DescribeValue string      `json:"describe_value"`
}

func NewDeleteUserRequest(id string) *DeleteUserRequest {
	return &DeleteUserRequest{
		Id: id,
	}
}

// 删除用户的请求
type DeleteUserRequest struct {
	Id string `json:"id" description:"资源 Id"`
}

func NewUpdateUserRequest() *UpdateUserRequest {
	return &UpdateUserRequest{}
}

// UpdateUserRequest 可编辑字段；user_name 创建后不可修改
type UpdateUserRequest struct {
	Id          uint64 `json:"id" description:"资源 Id"`
	NickName    string `json:"nick_name" description:"nick name"`
	Email       string `json:"email" description:"邮箱"`
	Mobile      string `json:"mobile" description:"mobile"`
	Description string `json:"description" description:"描述"`
	IsAdmin     bool   `json:"is_admin" description:"is admin"`
	// 是否支持接口调用（PAT / API Token）
	EnabledApi bool `json:"enabled_api" description:"是否支持接口调用（PAT / API Token）"`
}

func NewChangePasswordRequest() *ChangePasswordRequest {
	return &ChangePasswordRequest{}
}

type ChangePasswordRequest struct {
	UserId      uint64 `json:"-"`
	OldPassword string `json:"old_password" description:"旧密码"`
	NewPassword string `json:"new_password" description:"新密码"`
}

func (r *ChangePasswordRequest) Validate() error {
	if r.OldPassword == "" {
		return fmt.Errorf("请输入原密码")
	}
	if r.NewPassword == "" {
		return fmt.Errorf("请输入新密码")
	}
	if len(r.NewPassword) < 6 {
		return fmt.Errorf("新密码长度不能少于6位")
	}
	if r.OldPassword == r.NewPassword {
		return fmt.Errorf("新密码不能与原密码相同")
	}
	return nil
}

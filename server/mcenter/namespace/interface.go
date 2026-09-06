package namespace

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/common"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	AppName = "namespace"
)

func GetService() Service {
	return ioc.Controller().Get(AppName).(Service)
}

type Service interface {
	// 创建空间
	CreateNamespace(context.Context, *CreateNamespaceRequest) (*Namespace, error)
	// 查询空间
	QueryNamespace(context.Context, *QueryNamespaceRequest) (*types.Set[*Namespace], error)
	// 查询空间详情
	DescribeNamespace(context.Context, *DescribeNamespaceRequest) (*Namespace, error)
	// 更新空间
	UpdateNamespace(context.Context, *UpdateNamespaceRequest) (*Namespace, error)
	// 删除空间
	DeleteNamespace(context.Context, *DeleteNamespaceRequest) (*Namespace, error)
}

func NewQueryNamespaceRequest() *QueryNamespaceRequest {
	return &QueryNamespaceRequest{
		PageRequest:  *request.NewDefaultPageRequest(),
		NamespaceIds: []uint64{},
	}
}

type QueryNamespaceRequest struct {
	request.PageRequest
	// 关键词：匹配名称 / 编码 / 描述
	Keywords string `json:"keywords" form:"keywords" description:"关键词：匹配名称 / 编码 / 描述"`
	// 启用状态筛选
	Enabled *bool `json:"enabled" form:"enabled" description:"启用状态筛选"`
	// 负责人筛选
	OwnerUserId uint64 `json:"owner_user_id" form:"owner_user_id" description:"负责人筛选"`
	// 指定空间 ID 列表
	NamespaceIds []uint64 `json:"namespace_ids" form:"namespace_ids" description:"指定空间 ID 列表"`
	// 指定空间编码列表（按需解析名称，避免全表扫描）
	Codes []string `json:"codes" form:"codes" description:"指定空间编码列表（按需解析名称，避免全表扫描）"`
}

func (r *QueryNamespaceRequest) AddNamespaceIds(ids ...uint64) {
	for _, id := range ids {
		if !r.HasNamespaceIds(id) {
			r.NamespaceIds = append(r.NamespaceIds, id)
		}
	}
}

func (r *QueryNamespaceRequest) AddCodes(codes ...string) {
	for _, c := range codes {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if !r.HasCode(c) {
			r.Codes = append(r.Codes, c)
		}
	}
}

func (r *QueryNamespaceRequest) HasCode(code string) bool {
	for i := range r.Codes {
		if r.Codes[i] == code {
			return true
		}
	}
	return false
}

func (r *QueryNamespaceRequest) HasNamespaceIds(namespaceId uint64) bool {
	for i := range r.NamespaceIds {
		if r.NamespaceIds[i] == namespaceId {
			return true
		}
	}
	return false
}

func NewDescribeNamespaceRequest() *DescribeNamespaceRequest {
	return &DescribeNamespaceRequest{}
}

type DescribeNamespaceRequest struct {
	common.GetRequest
	// Code 空间编码；与 Id 二选一（优先 Id）
	Code string `json:"code,omitempty" description:"空间编码"`
}

func (r *DescribeNamespaceRequest) SetNamespaceId(id uint64) *DescribeNamespaceRequest {
	r.Id = id
	return r
}

func (r *DescribeNamespaceRequest) SetNamespaceCode(code string) *DescribeNamespaceRequest {
	r.Code = code
	return r
}

func NewUpdateNamespaceRequest() *UpdateNamespaceRequest {
	return &UpdateNamespaceRequest{}
}

type UpdateNamespaceRequest struct {
	common.GetRequest
	CreateNamespaceRequest
}

func NewDeleteNamespaceRequest() *DeleteNamespaceRequest {
	return &DeleteNamespaceRequest{}
}

type DeleteNamespaceRequest struct {
	common.GetRequest
	Operator string `json:"-"`
}

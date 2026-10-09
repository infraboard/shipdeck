package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/token/middleware"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"

	restfulspec "github.com/emicklei/go-restful-openapi/v2"
	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/gorestful"
)

func init() {
	ioc.Api().Registry(&DeployUnitRestfulApiHandler{})
}

type DeployUnitRestfulApiHandler struct {
	ioc.ObjectImpl
	svc deployunit.Service
}

func (h *DeployUnitRestfulApiHandler) Name() string { return deployunit.APP_NAME }

func (h *DeployUnitRestfulApiHandler) Init() error {
	h.svc = deployunit.GetService()
	tags := []string{"部署单元"}
	ws := gorestful.ObjectRouter(h)

	ws.Route(ws.GET("/catalog").To(h.GetDeployUnitCatalog).
		Doc("部署单元字典（状态等）").
		Notes("部署单元字典（状态等）。无筛选参数；返回枚举/选项供前端与集成方使用。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Writes(deployunit.DeployUnitCatalog{}).
		Returns(200, "OK", deployunit.DeployUnitCatalog{}))

	ws.Route(ws.GET("").To(h.QueryDeployUnit).
		Doc("部署单元列表").
		Notes("部署单元列表。支持分页与筛选（见 Query 参数）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.QueryParameter("keywords", "关键词").DataType("string")).
		Param(restful.QueryParameter("page_size", "页大小").DataType("integer")).
		Param(restful.QueryParameter("page_number", "页码").DataType("integer")).
		Param(restful.QueryParameter("app_id", "应用 Id").DataType("string")).
		Param(restful.QueryParameter("platform", "平台").DataType("string")).
		Param(restful.QueryParameter("kind", "形态").DataType("string")).
		Param(restful.QueryParameter("environment_id", "环境 Id").DataType("string")).
		Param(restful.QueryParameter("service_id", "服务 Id").DataType("string")).
		Param(restful.QueryParameter("status", "管理态").DataType("string")).
		Param(restful.QueryParameter("phase", "运行态").DataType("string")).
		Param(restful.QueryParameter("lane_id", "发布泳道").DataType("string")).
		Param(restful.QueryParameter("capacity_class", "容量大类").DataType("string")).
		Param(restful.QueryParameter("release_shape", "发布形态").DataType("string")).
		Param(restful.QueryParameter("slot_role", "槽位角色").DataType("string")).
		Param(restful.QueryParameter("unhealthy", "仅不健康（降级/失败/未知，或运行中就绪不足）").DataType("boolean")).
		Writes(DeployUnitSet{}).
		Returns(200, "OK", DeployUnitSet{}))

	ws.Route(ws.POST("/{id}/gateway_check").To(h.GatewayCheck).
		Doc("经网关测试本单元连通性").
		Notes("从数据面访问本单元已发布的路由，确认网关能到达该服务。探测路径只有被这条路由覆盖时才使用，避免打到同网关上的其它服务。全链路只测这一条，不顺着调用链往下打。需 deploy:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.GatewayCheckResult{}).
		Returns(200, "OK", deployunit.GatewayCheckResult{}))

	ws.Route(ws.POST("/{id}/slot_probe").To(h.SlotProbe).
		Doc("预发槽探活").
		Notes("控制面经集群访问预发工作负载的探测路径，不经过正式网关。需 deploy:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.GatewayCheckResult{}).
		Returns(200, "OK", deployunit.GatewayCheckResult{}))

	ws.Route(ws.GET("/{id}/workload-observe").To(h.ObserveWorkload).
		Doc("观测工作负载状态（K8s Deployment 等）").
		Notes("观测工作负载状态（K8s Deployment 等）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.WorkloadObserveResponse{}).
		Returns(200, "OK", deployunit.WorkloadObserveResponse{}))

	ws.Route(ws.GET("/{id}/workload-config").To(h.DescribeWorkloadConfig).
		Doc("获取部署配置（期望态 + manifests）").
		Notes("获取部署配置（期望态 + manifests）。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.WorkloadConfigResponse{}).
		Returns(200, "OK", deployunit.WorkloadConfigResponse{}))

	ws.Route(ws.POST("/{id}/workload-config/validate").To(h.ValidateWorkloadConfig).
		Doc("校验部署配置（静态 + K8s dry-run）").
		Notes("校验部署配置（静态 + K8s dry-run）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(deployunit.ValidateWorkloadConfigRequest{}).
		Writes(deployunit.ValidateWorkloadConfigResponse{}).
		Returns(200, "OK", deployunit.ValidateWorkloadConfigResponse{}))

	ws.Route(ws.PUT("/{id}/workload-config").To(h.SaveWorkloadConfig).
		Doc("保存部署配置（需 validation_token）").
		Notes("保存部署配置（需 validation_token）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(deployunit.SaveWorkloadConfigRequest{}).
		Writes(deployunit.WorkloadConfigResponse{}).
		Returns(200, "OK", deployunit.WorkloadConfigResponse{}))

	ws.Route(ws.GET("/{id}/rollback_plan").To(h.DescribeRollbackPlan).
		Doc("回滚到某版：对照计划").
		Notes("只读。选版对照与阻断原因。需 deploy:read。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Param(restful.QueryParameter("to_service_deploy_id", "目标成功记录 Id").DataType("string")).
		Param(restful.QueryParameter("focus", "previous=预选上一有 Diff 的成功版").DataType("string")).
		Writes(servicedeploy.RollbackPlan{}).
		Returns(200, "OK", servicedeploy.RollbackPlan{}))

	ws.Route(ws.POST("/{id}/rollback").To(h.RollbackDeployUnit).
		Doc("回滚到某版").
		Notes("把本单元制品+配置快照回到某次成功记录。须 mdeploy.deploy:rollback、执行审批；只过变更窗口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRollback)).
		Metadata(middleware.RequiredApproval(true)).
		Metadata(middleware.RequiredAudit(true)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(servicedeploy.RollbackDeployUnitRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.POST("/{id}/redeploy").To(h.RedeployDeployUnit).
		Doc("重新下发期望态（重建工作负载 + Service）").
		Notes("把本单元**当前期望态**重新下发一遍：重建工作负载与 Service，**不换制品、不动会话、不改容量**。"+
			"用于修「记录已收敛、集群未跟上」的形态漂移（如 Service 仍是 NodePort）。"+
			"版本推进请走发布会话的 deploy.roll。需 mdeploy.deploy:write；只过变更窗口。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(servicedeploy.RedeployDeployUnitRequest{}).
		Writes(servicedeploy.ServiceDeploy{}).
		Returns(200, "OK", servicedeploy.ServiceDeploy{}))

	ws.Route(ws.GET("/{id}").To(h.DescribeDeployUnit).
		Doc("部署单元详情").
		Notes("部署单元详情。路径参数见 Path；部分字段可能按 Query 展开装配。需鉴权；API Key / PAT 须具备本接口权限（见 x-perm）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployRead)).
		Metadata(middleware.OpenAPI(true)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.DeployUnit{}).
		Returns(200, "OK", deployunit.DeployUnit{}))

	ws.Route(ws.POST("/migrate_gateway").To(h.MigrateServiceGateway).
		Doc("批量迁移部署单元的网关设施").
		Notes("把「服务 × 环境」下的部署单元**成组**迁到目标网关设施：一次改完整组暴露方式 + backend_ref + gateway_facility_ref。"+
			"判据是**目标设施**的网关位置（集群内 ⇒ ClusterIP + Service DNS）。"+
			"响应回仍需**重新部署**的单元 —— 暴露方式变了，Service 必须重建才会丢掉 NodePort。需 deploy:write。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Metadata(middleware.OpenAPI(true)).
		Reads(deployunit.MigrateServiceGatewayRequest{}).
		Writes(deployunit.GatewayMigrationPlan{}).
		Returns(200, "OK", deployunit.GatewayMigrationPlan{}))

	ws.Route(ws.POST("").To(h.CreateDeployUnit).
		Doc("创建部署单元").
		Notes("创建部署单元。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Reads(deployunit.CreateDeployUnitRequest{}).
		Writes(deployunit.DeployUnit{}).
		Returns(200, "OK", deployunit.DeployUnit{}))

	ws.Route(ws.PUT("/{id}").To(h.UpdateDeployUnit).
		Doc("更新部署单元").
		Notes("更新部署单元。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(deployunit.UpdateDeployUnitRequest{}).
		Writes(deployunit.DeployUnit{}).
		Returns(200, "OK", deployunit.DeployUnit{}))

	ws.Route(ws.POST("/{id}/mark-released").To(h.MarkReleased).
		Doc("标记运行面已释放（保留部署单元与部署记录）").
		Notes("标记运行面已释放（保留部署单元与部署记录）。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Reads(deployunit.MarkReleasedRequest{}).
		Writes(deployunit.DeployUnit{}).
		Returns(200, "OK", deployunit.DeployUnit{}))

	ws.Route(ws.DELETE("/{id}").To(h.DeleteDeployUnit).
		Doc("删除部署单元").
		Notes("删除部署单元。请求体字段见 Schema；成功返回资源对象。需鉴权并具备对应权限（见 x-perm）。默认不对 API Key 开放，请使用用户会话或 PAT（若策略允许）。").
		Metadata(restfulspec.KeyOpenAPITags, tags).
		Metadata(middleware.Auth(true)).
		Metadata(middleware.RequiredPerm(permission.PermMdeployDeployWrite)).
		Param(restful.PathParameter("id", "部署单元 Id")).
		Writes(deployunit.DeployUnit{}).
		Returns(200, "OK", deployunit.DeployUnit{}))

	return nil
}

type DeployUnitSet struct {
	Total int64                    `json:"total" description:"总数"`
	Items []*deployunit.DeployUnit `json:"items" description:"列表项"`
}

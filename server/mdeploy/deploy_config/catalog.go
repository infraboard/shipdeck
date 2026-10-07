package deployconfig

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type CatalogResponse struct {
	Kinds           []*catalog.Option `json:"kinds" description:"形态枚举"`
	FileFormats     []*catalog.Option `json:"file_formats" description:"文件格式"`
	FileModes       []*catalog.Option `json:"file_modes" description:"文件模式"`
	Visibilities    []*catalog.Option `json:"visibilities" description:"可见性"`
	ShareScopes     []*catalog.Option `json:"share_scopes" description:"共享范围选项"`
	WriteModes      []*catalog.Option `json:"write_modes" description:"写入模式选项"`
	ValueModes      []*catalog.Option `json:"value_modes" description:"取值模式"`
	BlockStatuses   []*catalog.Option `json:"block_statuses" description:"配置块状态"`
	ReleaseStatuses []*catalog.Option `json:"release_statuses" description:"发布状态"`
	ReleaseSources  []*catalog.Option `json:"release_sources" description:"发布来源"`
	RolloutStatuses []*catalog.Option `json:"rollout_statuses" description:"滚动状态"`
	PolicyScopes    []*catalog.Option `json:"policy_scopes" description:"策略作用域"`
	MountMergeModes []*catalog.Option `json:"mount_merge_modes" description:"挂载合并模式"`
}

func DefaultDeployConfigCatalog() *CatalogResponse {
	return &CatalogResponse{
		Kinds: []*catalog.Option{
			catalog.Opt(string(BLOCK_KIND_ENV), "环境变量",
				catalog.Desc("以键值对注入进程环境；适合开关、连接串片段、少量非文件类配置")),
			catalog.Opt(string(BLOCK_KIND_FILE), "配置文件",
				catalog.Desc("整文件挂载到容器/主机；单块可含多个文件（如 nginx.conf + conf.d/*.conf）")),
		},
		FileFormats: []*catalog.Option{
			catalog.Opt(string(FILE_FORMAT_TEXT), "文本", catalog.Desc("无语法校验，纯文本或自定义格式")),
			catalog.Opt(string(FILE_FORMAT_JSON), "JSON", catalog.Desc("结构化配置；编辑器启用 JSON 语法高亮与校验")),
			catalog.Opt(string(FILE_FORMAT_YAML), "YAML", catalog.Desc("常见于 K8s / 应用配置；支持语法高亮与校验")),
			catalog.Opt(string(FILE_FORMAT_PROPERTIES), "Properties", catalog.Desc("key=value 行格式，如 Java .properties")),
			catalog.Opt(string(FILE_FORMAT_TOML), "TOML", catalog.Desc("如 datasource 段配置；支持语法高亮与校验")),
			catalog.Opt(string(FILE_FORMAT_XML), "XML", catalog.Desc("XML 配置文件；支持语法高亮与校验")),
			catalog.Opt(string(FILE_FORMAT_NGINX), "Nginx", catalog.Desc("Nginx/OpenResty 配置；支持语法高亮与基础语法校验；适合多文件块")),
			catalog.Opt(string(FILE_FORMAT_LUA), "Lua", catalog.Desc("Lua 源码（APISIX/OpenResty 插件）；支持语法高亮与 Lua 5.1 语法校验")),
			catalog.Opt(string(FILE_FORMAT_OTHER), "其他", catalog.Desc("未列出的格式，按纯文本编辑")),
		},
		FileModes: []*catalog.Option{
			catalog.Opt("0644", "0644", catalog.Desc("属主读写，其他只读")),
			catalog.Opt("0600", "0600", catalog.Desc("仅属主读写")),
			catalog.Opt("0755", "0755", catalog.Desc("属主读写执行，其他读执行")),
			catalog.Opt("0400", "0400", catalog.Desc("仅属主只读")),
		},
		Visibilities: []*catalog.Option{
			catalog.Opt(string(VISIBILITY_PRIVATE), "私有", catalog.Desc("仅归属部署单元可挂载")),
			catalog.Opt(string(VISIBILITY_PUBLIC), "公共", catalog.Desc("同环境内按共享范围挂载")),
		},
		ShareScopes: []*catalog.Option{
			catalog.Opt(string(SHARE_SCOPE_NAMESPACE), "空间内共享", catalog.Desc("本环境同空间任意单元可挂")),
			catalog.Opt(string(SHARE_SCOPE_SERVICES), "指定服务", catalog.Desc("本环境指定服务的单元可挂")),
		},
		WriteModes: []*catalog.Option{
			catalog.Opt(string(WRITE_MODE_OPEN), "开放写入",
				catalog.Desc("有环境权限的用户均可编辑此配置块内容")),
			catalog.Opt(string(WRITE_MODE_MAINTAINERS), "维护人可写",
				catalog.Desc("仅指定维护人可改内容；其他人可查看与挂载")),
		},
		ValueModes: []*catalog.Option{
			catalog.Opt(string(VALUE_MODE_PLAIN), "明文"),
			catalog.Opt(string(VALUE_MODE_SECRET), "Secret 引用", catalog.Hint("引用 flow/secret，不落明文")),
		},
		BlockStatuses: []*catalog.Option{
			catalog.Opt(string(BLOCK_STATUS_ACTIVE), "启用"),
			catalog.Opt(string(BLOCK_STATUS_DISABLED), "停用"),
		},
		ReleaseStatuses: []*catalog.Option{
			catalog.Opt(string(RELEASE_STATUS_DRAFT), "草稿"),
			catalog.Opt(string(RELEASE_STATUS_PUBLISHED), "已发布"),
		},
		ReleaseSources: []*catalog.Option{
			catalog.Opt(string(RELEASE_SOURCE_PUBLISH), "发布"),
			catalog.Opt(string(RELEASE_SOURCE_ROLLBACK), "回滚"),
			catalog.Opt(string(RELEASE_SOURCE_DEPLOY_PIN), "部署钉住"),
		},
		RolloutStatuses: []*catalog.Option{
			catalog.Opt(string(ROLLOUT_PENDING_DEPLOY), "已发布未上线"),
			catalog.Opt(string(ROLLOUT_LIVE), "线上使用中"),
			catalog.Opt(string(ROLLOUT_SUPERSEDED), "历史版本"),
			catalog.Opt(string(ROLLOUT_CURRENT_NOT_LIVE), "期望未上线"),
		},
		PolicyScopes: []*catalog.Option{
			catalog.Opt(string(POLICY_SCOPE_ENVIRONMENT), "按环境"),
			catalog.Opt(string(POLICY_SCOPE_ENV_TYPE), "按环境类型"),
		},
		MountMergeModes: []*catalog.Option{
			catalog.Opt(string(MOUNT_MERGE_MODE_MERGE), "合并",
				catalog.Desc("深度合并同路径配置（JSON/YAML/TOML/Properties）；后序块覆盖同名字段")),
			catalog.Opt(string(MOUNT_MERGE_MODE_OVERWRITE), "覆盖",
				catalog.Desc("丢弃该路径已有内容，仅保留当前块；不可合并格式必须使用此策略")),
		},
	}
}

package mcenter

import (
	_ "github.com/infraboard/shipdeck/server/mcenter/user/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/user/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/role/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/role/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/permission/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/permission/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/policy/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/policy/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/accessrequest/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/accessrequest/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/executionapproval/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/executionapproval/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/serviceaccount/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/namespace/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/namespace/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/token/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/token/encryption" // MLE 平台请求加密密钥 Init
	_ "github.com/infraboard/shipdeck/server/mcenter/token/impl"
	_ "github.com/infraboard/shipdeck/server/mcenter/token/usage"

	_ "github.com/infraboard/shipdeck/server/mcenter/endpoint/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/endpoint/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/authz"
	_ "github.com/infraboard/shipdeck/server/mcenter/authz/api"

	_ "github.com/infraboard/shipdeck/server/mcenter/sysconfig/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/sysconfig/impl"

	_ "github.com/infraboard/shipdeck/server/mcenter/favorite/api"
	_ "github.com/infraboard/shipdeck/server/mcenter/favorite/impl"
)

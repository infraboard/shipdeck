package cmdb

import (
	_ "github.com/infraboard/shipdeck/server/cmdb/domain/api"
	_ "github.com/infraboard/shipdeck/server/cmdb/domain/impl"
	_ "github.com/infraboard/shipdeck/server/cmdb/environment/api"
	_ "github.com/infraboard/shipdeck/server/cmdb/environment/impl"
	_ "github.com/infraboard/shipdeck/server/cmdb/facility/api"
	_ "github.com/infraboard/shipdeck/server/cmdb/facility/impl"
	_ "github.com/infraboard/shipdeck/server/cmdb/resource/api"
	_ "github.com/infraboard/shipdeck/server/cmdb/resource/impl"
)

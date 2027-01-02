package artifact

import (
	_ "github.com/infraboard/shipdeck/server/artifact/artifact/api"
	_ "github.com/infraboard/shipdeck/server/artifact/artifact/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/assessment/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/attestation/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/evidence/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/finding/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/policy/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/sbom/impl"
)

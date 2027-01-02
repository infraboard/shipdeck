// Package bootstrap registers the top-level artifact module with IoC.
// It is outside package artifact because api/impl import artifact root; a
// registry file inside the root package would create an import cycle.
package bootstrap

import (
	_ "github.com/infraboard/shipdeck/server/artifact/api"
	_ "github.com/infraboard/shipdeck/server/artifact/impl"
)

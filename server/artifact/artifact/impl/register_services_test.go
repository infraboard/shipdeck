package impl

// Register subdomain IoC implementations for unit tests that exercise the old
// artifact.Service facade directly, without starting server/main's registry.
import (
	_ "github.com/infraboard/shipdeck/server/artifact/assessment/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/attestation/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/evidence/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/finding/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/policy/impl"
	_ "github.com/infraboard/shipdeck/server/artifact/sbom/impl"
)

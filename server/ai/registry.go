package ai

import (
	_ "github.com/infraboard/shipdeck/server/ai/airesource/api"
	_ "github.com/infraboard/shipdeck/server/ai/airesource/impl"
	_ "github.com/infraboard/shipdeck/server/ai/assistant/api"
	_ "github.com/infraboard/shipdeck/server/ai/assistant/impl"
	_ "github.com/infraboard/shipdeck/server/ai/correlate/impl"
	_ "github.com/infraboard/shipdeck/server/ai/knowledge/api"
	_ "github.com/infraboard/shipdeck/server/ai/knowledge/impl"
	_ "github.com/infraboard/shipdeck/server/ai/mcp/impl"
	_ "github.com/infraboard/shipdeck/server/ai/provider/api"
	_ "github.com/infraboard/shipdeck/server/ai/provider/impl"
)

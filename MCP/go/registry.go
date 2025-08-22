package main

import (
	"github.com/cloudwatch-observability-access-manager/mcp-server/config"
	"github.com/cloudwatch-observability-access-manager/mcp-server/models"
	tools_deletesink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/deletesink"
	tools_putsinkpolicy "github.com/cloudwatch-observability-access-manager/mcp-server/tools/putsinkpolicy"
	tools_tags "github.com/cloudwatch-observability-access-manager/mcp-server/tools/tags"
	tools_getsink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/getsink"
	tools_getsinkpolicy "github.com/cloudwatch-observability-access-manager/mcp-server/tools/getsinkpolicy"
	tools_listsinks "github.com/cloudwatch-observability-access-manager/mcp-server/tools/listsinks"
	tools_updatelink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/updatelink"
	tools_createsink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/createsink"
	tools_getlink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/getlink"
	tools_listattachedlinks "github.com/cloudwatch-observability-access-manager/mcp-server/tools/listattachedlinks"
	tools_listlinks "github.com/cloudwatch-observability-access-manager/mcp-server/tools/listlinks"
	tools_createlink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/createlink"
	tools_deletelink "github.com/cloudwatch-observability-access-manager/mcp-server/tools/deletelink"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_deletesink.CreateDeletesinkTool(cfg),
		tools_putsinkpolicy.CreatePutsinkpolicyTool(cfg),
		tools_tags.CreateListtagsforresourceTool(cfg),
		tools_tags.CreateTagresourceTool(cfg),
		tools_getsink.CreateGetsinkTool(cfg),
		tools_getsinkpolicy.CreateGetsinkpolicyTool(cfg),
		tools_listsinks.CreateListsinksTool(cfg),
		tools_updatelink.CreateUpdatelinkTool(cfg),
		tools_createsink.CreateCreatesinkTool(cfg),
		tools_getlink.CreateGetlinkTool(cfg),
		tools_listattachedlinks.CreateListattachedlinksTool(cfg),
		tools_listlinks.CreateListlinksTool(cfg),
		tools_tags.CreateUntagresourceTool(cfg),
		tools_createlink.CreateCreatelinkTool(cfg),
		tools_deletelink.CreateDeletelinkTool(cfg),
	}
}

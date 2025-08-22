package main

import (
	"github.com/aws-snow-device-management/mcp-server/config"
	"github.com/aws-snow-device-management/mcp-server/models"
	tools_managed_device "github.com/aws-snow-device-management/mcp-server/tools/managed_device"
	tools_tags "github.com/aws-snow-device-management/mcp-server/tools/tags"
	tools_task "github.com/aws-snow-device-management/mcp-server/tools/task"
	tools_tasks "github.com/aws-snow-device-management/mcp-server/tools/tasks"
	tools_executions_taskid "github.com/aws-snow-device-management/mcp-server/tools/executions_taskid"
	tools_managed_devices "github.com/aws-snow-device-management/mcp-server/tools/managed_devices"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_managed_device.CreateDescribedeviceTool(cfg),
		tools_tags.CreateUntagresourceTool(cfg),
		tools_task.CreateCreatetaskTool(cfg),
		tools_task.CreateCanceltaskTool(cfg),
		tools_task.CreateDescribeexecutionTool(cfg),
		tools_tasks.CreateListtasksTool(cfg),
		tools_executions_taskid.CreateListexecutionsTool(cfg),
		tools_task.CreateDescribetaskTool(cfg),
		tools_managed_device.CreateDescribedeviceec2instancesTool(cfg),
		tools_managed_devices.CreateListdevicesTool(cfg),
		tools_managed_device.CreateListdeviceresourcesTool(cfg),
		tools_tags.CreateListtagsforresourceTool(cfg),
		tools_tags.CreateTagresourceTool(cfg),
	}
}

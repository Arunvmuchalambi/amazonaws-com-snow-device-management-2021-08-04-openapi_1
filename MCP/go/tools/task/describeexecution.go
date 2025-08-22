package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/aws-snow-device-management/mcp-server/config"
	"github.com/aws-snow-device-management/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func DescribeexecutionHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		managedDeviceIdVal, ok := args["managedDeviceId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: managedDeviceId"), nil
		}
		managedDeviceId, ok := managedDeviceIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: managedDeviceId"), nil
		}
		taskIdVal, ok := args["taskId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: taskId"), nil
		}
		taskId, ok := taskIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: taskId"), nil
		}
		url := fmt.Sprintf("%s/task/%s/execution/%s", cfg.BaseURL, managedDeviceId, taskId)
		req, err := http.NewRequest("POST", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			req.Header.Set("X-Amz-Security-Token", cfg.BearerToken)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.DescribeExecutionOutput
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateDescribeexecutionTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_task_taskId_execution_managedDeviceId",
		mcp.WithDescription("Checks the status of a remote task running on one or more target devices."),
		mcp.WithString("managedDeviceId", mcp.Required(), mcp.Description("The ID of the managed device.")),
		mcp.WithString("taskId", mcp.Required(), mcp.Description("The ID of the task that the action is describing.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DescribeexecutionHandler(cfg),
	}
}

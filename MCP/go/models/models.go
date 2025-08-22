package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// DescribeExecutionOutput represents the DescribeExecutionOutput schema from the OpenAPI specification
type DescribeExecutionOutput struct {
	Manageddeviceid interface{} `json:"managedDeviceId,omitempty"`
	Startedat interface{} `json:"startedAt,omitempty"`
	State interface{} `json:"state,omitempty"`
	Taskid interface{} `json:"taskId,omitempty"`
	Executionid interface{} `json:"executionId,omitempty"`
	Lastupdatedat interface{} `json:"lastUpdatedAt,omitempty"`
}

// DescribeTaskInput represents the DescribeTaskInput schema from the OpenAPI specification
type DescribeTaskInput struct {
}

// CancelTaskOutput represents the CancelTaskOutput schema from the OpenAPI specification
type CancelTaskOutput struct {
	Taskid interface{} `json:"taskId,omitempty"`
}

// DeviceSummary represents the DeviceSummary schema from the OpenAPI specification
type DeviceSummary struct {
	Associatedwithjob interface{} `json:"associatedWithJob,omitempty"`
	Manageddevicearn interface{} `json:"managedDeviceArn,omitempty"`
	Manageddeviceid interface{} `json:"managedDeviceId,omitempty"`
	Tags interface{} `json:"tags,omitempty"`
}

// ListDevicesOutput represents the ListDevicesOutput schema from the OpenAPI specification
type ListDevicesOutput struct {
	Devices interface{} `json:"devices,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
}

// PhysicalNetworkInterface represents the PhysicalNetworkInterface schema from the OpenAPI specification
type PhysicalNetworkInterface struct {
	Ipaddress interface{} `json:"ipAddress,omitempty"`
	Ipaddressassignment interface{} `json:"ipAddressAssignment,omitempty"`
	Macaddress interface{} `json:"macAddress,omitempty"`
	Netmask interface{} `json:"netmask,omitempty"`
	Physicalconnectortype interface{} `json:"physicalConnectorType,omitempty"`
	Physicalnetworkinterfaceid interface{} `json:"physicalNetworkInterfaceId,omitempty"`
	Defaultgateway interface{} `json:"defaultGateway,omitempty"`
}

// Instance represents the Instance schema from the OpenAPI specification
type Instance struct {
	Securitygroups interface{} `json:"securityGroups,omitempty"`
	State InstanceState `json:"state,omitempty"` // The description of the current state of an instance.
	Amilaunchindex interface{} `json:"amiLaunchIndex,omitempty"`
	Cpuoptions interface{} `json:"cpuOptions,omitempty"`
	Createdat interface{} `json:"createdAt,omitempty"`
	Instanceid interface{} `json:"instanceId,omitempty"`
	Rootdevicename interface{} `json:"rootDeviceName,omitempty"`
	Privateipaddress interface{} `json:"privateIpAddress,omitempty"`
	Updatedat interface{} `json:"updatedAt,omitempty"`
	Imageid interface{} `json:"imageId,omitempty"`
	Publicipaddress interface{} `json:"publicIpAddress,omitempty"`
	Blockdevicemappings interface{} `json:"blockDeviceMappings,omitempty"`
	Instancetype interface{} `json:"instanceType,omitempty"`
}

// ListDeviceResourcesInput represents the ListDeviceResourcesInput schema from the OpenAPI specification
type ListDeviceResourcesInput struct {
}

// SoftwareInformation represents the SoftwareInformation schema from the OpenAPI specification
type SoftwareInformation struct {
	Installstate interface{} `json:"installState,omitempty"`
	Installedversion interface{} `json:"installedVersion,omitempty"`
	Installingversion interface{} `json:"installingVersion,omitempty"`
}

// ListDevicesInput represents the ListDevicesInput schema from the OpenAPI specification
type ListDevicesInput struct {
}

// ListTasksInput represents the ListTasksInput schema from the OpenAPI specification
type ListTasksInput struct {
}

// TagMap represents the TagMap schema from the OpenAPI specification
type TagMap struct {
}

// ListDeviceResourcesOutput represents the ListDeviceResourcesOutput schema from the OpenAPI specification
type ListDeviceResourcesOutput struct {
	Resources interface{} `json:"resources,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
}

// ListTagsForResourceOutput represents the ListTagsForResourceOutput schema from the OpenAPI specification
type ListTagsForResourceOutput struct {
	Tags interface{} `json:"tags,omitempty"`
}

// InstanceSummary represents the InstanceSummary schema from the OpenAPI specification
type InstanceSummary struct {
	Lastupdatedat interface{} `json:"lastUpdatedAt,omitempty"`
	Instance interface{} `json:"instance,omitempty"`
}

// CreateTaskInput represents the CreateTaskInput schema from the OpenAPI specification
type CreateTaskInput struct {
	Command interface{} `json:"command"`
	Description interface{} `json:"description,omitempty"`
	Tags interface{} `json:"tags,omitempty"`
	Targets interface{} `json:"targets"`
	Clienttoken interface{} `json:"clientToken,omitempty"`
}

// InstanceBlockDeviceMapping represents the InstanceBlockDeviceMapping schema from the OpenAPI specification
type InstanceBlockDeviceMapping struct {
	Devicename interface{} `json:"deviceName,omitempty"`
	Ebs interface{} `json:"ebs,omitempty"`
}

// DescribeDeviceEc2Output represents the DescribeDeviceEc2Output schema from the OpenAPI specification
type DescribeDeviceEc2Output struct {
	Instances interface{} `json:"instances,omitempty"`
}

// Unlock represents the Unlock schema from the OpenAPI specification
type Unlock struct {
}

// ListExecutionsOutput represents the ListExecutionsOutput schema from the OpenAPI specification
type ListExecutionsOutput struct {
	Executions interface{} `json:"executions,omitempty"`
	Nexttoken interface{} `json:"nextToken,omitempty"`
}

// CancelTaskInput represents the CancelTaskInput schema from the OpenAPI specification
type CancelTaskInput struct {
}

// DescribeDeviceEc2Input represents the DescribeDeviceEc2Input schema from the OpenAPI specification
type DescribeDeviceEc2Input struct {
	Instanceids interface{} `json:"instanceIds"`
}

// DescribeTaskOutput represents the DescribeTaskOutput schema from the OpenAPI specification
type DescribeTaskOutput struct {
	Targets interface{} `json:"targets,omitempty"`
	Taskarn interface{} `json:"taskArn,omitempty"`
	Createdat interface{} `json:"createdAt,omitempty"`
	Lastupdatedat interface{} `json:"lastUpdatedAt,omitempty"`
	Completedat interface{} `json:"completedAt,omitempty"`
	State interface{} `json:"state,omitempty"`
	Tags interface{} `json:"tags,omitempty"`
	Taskid interface{} `json:"taskId,omitempty"`
	Description interface{} `json:"description,omitempty"`
}

// TagResourceInput represents the TagResourceInput schema from the OpenAPI specification
type TagResourceInput struct {
	Tags interface{} `json:"tags"`
}

// TaskSummary represents the TaskSummary schema from the OpenAPI specification
type TaskSummary struct {
	State interface{} `json:"state,omitempty"`
	Tags interface{} `json:"tags,omitempty"`
	Taskarn interface{} `json:"taskArn,omitempty"`
	Taskid interface{} `json:"taskId"`
}

// Capacity represents the Capacity schema from the OpenAPI specification
type Capacity struct {
	Total interface{} `json:"total,omitempty"`
	Unit interface{} `json:"unit,omitempty"`
	Used interface{} `json:"used,omitempty"`
	Available interface{} `json:"available,omitempty"`
	Name interface{} `json:"name,omitempty"`
}

// CreateTaskOutput represents the CreateTaskOutput schema from the OpenAPI specification
type CreateTaskOutput struct {
	Taskid interface{} `json:"taskId,omitempty"`
	Taskarn interface{} `json:"taskArn,omitempty"`
}

// ListExecutionsInput represents the ListExecutionsInput schema from the OpenAPI specification
type ListExecutionsInput struct {
}

// Reboot represents the Reboot schema from the OpenAPI specification
type Reboot struct {
}

// SecurityGroupIdentifier represents the SecurityGroupIdentifier schema from the OpenAPI specification
type SecurityGroupIdentifier struct {
	Groupname interface{} `json:"groupName,omitempty"`
	Groupid interface{} `json:"groupId,omitempty"`
}

// DescribeExecutionInput represents the DescribeExecutionInput schema from the OpenAPI specification
type DescribeExecutionInput struct {
}

// InstanceState represents the InstanceState schema from the OpenAPI specification
type InstanceState struct {
	Name interface{} `json:"name,omitempty"`
	Code interface{} `json:"code,omitempty"`
}

// UntagResourceInput represents the UntagResourceInput schema from the OpenAPI specification
type UntagResourceInput struct {
}

// CpuOptions represents the CpuOptions schema from the OpenAPI specification
type CpuOptions struct {
	Corecount interface{} `json:"coreCount,omitempty"`
	Threadspercore interface{} `json:"threadsPerCore,omitempty"`
}

// ListTasksOutput represents the ListTasksOutput schema from the OpenAPI specification
type ListTasksOutput struct {
	Nexttoken interface{} `json:"nextToken,omitempty"`
	Tasks interface{} `json:"tasks,omitempty"`
}

// Command represents the Command schema from the OpenAPI specification
type Command struct {
	Reboot interface{} `json:"reboot,omitempty"`
	Unlock interface{} `json:"unlock,omitempty"`
}

// DescribeDeviceInput represents the DescribeDeviceInput schema from the OpenAPI specification
type DescribeDeviceInput struct {
}

// ExecutionSummary represents the ExecutionSummary schema from the OpenAPI specification
type ExecutionSummary struct {
	Executionid interface{} `json:"executionId,omitempty"`
	Manageddeviceid interface{} `json:"managedDeviceId,omitempty"`
	State interface{} `json:"state,omitempty"`
	Taskid interface{} `json:"taskId,omitempty"`
}

// DescribeDeviceOutput represents the DescribeDeviceOutput schema from the OpenAPI specification
type DescribeDeviceOutput struct {
	Devicetype interface{} `json:"deviceType,omitempty"`
	Manageddeviceid interface{} `json:"managedDeviceId,omitempty"`
	Physicalnetworkinterfaces interface{} `json:"physicalNetworkInterfaces,omitempty"`
	Devicestate interface{} `json:"deviceState,omitempty"`
	Lastupdatedat interface{} `json:"lastUpdatedAt,omitempty"`
	Manageddevicearn interface{} `json:"managedDeviceArn,omitempty"`
	Tags interface{} `json:"tags,omitempty"`
	Associatedwithjob interface{} `json:"associatedWithJob,omitempty"`
	Lastreachedoutat interface{} `json:"lastReachedOutAt,omitempty"`
	Software interface{} `json:"software,omitempty"`
	Devicecapacities interface{} `json:"deviceCapacities,omitempty"`
}

// ResourceSummary represents the ResourceSummary schema from the OpenAPI specification
type ResourceSummary struct {
	Arn interface{} `json:"arn,omitempty"`
	Id interface{} `json:"id,omitempty"`
	Resourcetype interface{} `json:"resourceType"`
}

// ListTagsForResourceInput represents the ListTagsForResourceInput schema from the OpenAPI specification
type ListTagsForResourceInput struct {
}

// EbsInstanceBlockDevice represents the EbsInstanceBlockDevice schema from the OpenAPI specification
type EbsInstanceBlockDevice struct {
	Status interface{} `json:"status,omitempty"`
	Volumeid interface{} `json:"volumeId,omitempty"`
	Attachtime interface{} `json:"attachTime,omitempty"`
	Deleteontermination interface{} `json:"deleteOnTermination,omitempty"`
}

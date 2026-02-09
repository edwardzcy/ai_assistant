package tool

import (
	"context"
	"encoding/json"
	"runtime"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

// SystemInfoTool implements the system_info tool
type SystemInfoTool struct{}

// SystemInfo represents system information
type SystemInfo struct {
	CPU    CPUInfo    `json:"cpu"`
	Memory MemoryInfo `json:"memory"`
	Disk   DiskInfo   `json:"disk"`
	OS     OSInfo     `json:"os"`
	Uptime uint64     `json:"uptime"`
}

// CPUInfo represents CPU information
type CPUInfo struct {
	Cores        int     `json:"cores"`
	LogicalCPUs  int     `json:"logical_cpus"`
	Architecture string  `json:"architecture"`
	ModelName    string  `json:"model_name"`
	UsagePercent float64 `json:"usage_percent"`
}

// MemoryInfo represents memory information
type MemoryInfo struct {
	Total        uint64  `json:"total"`
	Used         uint64  `json:"used"`
	Available    uint64  `json:"available"`
	UsagePercent float64 `json:"usage_percent"`
}

// DiskInfo represents disk information
type DiskInfo struct {
	Total        uint64  `json:"total"`
	Used         uint64  `json:"used"`
	Available    uint64  `json:"available"`
	UsagePercent float64 `json:"usage_percent"`
	Path         string  `json:"path"`
}

// OSInfo represents OS information
type OSInfo struct {
	OS            string `json:"os"`
	Platform      string `json:"platform"`
	Version       string `json:"version"`
	Hostname      string `json:"hostname"`
	KernelVersion string `json:"kernel_version"`
}

// NewSystemInfoTool creates a new system info tool
func NewSystemInfoTool() *SystemInfoTool {
	return &SystemInfoTool{}
}

// Name returns the tool name
func (t *SystemInfoTool) Name() string {
	return "system_info"
}

// Description returns the tool description
func (t *SystemInfoTool) Description() string {
	return "Query server system information including CPU, memory, disk, and OS details"
}

// InputSchema returns the JSON schema for input parameters
func (t *SystemInfoTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
		"required":   []string{},
	}
}

// Execute executes the tool
func (t *SystemInfoTool) Execute(ctx context.Context, params json.RawMessage) (interface{}, error) {
	info := SystemInfo{}

	// Get CPU info
	cpuInfo, err := t.getCPUInfo(ctx)
	if err != nil {
		// Log error but continue
		cpuInfo = CPUInfo{
			Cores:        runtime.NumCPU(),
			LogicalCPUs:  runtime.NumCPU(),
			Architecture: runtime.GOARCH,
			ModelName:    "unknown",
			UsagePercent: 0,
		}
	}
	info.CPU = cpuInfo

	// Get memory info
	memInfo, err := t.getMemoryInfo()
	if err != nil {
		// Log error but continue
		memInfo = MemoryInfo{}
	}
	info.Memory = memInfo

	// Get disk info
	diskInfo, err := t.getDiskInfo()
	if err != nil {
		// Log error but continue
		diskInfo = DiskInfo{Path: "/"}
	}
	info.Disk = diskInfo

	// Get OS info
	osInfo, err := t.getOSInfo()
	if err != nil {
		// Log error but continue
		osInfo = OSInfo{OS: runtime.GOOS}
	}
	info.OS = osInfo

	// Get uptime
	uptime, err := t.getUptime()
	if err != nil {
		uptime = 0
	}
	info.Uptime = uptime

	return info, nil
}

// getCPUInfo retrieves CPU information
func (t *SystemInfoTool) getCPUInfo(ctx context.Context) (CPUInfo, error) {
	info := CPUInfo{
		Cores:        runtime.NumCPU(),
		LogicalCPUs:  runtime.NumCPU(),
		Architecture: runtime.GOARCH,
	}

	// Get CPU info
	cpuInfos, err := cpu.InfoWithContext(ctx)
	if err == nil && len(cpuInfos) > 0 {
		info.ModelName = cpuInfos[0].ModelName
		info.Cores = int(cpuInfos[0].Cores)
	}

	// Get CPU usage
	percentages, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err == nil && len(percentages) > 0 {
		info.UsagePercent = percentages[0]
	}

	return info, nil
}

// getMemoryInfo retrieves memory information
func (t *SystemInfoTool) getMemoryInfo() (MemoryInfo, error) {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return MemoryInfo{}, err
	}

	return MemoryInfo{
		Total:        vmStat.Total,
		Used:         vmStat.Used,
		Available:    vmStat.Available,
		UsagePercent: vmStat.UsedPercent,
	}, nil
}

// getDiskInfo retrieves disk information
func (t *SystemInfoTool) getDiskInfo() (DiskInfo, error) {
	path := "/"
	if runtime.GOOS == "windows" {
		path = "C:"
	}

	usage, err := disk.Usage(path)
	if err != nil {
		return DiskInfo{Path: path}, err
	}

	return DiskInfo{
		Total:        usage.Total,
		Used:         usage.Used,
		Available:    usage.Free,
		UsagePercent: usage.UsedPercent,
		Path:         path,
	}, nil
}

// getOSInfo retrieves OS information
func (t *SystemInfoTool) getOSInfo() (OSInfo, error) {
	hostInfo, err := host.Info()
	if err != nil {
		return OSInfo{OS: runtime.GOOS}, err
	}

	return OSInfo{
		OS:            hostInfo.OS,
		Platform:      hostInfo.Platform,
		Version:       hostInfo.PlatformVersion,
		Hostname:      hostInfo.Hostname,
		KernelVersion: hostInfo.KernelVersion,
	}, nil
}

// getUptime retrieves system uptime
func (t *SystemInfoTool) getUptime() (uint64, error) {
	hostInfo, err := host.Info()
	if err != nil {
		return 0, err
	}

	return hostInfo.Uptime, nil
}

// ExecuteForMCP executes the tool for mcp-go framework
func (t *SystemInfoTool) ExecuteForMCP(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	info := SystemInfo{}

	// Get CPU info
	cpuInfo, err := t.getCPUInfo(ctx)
	if err != nil {
		// Log error but continue
		cpuInfo = CPUInfo{
			Cores:        runtime.NumCPU(),
			LogicalCPUs:  runtime.NumCPU(),
			Architecture: runtime.GOARCH,
			ModelName:    "unknown",
			UsagePercent: 0,
		}
	}
	info.CPU = cpuInfo

	// Get memory info
	memInfo, err := t.getMemoryInfo()
	if err != nil {
		// Log error but continue
		memInfo = MemoryInfo{}
	}
	info.Memory = memInfo

	// Get disk info
	diskInfo, err := t.getDiskInfo()
	if err != nil {
		// Log error but continue
		diskInfo = DiskInfo{Path: "/"}
	}
	info.Disk = diskInfo

	// Get OS info
	osInfo, err := t.getOSInfo()
	if err != nil {
		// Log error but continue
		osInfo = OSInfo{OS: runtime.GOOS}
	}
	info.OS = osInfo

	// Get uptime
	uptime, err := t.getUptime()
	if err != nil {
		uptime = 0
	}
	info.Uptime = uptime

	return mcp.NewToolResultJSON(info)
}

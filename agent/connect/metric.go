package connect

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

// metricReporter 定期收集并上报指标
func (c *Client) metricReporter(ctx context.Context) {
	defer c.wg.Done()

	// 首次立即上报
	c.collectMetric(ctx)

	// 定时上报（每60秒上报一次）
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			c.log.Info().Msg("指标上报协程退出")
			return
		case <-c.stopChan:
			c.log.Info().Msg("指标上报协程停止")
			return
		case <-ticker.C:
			c.collectMetric(ctx)
		}
	}
}

// 收集 Agent 运行实例指标并上报。v1 Select 不读这份数据；Gateway 主机指标不在本通道。
func (c *Client) collectMetric(_ context.Context) {
	c.log.Debug().Msg("开始收集 Agent 运行指标")

	metric := &agent_metric.Metric{
		AgentId:    c.AgentId,
		ReportTime: time.Now(),
	}

	// 收集 CPU 指标
	if cpuPercent, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercent) > 0 {
		metric.CPUUsagePercent = cpuPercent[0]
	} else {
		c.log.Warn().Err(err).Msg("获取 CPU 使用率失败")
	}

	if cpuCount, err := cpu.Counts(true); err == nil {
		metric.CPUCores = cpuCount
	} else {
		c.log.Warn().Err(err).Msg("获取 CPU 核心数失败")
	}

	// 收集内存指标
	if memInfo, err := mem.VirtualMemory(); err == nil {
		metric.MemoryUsedMB = int64(memInfo.Used / 1024 / 1024)
		metric.MemoryTotalMB = int64(memInfo.Total / 1024 / 1024)
		metric.MemoryUsagePercent = memInfo.UsedPercent
	} else {
		c.log.Warn().Err(err).Msg("获取内存信息失败")
	}

	// 收集磁盘指标 (根分区)
	if diskInfo, err := disk.Usage("/"); err == nil {
		metric.DiskUsedGB = int64(diskInfo.Used / 1024 / 1024 / 1024)
		metric.DiskTotalGB = int64(diskInfo.Total / 1024 / 1024 / 1024)
		metric.DiskUsagePercent = diskInfo.UsedPercent

		// 计算 Inode 使用率
		metric.InodeUsagePercent = diskInfo.InodesUsedPercent
	} else {
		c.log.Warn().Err(err).Msg("获取磁盘信息失败")
	}

	// 收集负载指标
	if loadInfo, err := load.Avg(); err == nil {
		metric.LoadAverage1 = loadInfo.Load1
		metric.LoadAverage5 = loadInfo.Load5
		metric.LoadAverage15 = loadInfo.Load15
	} else {
		c.log.Warn().Err(err).Msg("获取系统负载失败")
	}

	// 收集进程数
	if processes, err := process.Processes(); err == nil {
		metric.ProcessCount = len(processes)
	}

	// 收集文件句柄使用率（系统级别）
	metric.FileHandleUsagePercent = c.getFileHandleUsage()

	// 收集任务执行指标
	// TODO: 从 script runner 获取正在运行的任务数
	metric.RunningTasks = 0

	// 收集 Runtime 指标
	metric.GoroutineCount = runtime.NumGoroutine()

	c.log.Debug().
		Float64("cpu_percent", metric.CPUUsagePercent).
		Int("cpu_cores", metric.CPUCores).
		Int64("mem_used_mb", metric.MemoryUsedMB).
		Float64("mem_percent", metric.MemoryUsagePercent).
		Int("process_count", metric.ProcessCount).
		Float64("inode_percent", metric.InodeUsagePercent).
		Float64("file_handle_percent", metric.FileHandleUsagePercent).
		Int("goroutines", metric.GoroutineCount).
		Msg("指标收集完成")

	// 使用Protocol V2构造消息
	msg, err := agent.NewAgentMetricMessage(c.AgentId, metric)
	if err != nil {
		c.log.Error().Err(err).Msg("构造指标消息失败")
		return
	}

	// 发送指标
	if err := c.writeMessages(msg); err != nil {
		c.log.Error().Err(err).Msg("发送指标失败")
	}
}

// getFileHandleUsage 获取系统文件句柄使用率
func (c *Client) getFileHandleUsage() float64 {
	// Linux 系统
	if runtime.GOOS == "linux" {
		// 读取 /proc/sys/fs/file-nr
		// 格式: allocated used max
		if data, err := os.ReadFile("/proc/sys/fs/file-nr"); err == nil {
			var allocated, used, max int
			if _, err := fmt.Sscanf(string(data), "%d %d %d", &allocated, &used, &max); err == nil && max > 0 {
				return float64(allocated) / float64(max) * 100
			}
		}
	}

	// macOS 或其他系统: 使用 lsof 命令统计
	// 注意: 这是一个近似值,可能不太准确
	return 0.0
}

package metrics

import (
	"time"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/mem"
)

// Esturtura para armazerna metricas do sistema
type SystemMetrics struct {
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryUsed  uint64  `json:"memory_used"`
	MemoryTotal uint64  `json:"memory_total"`
	DiskUsed    uint64  `json:"disk_used"`
	DiskTotal   uint64  `json:"disk_total"`
	Timestamp   string  `json:"timestamp"`
}

// Pegar metricas reais do sitema
func CollectMetrics() SystemMetrics {
	cpuPercent, _ := cpu.Percent(0, false)
	vmem, _ := mem.VirtualMemory()
	diskStat, _ := disk.Usage("/")

	return SystemMetrics{
		CPUPercent:  cpuPercent[0],
		MemoryUsed:  vmem.Used,
		MemoryTotal: vmem.Total,
		DiskUsed:    diskStat.Used,
		DiskTotal:   diskStat.Total,
		Timestamp:   time.Now().Format(time.RFC3339),
	}
}

package main

import (
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

type SystemState struct {
	Host   string     `json:"host"`
	OS     string     `json:"os"`
	CPU    CPUInfo    `json:"cpu"`
	Memory MemoryInfo `json:"memory"`
	Disk   []DiskInfo `json:"disk"`
}

type CPUInfo struct {
	Usage float64 `json:"usage_percent"`
}

type MemoryInfo struct {
	UsedMB  uint64 `json:"used_mb"`
	TotalMB uint64 `json:"total_mb"`
}

type DiskInfo struct {
	Mount string  `json:"mount"`
	Used  float64 `json:"used_percent"`
}

func CollectSystemState() (*SystemState, error) {
	hostInfo, _ := host.Info()
	cpuPercents, _ := cpu.Percent(0, false)
	memInfo, _ := mem.VirtualMemory()
	partitions, _ := disk.Partitions(false)

	var disks []DiskInfo
	for _, p := range partitions {
		usage, err := disk.Usage(p.Mountpoint)
		if err == nil {
			disks = append(disks, DiskInfo{
				Mount: p.Mountpoint,
				Used:  usage.UsedPercent,
			})
		}
	}

	state := &SystemState{
		Host: hostInfo.Hostname,
		OS:   hostInfo.OS,
		CPU: CPUInfo{
			Usage: cpuPercents[0],
		},
		Memory: MemoryInfo{
			UsedMB:  memInfo.Used / 1024 / 1024,
			TotalMB: memInfo.Total / 1024 / 1024,
		},
		Disk: disks,
	}

	return state, nil
}

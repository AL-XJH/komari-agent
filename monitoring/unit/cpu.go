package monitoring

import (
	"bufio"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	pkg_flags "github.com/komari-monitor/komari-agent/cmd/flags"
	"github.com/shirou/gopsutil/v4/cpu"
)

var flags = pkg_flags.GlobalConfig

var (
	cpuStaticOnce   sync.Once
	cpuStaticCached CpuInfo
)

type CpuInfo struct {
	CPUName          string   `json:"cpu_name"`
	CPUArchitecture  string   `json:"cpu_architecture"`
	CPUCores         int      `json:"cpu_cores"`
	CPUPhysicalCores int      `json:"cpu_physical_cores"`
	CPUUsage         float64  `json:"cpu_usage"`
	CPUSteal         *float64 `json:"cpu_steal,omitempty"`
}

// CpuUsage returns the current overall CPU utilization percentage without
// re-reading static hardware metadata.
func CpuUsage() float64 {
	if flags.CgroupCPU {
		if pct, ok := cgroupCPUUsage(); ok {
			return pct
		}
	}
	percentages, err := cpu.Percent(0, false)
	if err == nil && len(percentages) > 0 {
		return percentages[0]
	}
	return 0.0
}

func Cpu() CpuInfo {
	cpuinfo := CpuStaticInfo()
	cpuinfo.CPUUsage = CpuUsage()
	cpuinfo.CPUSteal = CpuStealPercent()
	return cpuinfo
}

var cpuStealState stealSampler

type stealSampler struct {
	sync.Mutex
	total uint64
	steal uint64
	valid bool
	at    time.Time
}

// CpuStealPercent 读取 /proc/stat 第一行，按相邻两次采样的 Δsteal/Δtotal 计算 steal 百分比。
func CpuStealPercent() *float64 {
	file, err := os.Open("/proc/stat")
	if err != nil {
		cpuStealState.reset()
		return nil
	}
	defer file.Close()
	return cpuStealState.read(file)
}

func (s *stealSampler) read(reader io.Reader) *float64 {
	scanner := bufio.NewScanner(reader)
	if !scanner.Scan() {
		s.reset()
		return nil
	}
	total, steal, ok := parseStealCounters(scanner.Text())
	if !ok {
		s.reset()
		return nil
	}
	return s.sample(total, steal)
}

func parseStealCounters(line string) (total, steal uint64, ok bool) {
	fields := strings.Fields(line)
	if len(fields) < 9 || fields[0] != "cpu" {
		return 0, 0, false
	}
	var vals [8]uint64
	for i := 0; i < 8; i++ {
		v, err := strconv.ParseUint(fields[i+1], 10, 64)
		if err != nil {
			return 0, 0, false
		}
		vals[i] = v
	}
	for _, v := range vals {
		if total+v < total {
			return 0, 0, false
		}
		total += v
	}
	return total, vals[7], total > 0
}

func (s *stealSampler) reset() {
	s.Lock()
	defer s.Unlock()
	s.valid = false
}

func (s *stealSampler) sample(total, steal uint64) *float64 {
	s.Lock()
	defer s.Unlock()
	now := time.Now()
	maxAge := time.Duration(max(1.0, flags.Interval) * 3 * float64(time.Second))
	previous := s.valid && total > s.total && steal >= s.steal && now.Sub(s.at) <= maxAge
	dt, ds := total-s.total, steal-s.steal
	s.total, s.steal, s.valid = total, steal, true
	s.at = now
	if !previous || ds > dt {
		return nil
	}
	value := float64(ds) * 100 / float64(dt)
	return &value
}

func CpuStaticInfo() CpuInfo {
	cpuStaticOnce.Do(func() {
		cpuinfo := CpuInfo{
			CPUName:          "Unknown",
			CPUArchitecture:  runtime.GOARCH,
			CPUCores:         1,
			CPUPhysicalCores: 0, // 为兼容旧版 agent，0 表示未上报或未知，避免与实际核心数混淆
			CPUUsage:         0.0,
		}

		// 优先使用 gopsutil 获取 CPU 信息，避免触发 lscpu 在部分内核上的 lockdown 日志刷屏。
		info, err := cpu.Info()
		if err == nil && len(info) > 0 {
			cpuinfo.CPUName = strings.TrimSpace(info[0].ModelName)
			if cpuinfo.CPUName == "" {
				if info[0].VendorID != "" || info[0].Family != "" {
					cpuinfo.CPUName = strings.TrimSpace(info[0].VendorID + " " + info[0].Family)
				}
			}
		}

		if cpuinfo.CPUName == "Unknown" {
			name, err := readCPUNameFromProc()
			if err == nil && name != "" {
				cpuinfo.CPUName = strings.TrimSpace(name)
			}
		}

		cores, err := cpu.Counts(true)
		if err == nil && cores > 0 {
			cpuinfo.CPUCores = cores
		}

		physicalCores, err := cpu.Counts(false)
		if err == nil && physicalCores > 0 {
			cpuinfo.CPUPhysicalCores = physicalCores
		}

		cpuStaticCached = cpuinfo
	})

	return cpuStaticCached
}

// readCPUNameFromProc 从 /proc/cpuinfo 读取 CPU 名称
func readCPUNameFromProc() (string, error) {
	file, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Model\t") || strings.HasPrefix(line, "Hardware\t") || strings.HasPrefix(line, "Processor\t") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}

	return "", scanner.Err()
}

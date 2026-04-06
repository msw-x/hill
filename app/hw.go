package app

import (
	"fmt"
	"runtime"

	"github.com/msw-x/hill/hw"
	"github.com/msw-x/hill/xfmt"
	"github.com/msw-x/hill/xmath"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
)

type Hardware struct {
	Uptime      uint64
	Temperature int
	CpuPercent  int
	RamTotal    uint64
	RamUsed     uint64
	RamPercent  int
	DiskTotal   uint64
	DiskUsed    uint64
	DiskPercent int
}

func (o Hardware) Cpu() string {
	s := fmt.Sprintf("%d %%", o.CpuPercent)
	if o.Temperature > 0 {
		s = fmt.Sprintf("%s / %d ℃", s, o.Temperature)
	}
	return fmt.Sprintf("%s - %d core(s)", s, runtime.NumCPU())
}

func (o Hardware) Ram() string {
	return fmtHw(o.RamUsed, o.RamTotal, o.RamPercent)
}

func (o Hardware) Disk() string {
	return fmtHw(o.DiskUsed, o.DiskTotal, o.DiskPercent)
}

func Hw() (v Hardware) {
	v.Uptime, _ = host.Uptime()
	v.Temperature = hw.Temperature()
	v.CpuPercent, _ = hw.CpuPercent()
	vmStat, _ := mem.VirtualMemory()
	v.RamTotal = vmStat.Total
	v.RamUsed = vmStat.Used
	v.RamPercent = xmath.Percent(v.RamUsed, v.RamTotal)
	diskStat, _ := disk.Usage("/")
	v.DiskTotal = diskStat.Total
	v.DiskUsed = diskStat.Used
	v.DiskPercent = xmath.Percent(v.DiskUsed, v.DiskTotal)
	return
}

func fmtHw(used uint64, total uint64, percent int) string {
	return fmt.Sprintf("%s / %s [%d %%]", xfmt.Int(" .i|B", used), xfmt.Int(" .i|B", total), percent)
}

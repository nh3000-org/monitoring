/*
Generate certificates first
Generate NATS next

If there is a NATS master use the same
certificate for it so that the dashboard can
connect to it.  If there is no NATS master, then the
dashboard will create a NATS server and use the same
certificate for it.

Setup - If the config file is missing
perform a setup and write the configuration file to disk.
If the config file is present, read it and load the
configuration into memory.

Setup - If the password hash file is missing, perform a setup
and write the password hash file to disk.
*/
package main

import (
	"context"

	"runtime"
	"strconv"

	//"strings"
	"syscall"
	"time"

	tcell "github.com/gdamore/tcell/v2"
	//"github.com/nats-io/nats.go/jetstream"
	"github.com/nh3000-org/monitoring/config"
	"github.com/rivo/tview"
	"github.com/shirou/gopsutil/v4/cpu"

	//"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

var app *tview.Application

var flex *tview.Flex
var memcpu *tview.TextView
var vtotal string
var vfree string
var vusedpercent string
var ttp float64
var tl float64
var timeleft float64
var s string
var cpupercent []float64
var vcpupercent string

type diskUsage struct {
	Total uint64
	Used  uint64
	Free  uint64
}

var usage *diskUsage
var usagehome *diskUsage
var usageopt *diskUsage
var v *mem.VirtualMemoryStat

var memoryStats runtime.MemStats
var mcp tview.Table
var msgv tview.TextView

func usageForPath(path string) (*diskUsage, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return nil, err
	}
	blockSize := uint64(stat.Bsize)
	total := uint64(stat.Blocks) * blockSize
	free := uint64(stat.Bavail) * blockSize
	used := (uint64(stat.Blocks) - uint64(stat.Bfree)) * blockSize
	return &diskUsage{Total: total, Used: used, Free: free}, nil
}

func domemory() {
	v, _ = mem.VirtualMemory()
	vtotal = strconv.FormatUint(v.Total/1024/1024, 10)
	vfree = strconv.FormatUint(v.Free/1024/1024, 10)
	vusedpercent = strconv.FormatFloat(v.UsedPercent, 'f', 2, 64)
	runtime.ReadMemStats(&memoryStats)
	cpupercent, _ = cpu.Percent(time.Second, true)
	vcpupercent = strconv.FormatFloat(cpupercent[0], 'f', 2, 64)
	usage, _ = usageForPath("/")
	usagehome, _ = usageForPath("/home")
	usageopt, _ = usageForPath("/opt")

	mcp.SetBorder(true)
	// header r,c
	mcp.SetCell(0, 0, tview.NewTableCell("Type").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(1, 0, tview.NewTableCell("MEM Total").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(2, 0, tview.NewTableCell("MEM Free").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(3, 0, tview.NewTableCell("MEM Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))

	mcp.SetCell(5, 0, tview.NewTableCell("CPU Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))

	mcp.SetCell(7, 0, tview.NewTableCell("PGM Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))

	mcp.SetCell(9, 0, tview.NewTableCell("/").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(10, 0, tview.NewTableCell("Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(11, 0, tview.NewTableCell("Free").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))

	mcp.SetCell(13, 0, tview.NewTableCell("/home").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(14, 0, tview.NewTableCell("Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(15, 0, tview.NewTableCell("Free").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))

	mcp.SetCell(17, 0, tview.NewTableCell("/opt").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(18, 0, tview.NewTableCell("Used").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(19, 0, tview.NewTableCell("Free").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	// values
	mcp.SetCell(0, 1, tview.NewTableCell("Value").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(1, 1, tview.NewTableCell(vtotal).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(2, 1, tview.NewTableCell(vfree).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(3, 1, tview.NewTableCell(vcpupercent).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	mcp.SetCell(5, 1, tview.NewTableCell(vusedpercent).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	mcp.SetCell(7, 1, tview.NewTableCell(strconv.FormatUint(memoryStats.Alloc/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	mcp.SetCell(9, 1, tview.NewTableCell(strconv.FormatUint(usage.Total/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(10, 1, tview.NewTableCell(strconv.FormatUint(usage.Used/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(11, 1, tview.NewTableCell(strconv.FormatUint(usage.Free/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	mcp.SetCell(13, 1, tview.NewTableCell(strconv.FormatUint(usagehome.Total/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(14, 1, tview.NewTableCell(strconv.FormatUint(usagehome.Used/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(15, 1, tview.NewTableCell(strconv.FormatUint(usagehome.Free/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	mcp.SetCell(17, 1, tview.NewTableCell(strconv.FormatUint(usageopt.Total/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(18, 1, tview.NewTableCell(strconv.FormatUint(usageopt.Used/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))
	mcp.SetCell(19, 1, tview.NewTableCell(strconv.FormatUint(usageopt.Free/1024/1024, 10)).SetTextColor(tcell.ColorGreen).SetAlign(tview.AlignLeft))

	// uom
	mcp.SetCell(0, 2, tview.NewTableCell("UOM").SetTextColor(tcell.ColorYellow).SetAlign(tview.AlignLeft))
	mcp.SetCell(1, 2, tview.NewTableCell("mb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(2, 2, tview.NewTableCell("mb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(3, 2, tview.NewTableCell("%").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

	mcp.SetCell(5, 2, tview.NewTableCell("%").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

	mcp.SetCell(7, 2, tview.NewTableCell("k").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

	mcp.SetCell(9, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(10, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(11, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

	mcp.SetCell(13, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(14, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(15, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

	mcp.SetCell(17, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(18, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))
	mcp.SetCell(19, 2, tview.NewTableCell("gb").SetTextColor(tcell.ColorBlue).SetAlign(tview.AlignLeft))

}

var ctxmain context.Context
var ctxmaincan context.CancelFunc

var msgi int
var msgs string

func drawmessages() {

	for {

		msgs = "\n"
		for msgi = 0; msgi < len(config.NatsMessages); msgi++ {
			msgs = msgs + config.NatsMessages[msgi].MSmessage + "\n"
		}
		app.QueueUpdateDraw(func() {
			msgv.SetTitle(strconv.Itoa(len(config.NatsMessages)))
			msgv.SetText(msgs)
		})
		time.Sleep(5 * time.Minute)
	}
}

func to16(s string) string {
	if len(s) > 16 {
		return s[0:16]
	}
	return s
}

func main() {
	config.ReadPreferences()
	/*
		app = tview.NewApplication()
		flex = tview.NewFlex()
		mcp = *tview.NewTable()
		domemory()
		memcpu = tview.NewTextView()
		memcpu.SetTitle("MEM/CPU/DISK")
		memcpu.SetLabel("")
		memcpu.SetText("")
		memcpu.SetBorder(true)
		flex.AddItem(&mcp, 0, 1, false)
		onair = *tview.NewTable()

		drawonair()
		flex.AddItem(&onair, 0, 3, false)

		//go doonair()
		msgv = *tview.NewTextView()
		msgv.SetWordWrap(true)
		msgv.SetBorder(true)
		msgv.SetTitle("Messages")
		msgv.SetText("Error Messages")
		msgv.SetWordWrap(true)
		msgv.SetScrollable(true)

		go config.ReceiveMESSAGE()
		go drawmessages()
		flex.AddItem(&msgv, 0, 1, false)
		if err := app.SetRoot(flex, true).EnableMouse(true).Run(); err != nil {
			panic(err)
		}
	*/
}

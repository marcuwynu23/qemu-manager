package main

import (
	"fmt"
	"runtime"

	"github.com/marcuwynu23/qemu-manager/internal/app"
	"github.com/tailscale/walk"
	. "github.com/tailscale/walk/declarative"
)

func main() {
	runtime.LockOSThread()

	if _, err := walk.InitApp(); err != nil {
		fmt.Println("Error:", err)
		return
	}

	core, err := app.New("")
	if err != nil {
		walk.MsgBox(nil, "QEMU Manager", "Failed to initialize: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	var mw *walk.MainWindow
	var dashboard *walk.TextEdit

	if err := (MainWindow{
		AssignTo: &mw,
		Title:    "QEMU Manager",
		MinSize:  Size{Width: 1024, Height: 640},
		Size:     Size{Width: 1280, Height: 800},
		Layout:   VBox{Margins: Margins{Left: 12, Top: 12, Right: 12, Bottom: 12}},
		Children: []Widget{
			Label{
				Text: "QEMU Manager - Windows Desktop",
				Font: Font{Family: "Segoe UI", PointSize: 12, Bold: true},
			},
			TabWidget{
				Pages: []TabPage{
					{
						Title:  "Dashboard",
						Layout: VBox{},
						Children: []Widget{
							TextEdit{AssignTo: &dashboard, ReadOnly: true, VScroll: true},
						},
					},
					{Title: "Virtual Machines", Layout: VBox{}},
					{Title: "Storage", Layout: VBox{}},
					{Title: "Networks", Layout: VBox{}},
					{Title: "ISO Images", Layout: VBox{}},
					{Title: "Templates", Layout: VBox{}},
					{Title: "Tasks", Layout: VBox{}},
					{Title: "Logs", Layout: VBox{}},
					{Title: "Settings", Layout: VBox{}},
				},
			},
		},
	}).Create(); err != nil {
		walk.MsgBox(nil, "QEMU Manager", "Failed to create window: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	info := core.Info()
	db := core.DatabaseStatus()
	qemu := core.QEMUStatus()
	dashboard.SetText(
		"Application\n" +
			fmt.Sprintf("Name: %s\nVersion: %s\nOS: %s\nData: %s\n\n", info.Name, info.Version, info.OS, info.DataDir) +
			"Database\n" +
			fmt.Sprintf("Path: %s\nSchema version: %d\nCollections: %d\nStatus: %s\n\n", db.Path, db.Version, len(db.Collections), dbStatus(db)) +
			"QEMU\n" +
			fmt.Sprintf("Directory: %s\nStatus: %s\nFound: %v\nMissing: %v\n", qemu.Directory, qemuStatus(qemu), qemu.Found, qemu.Missing),
	)

	mw.Closing().Attach(func(canceled *bool, _ walk.CloseReason) {
		if err := core.Stop(); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Shutdown error: "+err.Error(), walk.MsgBoxIconError)
		}
	})

	mw.Show()
	walk.App().Run()
}

func dbStatus(s app.DatabaseStatus) string {
	if s.OK {
		return "ok"
	}
	return "error: " + s.Error
}

func qemuStatus(s app.QEMUStatus) string {
	if s.OK {
		return "ready"
	}
	return "incomplete"
}

package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/marcuwynu23/qemu-manager/internal/app"
	"github.com/marcuwynu23/qemu-manager/internal/config"
	"github.com/marcuwynu23/qemu-manager/internal/vm"
	"github.com/tailscale/walk"
	. "github.com/tailscale/walk/declarative"
	"github.com/tailscale/win"
	"golang.org/x/sys/windows"
)

type vmListModel struct {
	walk.ListModelBase
	items []string
}

func (m *vmListModel) ItemCount() int { return len(m.items) }

func (m *vmListModel) Value(index int) interface{} { return m.items[index] }

func (m *vmListModel) SetItems(items []string) {
	m.items = items
	m.PublishItemsReset()
}

// assignMissingControlIDs gives every descendant window that still has
// control ID 0 a fresh, unique ID.
//
// Walk assigns control IDs when a widget is created under a form, but
// TabPage children are created while the page is still a detached popup,
// so they keep ID 0. The parent container then routes every WM_COMMAND
// notification through GetDlgItem(parent, 0), which resolves to the first
// sibling with ID 0 — making every button in a row trigger the first one.
//
// IDs already in use are left untouched, so this is a no-op for windows
// that were created normally.
func assignMissingControlIDs(form walk.Form) {
	root := form.Handle()
	var hwnds []win.HWND
	var collect func(hwnd win.HWND)
	collect = func(hwnd win.HWND) {
		for child := win.GetWindow(hwnd, win.GW_CHILD); child != 0; child = win.GetWindow(child, win.GW_HWNDNEXT) {
			hwnds = append(hwnds, child)
			collect(child)
		}
	}
	collect(root)

	used := make(map[int32]bool)
	for _, hwnd := range hwnds {
		if id := win.GetWindowLong(hwnd, win.GWL_ID); id != 0 {
			used[id] = true
		}
	}
	next := int32(10000)
	debug := os.Getenv("QEMU_MANAGER_DEBUG_IDS") != ""
	for _, hwnd := range hwnds {
		if win.GetWindowLong(hwnd, win.GWL_ID) != 0 {
			continue
		}
		for used[next] {
			next++
		}
		win.SetWindowLong(hwnd, win.GWL_ID, next)
		used[next] = true
		if debug {
			fmt.Printf("assigned control ID %d to hwnd=%d text=%q\n", next, hwnd, windowText(hwnd))
		}
		next++
	}
}

func windowText(hwnd win.HWND) string {
	buf := make([]uint16, 256)
	n := win.GetWindowText(hwnd, &buf[0], int32(len(buf)))
	if n < 0 {
		n = 0
	}
	return win.UTF16PtrToString(&buf[0])[:n]
}

func windowClass(hwnd win.HWND) string {
	buf := make([]uint16, 128)
	n, _ := win.GetClassName(hwnd, &buf[0], len(buf))
	if n < 0 {
		n = 0
	}
	return win.UTF16PtrToString(&buf[0])[:n]
}

func browseFile(owner walk.Form, title, filter string, edit *walk.LineEdit) {
	dlg := &walk.FileDialog{Title: title, Filter: filter, FilePath: edit.Text()}
	accepted, err := dlg.ShowOpen(owner)
	if err != nil {
		walk.MsgBox(owner, "QEMU Manager", "File dialog failed: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	if accepted {
		_ = edit.SetText(dlg.FilePath)
	}
}

func browseFolder(owner walk.Form, title string, edit *walk.LineEdit) {
	dlg := &walk.FileDialog{Title: title, FilePath: edit.Text(), InitialDirPath: edit.Text()}
	accepted, err := dlg.ShowBrowseFolder(owner)
	if err != nil {
		walk.MsgBox(owner, "QEMU Manager", "Folder dialog failed: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	if accepted {
		_ = edit.SetText(dlg.FilePath)
	}
}

var (
	darkPanelBrush  = mustSolidBrush(walk.RGB(0x20, 0x20, 0x20))
	darkEditColor   = walk.RGB(0x2D, 0x2D, 0x2D)
	darkEditBrush   = mustSolidBrush(darkEditColor)
	darkButtonBrush = mustSolidBrush(walk.RGB(0x33, 0x33, 0x33))
	darkTextColor   = walk.RGB(0xF2, 0xF2, 0xF2)
)

// darkListStyler delegates heights to the default styler but darkens
// normal (non-selected) items, whose stock colors are white on black.
type darkListStyler struct {
	base walk.ListItemStyler
}

func (s darkListStyler) ItemHeightDependsOnWidth() bool { return s.base.ItemHeightDependsOnWidth() }
func (s darkListStyler) DefaultItemHeight() int         { return s.base.DefaultItemHeight() }
func (s darkListStyler) ItemHeight(index int, width int) int {
	return s.base.ItemHeight(index, width)
}
func (s darkListStyler) StyleItem(style *walk.ListItemStyle) {
	s.base.StyleItem(style)
	if style.BackgroundColor == walk.RGB(0xFF, 0xFF, 0xFF) {
		style.BackgroundColor = darkEditColor
		style.TextColor = darkTextColor
	}
}

func mustSolidBrush(color walk.Color) *walk.SolidColorBrush {
	brush, err := walk.NewSolidColorBrush(color)
	if err != nil {
		panic(err)
	}
	return brush
}

// allowDarkModeForWindow enables the undocumented Windows dark mode
// for a top-level window so themed controls (button borders, tab
// headers) render dark instead of light. The function is export
// ordinal 133 in uxtheme.dll and resolved via GetProcAddress with
// MAKEINTRESOURCE(133). Best-effort: silently does nothing when the
// entry point is unavailable.
func allowDarkModeForWindow(hwnd win.HWND) {
	module, err := windows.LoadLibrary("uxtheme.dll")
	if err != nil {
		return
	}
	getProcAddress := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcAddress")
	addr, _, _ := getProcAddress.Call(uintptr(module), 133) // MAKEINTRESOURCE(133)
	if addr == 0 {
		return
	}
	r1, _, _ := syscall.Syscall(addr, 1, uintptr(hwnd), 0, 0)
	_ = r1
}

// applyDarkTheme switches a form and all its descendant controls to a
// dark palette: immersive dark title bar, the Explorer dark visual
// theme on every child window, dark backgrounds, and light text.
func applyDarkTheme(form walk.Form) {
	allowDarkModeForWindow(form.Handle())
	_ = form.SetSupportsDarkMode()
	form.SetBackground(darkPanelBrush)
	var visit func(list *walk.WidgetList)
	visit = func(list *walk.WidgetList) {
		if list == nil {
			return
		}
		for i := 0; i < list.Len(); i++ {
			widget := list.At(i)
			switch w := widget.(type) {
			case *walk.Label:
				w.SetTextColor(darkTextColor)
			case *walk.LineEdit:
				w.SetTextColor(darkTextColor)
				w.SetBackground(darkEditBrush)
			case *walk.TextEdit:
				w.SetTextColor(darkTextColor)
				w.SetBackground(darkEditBrush)
			case *walk.ListBox:
				w.SetBackground(darkEditBrush)
				if base := w.ItemStyler(); base != nil {
					w.SetItemStyler(darkListStyler{base: base})
				}
				w.Invalidate()
			case *walk.PushButton:
				w.SetBackground(darkButtonBrush)
				w.Invalidate()
			case *walk.CheckBox:
				w.SetBackground(darkPanelBrush)
				w.Invalidate()
			case *walk.TabPage:
				w.SetBackground(darkPanelBrush)
			}
			if container, ok := widget.(walk.Container); ok {
				visit(container.Children())
			}
			if tw, ok := widget.(*walk.TabWidget); ok {
				for j := 0; j < tw.Pages().Len(); j++ {
					page := tw.Pages().At(j)
					page.SetBackground(darkPanelBrush)
					visit(page.Children())
				}
			}
		}
	}
	visit(form.Children())
	theme := syscall.StringToUTF16Ptr("DarkMode_Explorer")
	var applyToChildren func(hwnd win.HWND)
	applyToChildren = func(hwnd win.HWND) {
		for child := win.GetWindow(hwnd, win.GW_CHILD); child != 0; child = win.GetWindow(child, win.GW_HWNDNEXT) {
			_ = win.SetWindowTheme(child, theme, nil)
			removeControlBorder(child)
			applyToChildren(child)
		}
	}
	applyToChildren(form.Handle())
}

// removeControlBorder strips the light themed border from buttons
// (via BS_FLAT) and edit/list controls (via WS_BORDER removal) so
// dark surfaces meet the panel without a bright outline.
func removeControlBorder(hwnd win.HWND) {
	cls := windowClass(hwnd)
	style := win.GetWindowLong(hwnd, win.GWL_STYLE)
	var newStyle int32
	switch {
	case strings.EqualFold(cls, "Button"):
		newStyle = style | win.BS_FLAT
	case strings.EqualFold(cls, "ListBox"), strings.Contains(strings.ToLower(cls), "edit"):
		newStyle = style &^ win.WS_BORDER
	default:
		return
	}
	if newStyle != style {
		win.SetWindowLong(hwnd, win.GWL_STYLE, newStyle)
		win.SetWindowPos(hwnd, 0, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)
	}
}

func showVMDialog(owner walk.Form, current vm.VM) (vm.VM, bool) {
	title := "Add Virtual Machine"
	if current.VMID != 0 {
		title = fmt.Sprintf("VM %d settings", current.VMID)
	}
	var dlg *walk.Dialog
	var nameEdit, isoEdit, diskEdit, diskSizeEdit, memoryEdit, cpusEdit *walk.LineEdit
	var machineEdit, cpuEdit, accelEdit, nicModelEdit *walk.LineEdit
	var uefiCheck *walk.CheckBox
	var useISOCheck *walk.CheckBox
	var isoBrowseBtn *walk.PushButton
	var argsEdit, forwardsEdit, drivesEdit *walk.TextEdit
	var okButton, cancelButton *walk.PushButton
	accepted := false
	result := current

	read := func() (vm.VM, error) {
		memory, err := strconv.Atoi(strings.TrimSpace(memoryEdit.Text()))
		if err != nil {
			return vm.VM{}, fmt.Errorf("memory must be a number")
		}
		cpus, err := strconv.Atoi(strings.TrimSpace(cpusEdit.Text()))
		if err != nil {
			return vm.VM{}, fmt.Errorf("CPU count must be a number")
		}
		diskSizeGB := 0
		if sizeText := strings.TrimSpace(diskSizeEdit.Text()); sizeText != "" {
			diskSizeGB, err = strconv.Atoi(sizeText)
			if err != nil {
				return vm.VM{}, fmt.Errorf("disk size must be a number of GB")
			}
		}
		isoPath := ""
		if useISOCheck.Checked() {
			isoPath = strings.TrimSpace(isoEdit.Text())
		}
		var drives []vm.Drive
		for _, line := range splitArgs(drivesEdit.Text()) {
			parts := strings.Split(line, ";")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			if len(parts) > 3 || parts[0] == "" {
				return vm.VM{}, fmt.Errorf("extra drive %q: expected path;interface;format", line)
			}
			drive := vm.Drive{Path: parts[0]}
			if len(parts) > 1 {
				drive.Interface = parts[1]
			}
			if len(parts) > 2 {
				drive.Format = parts[2]
			}
			drives = append(drives, drive)
		}
		forwards := splitArgs(forwardsEdit.Text())
		var nics []vm.NIC
		if model := strings.TrimSpace(nicModelEdit.Text()); model != "" || len(forwards) > 0 {
			nics = []vm.NIC{{Model: model, HostForwards: forwards}}
		}
		return vm.VM{
			VMID:        current.VMID,
			Name:        strings.TrimSpace(nameEdit.Text()),
			QEMUPath:    current.QEMUPath,
			ISOPath:     isoPath,
			DiskPath:    strings.TrimSpace(diskEdit.Text()),
			DiskSizeGB:  diskSizeGB,
			MemoryMB:    memory,
			CPUs:        cpus,
			Machine:     strings.TrimSpace(machineEdit.Text()),
			CPUModel:    strings.TrimSpace(cpuEdit.Text()),
			Accel:       strings.TrimSpace(accelEdit.Text()),
			UEFI:        uefiCheck.Checked(),
			ExtraDrives: drives,
			NICs:        nics,
			ExtraArgs:   splitArgs(argsEdit.Text()),
		}, nil
	}
	onOK := func() {
		machine, err := read()
		if err != nil {
			walk.MsgBox(dlg, "QEMU Manager", err.Error(), walk.MsgBoxIconError)
			return
		}
		result = machine
		accepted = true
		dlg.Accept()
	}

	err := (Dialog{
		AssignTo:      &dlg,
		Title:         title,
		MinSize:       Size{Width: 620, Height: 680},
		DefaultButton: &okButton,
		CancelButton:  &cancelButton,
		Layout:        VBox{Margins: Margins{Left: 12, Top: 12, Right: 12, Bottom: 12}},
		Children: []Widget{
			Composite{
				Layout: Grid{Columns: 2},
				Children: []Widget{
					Label{Text: "Name"},
					LineEdit{AssignTo: &nameEdit},
					Label{Text: "Use ISO image"},
					CheckBox{
						AssignTo: &useISOCheck,
						Text:     "Attach boot ISO",
						Checked:  current.ISOPath != "",
						OnClicked: func() {
							enabled := useISOCheck.Checked()
							isoEdit.SetEnabled(enabled)
							isoBrowseBtn.SetEnabled(enabled)
						},
					},
					Label{Text: "Boot ISO (.iso)"},
					Composite{
						Layout: HBox{},
						Children: []Widget{
							LineEdit{AssignTo: &isoEdit, StretchFactor: 1},
							PushButton{AssignTo: &isoBrowseBtn, Text: "Browse...", OnClicked: func() {
								browseFile(dlg, "Select ISO image", "ISO images (*.iso)|*.iso|All files (*.*)|*.*", isoEdit)
							}},
						},
					},
					Label{Text: "Disk image (.img, .qcow2, .raw)"},
					Composite{
						Layout: HBox{},
						Children: []Widget{
							LineEdit{AssignTo: &diskEdit, StretchFactor: 1},
							PushButton{Text: "Browse...", OnClicked: func() {
								browseFile(dlg, "Select disk image", "Disk images (*.qcow2;*.img;*.raw)|*.qcow2;*.img;*.raw|All files (*.*)|*.*", diskEdit)
							}},
						},
					},
					Label{Text: "Storage size (GB)"},
					LineEdit{AssignTo: &diskSizeEdit},
					Label{Text: "Created as qcow2 on start if the disk file is missing. Leave Disk image empty to auto-create under the storage path.", ColumnSpan: 2},
					Label{Text: "UEFI firmware"},
					CheckBox{
						AssignTo: &uefiCheck,
						Text:     "Use UEFI (auto-detect edk2 in QEMU share folder)",
						Checked:  current.UEFI || current.VMID == 0,
					},
					Label{Text: "Machine"},
					LineEdit{AssignTo: &machineEdit},
					Label{Text: "CPU model"},
					LineEdit{AssignTo: &cpuEdit},
					Label{Text: "Accelerator"},
					LineEdit{AssignTo: &accelEdit},
					Label{Text: "NIC model"},
					LineEdit{AssignTo: &nicModelEdit},
					Label{Text: "Port forwards, one per line (e.g. tcp:127.0.0.1:50000-:50000)", ColumnSpan: 2},
					TextEdit{AssignTo: &forwardsEdit, ColumnSpan: 2, VScroll: true, MinSize: Size{Width: 100, Height: 60}},
					Label{Text: "Extra drives, one per line: path;interface;format (e.g. D:\\data.qcow2;virtio;qcow2)", ColumnSpan: 2},
					TextEdit{AssignTo: &drivesEdit, ColumnSpan: 2, VScroll: true, MinSize: Size{Width: 100, Height: 60}},
					Label{Text: "Memory (MB)"},
					LineEdit{AssignTo: &memoryEdit},
					Label{Text: "CPU cores"},
					LineEdit{AssignTo: &cpusEdit},
					Label{Text: "Extra arguments (one per line)", ColumnSpan: 2},
					TextEdit{AssignTo: &argsEdit, ColumnSpan: 2, VScroll: true, MinSize: Size{Width: 100, Height: 60}},
				},
			},
			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{AssignTo: &okButton, Text: "OK", OnClicked: onOK},
					PushButton{AssignTo: &cancelButton, Text: "Cancel", OnClicked: func() { dlg.Cancel() }},
				},
			},
		},
	}).Create(owner)
	if err != nil {
		walk.MsgBox(owner, "QEMU Manager", "Failed to create dialog: "+err.Error(), walk.MsgBoxIconError)
		return current, false
	}
	assignMissingControlIDs(dlg)
	applyDarkTheme(dlg)

	_ = nameEdit.SetText(current.Name)
	_ = isoEdit.SetText(current.ISOPath)
	isoEdit.SetEnabled(current.ISOPath != "")
	isoBrowseBtn.SetEnabled(current.ISOPath != "")
	_ = diskEdit.SetText(current.DiskPath)
	_ = diskSizeEdit.SetText(strconv.Itoa(current.DiskSizeGB))
	_ = machineEdit.SetText(current.Machine)
	_ = cpuEdit.SetText(current.CPUModel)
	_ = accelEdit.SetText(current.Accel)
	if len(current.NICs) > 0 {
		_ = nicModelEdit.SetText(current.NICs[0].Model)
		_ = forwardsEdit.SetText(strings.Join(current.NICs[0].HostForwards, "\n"))
	}
	var driveLines []string
	for _, drive := range current.ExtraDrives {
		iface := drive.Interface
		if iface == "" {
			iface = "virtio"
		}
		line := drive.Path + ";" + iface
		if drive.Format != "" {
			line += ";" + drive.Format
		}
		driveLines = append(driveLines, line)
	}
	_ = drivesEdit.SetText(strings.Join(driveLines, "\n"))
	_ = memoryEdit.SetText(strconv.Itoa(current.MemoryMB))
	_ = cpusEdit.SetText(strconv.Itoa(current.CPUs))
	_ = argsEdit.SetText(strings.Join(current.ExtraArgs, "\n"))
	dlg.Run()
	return result, accepted
}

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
	if err := core.Start(context.Background()); err != nil {
		walk.MsgBox(nil, "QEMU Manager", "Failed to start: "+err.Error(), walk.MsgBoxIconError)
		return
	}

	var mw *walk.MainWindow
	var tabWidget *walk.TabWidget
	var vmListBox *walk.ListBox
	var vmStatusLabel *walk.Label
	var vmCommandPreview *walk.TextEdit
	var qemuPathEdit, storagePathEdit *walk.LineEdit
	var settingsStatus, resolvedLabel *walk.Label

	vmModel := &vmListModel{}
	var machines []vm.VM
	// notify shows an informational alert box. There is no status bar;
	// user feedback is presented as dialogs.
	notify := func(text string) {
		walk.MsgBox(mw, "QEMU Manager", text, walk.MsgBoxIconInformation)
	}

	refreshVMs := func() {
		list, err := core.VMs()
		if err != nil {
			_ = vmStatusLabel.SetText("Failed to load VMs: " + err.Error())
			return
		}
		machines = list
		items := make([]string, len(list))
		for i, machine := range list {
			items[i] = fmt.Sprintf("%3d  %s  |  %s  |  %d MB  |  %d CPU", machine.VMID, machine.Name, core.VMStatus(machine.VMID), machine.MemoryMB, machine.CPUs)
		}
		vmModel.SetItems(items)
		_ = vmStatusLabel.SetText(fmt.Sprintf("%d VM(s)", len(list)))
	}
	selectedVM := func() (vm.VM, bool) {
		index := vmListBox.CurrentIndex()
		if index < 0 || index >= len(machines) {
			walk.MsgBox(mw, "QEMU Manager", "Select a virtual machine first.", walk.MsgBoxIconInformation)
			return vm.VM{}, false
		}
		return machines[index], true
	}
	addVM := func() {
		machine, ok := showVMDialog(mw, vm.VM{Name: "New VM", MemoryMB: 2048, CPUs: 2, Machine: "q35", UEFI: true})
		if !ok {
			return
		}
		if _, err := core.SaveVM(machine); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Failed to add VM: "+err.Error(), walk.MsgBoxIconError)
			notify("Add failed")
			return
		}
		refreshVMs()
		_ = vmListBox.SetCurrentIndex(len(machines) - 1)
		notify(fmt.Sprintf("VM %d added", machine.VMID))
	}
	editVM := func() {
		machine, ok := selectedVM()
		if !ok {
			return
		}
		updated, ok := showVMDialog(mw, machine)
		if !ok {
			notify("Edit cancelled")
			return
		}
		if _, err := core.SaveVM(updated); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Failed to save VM: "+err.Error(), walk.MsgBoxIconError)
			return
		}
		refreshVMs()
		notify(fmt.Sprintf("VM %d saved", updated.VMID))
	}
	deleteVM := func() {
		machine, ok := selectedVM()
		if !ok {
			return
		}
		result := walk.MsgBox(mw, "QEMU Manager", fmt.Sprintf("Delete VM %d (%s)?", machine.VMID, machine.Name), walk.MsgBoxYesNo|walk.MsgBoxIconQuestion)
		if result != walk.DlgCmdYes {
			return
		}
		if err := core.DeleteVM(machine.VMID); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Failed to delete VM: "+err.Error(), walk.MsgBoxIconError)
			return
		}
		refreshVMs()
		notify(fmt.Sprintf("VM %d deleted", machine.VMID))
	}
	startVM := func() {
		machine, ok := selectedVM()
		if !ok {
			return
		}
		if err := core.StartVM(machine.VMID); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Failed to start VM: "+err.Error(), walk.MsgBoxIconError)
			return
		}
		refreshVMs()
		notify(fmt.Sprintf("VM %d started", machine.VMID))
	}
	stopVM := func() {
		machine, ok := selectedVM()
		if !ok {
			return
		}
		if err := core.StopVM(machine.VMID); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Failed to stop VM: "+err.Error(), walk.MsgBoxIconError)
			return
		}
		refreshVMs()
		notify(fmt.Sprintf("VM %d stopped", machine.VMID))
	}
	previewVM := func() {
		machine, ok := selectedVM()
		if !ok {
			return
		}
		command, err := core.BuildVMCommand(machine.VMID)
		if err != nil {
			_ = vmCommandPreview.SetText("Preview failed: " + err.Error())
			return
		}
		_ = vmCommandPreview.SetText(command)
		notify("Command preview updated")
	}
	fillSettings := func(settings config.Settings) {
		_ = qemuPathEdit.SetText(settings.QEMUPath)
		_ = storagePathEdit.SetText(settings.StoragePath)
	}
	refreshResolved := func() {
		resolved := core.ResolvedQEMU()
		if resolved.Path == "" {
			_ = resolvedLabel.SetText("QEMU executable: not found")
			return
		}
		_ = resolvedLabel.SetText(fmt.Sprintf("QEMU executable: %s (source: %s)", resolved.Path, resolved.Source))
	}
	readSettings := func() (config.Settings, error) {
		return config.Settings{
			QEMUPath:    strings.TrimSpace(qemuPathEdit.Text()),
			StoragePath: strings.TrimSpace(storagePathEdit.Text()),
		}, nil
	}
	saveSettings := func() {
		settings, err := readSettings()
		if err == nil {
			err = core.SaveSettings(settings)
		}
		if err != nil {
			_ = settingsStatus.SetText("Save failed: " + err.Error())
			notify("Settings save failed")
			return
		}
		_ = settingsStatus.SetText("Settings saved")
		notify("Settings saved")
		refreshResolved()
	}
	reloadSettings := func() {
		fillSettings(core.Settings())
		refreshResolved()
		_ = settingsStatus.SetText("Settings reloaded")
		notify("Settings reloaded")
	}

	if err := (MainWindow{
		AssignTo:        &mw,
		Title:           "QEMU Manager",
		DisableMaximize: true,
		DisableResizing: true,
		MinSize:         Size{Width: 640, Height: 600},
		Size:            Size{Width: 640, Height: 600},
		Layout:          VBox{MarginsZero: true, SpacingZero: true},
		Children: []Widget{
			TabWidget{
				AssignTo:      &tabWidget,
				StretchFactor: 1,
				MinSize:       Size{Width: 584, Height: 460},
				Pages: []TabPage{
					{
						Title:  "Virtual Machines",
						Layout: VBox{MarginsZero: true, SpacingZero: true},
						Children: []Widget{
							ListBox{AssignTo: &vmListBox, Model: vmModel, StretchFactor: 1, MinSize: Size{Width: 100, Height: 80}},
							Label{AssignTo: &vmStatusLabel, MaxSize: Size{Height: 20}},
							Composite{
								Layout:  HBox{},
								MaxSize: Size{Height: 46},
								Children: []Widget{
									PushButton{Text: "Add VM", OnClicked: addVM},
									PushButton{Text: "Edit VM", OnClicked: editVM},
									PushButton{Text: "Delete VM", OnClicked: deleteVM},
									PushButton{Text: "Start VM", OnClicked: startVM},
									PushButton{Text: "Stop VM", OnClicked: stopVM},
									PushButton{Text: "Preview CMD", OnClicked: previewVM},
									HSpacer{},
								},
							},
							TextEdit{AssignTo: &vmCommandPreview, ReadOnly: true, VScroll: true, MaxSize: Size{Height: 150}, MinSize: Size{Width: 100, Height: 60}},
						},
					},
					{
						Title:  "Settings",
						Layout: VBox{MarginsZero: true, SpacingZero: true},
						Children: []Widget{
							Composite{
								Layout: Grid{Columns: 2},
								Children: []Widget{
									Label{Text: "General settings (applied to all VMs)", Font: Font{Bold: true}, ColumnSpan: 2},
									Label{Text: "QEMU executable or directory"},
									Composite{
										Layout: HBox{},
										Children: []Widget{
											LineEdit{AssignTo: &qemuPathEdit, StretchFactor: 1},
											PushButton{Text: "Browse...", OnClicked: func() {
												browseFile(mw, "Select QEMU executable", "Executable files (*.exe)|*.exe|All files (*.*)|*.*", qemuPathEdit)
											}},
										},
									},
									Label{Text: "Storage path"},
									Composite{
										Layout: HBox{},
										Children: []Widget{
											LineEdit{AssignTo: &storagePathEdit, StretchFactor: 1},
											PushButton{Text: "Browse...", OnClicked: func() {
												browseFolder(mw, "Select storage folder", storagePathEdit)
											}},
										},
									},
								},
							},
							Composite{
								Layout: HBox{},
								Children: []Widget{
									PushButton{Text: "Save", OnClicked: saveSettings},
									PushButton{Text: "Reload", OnClicked: reloadSettings},
									HSpacer{},
								},
							},
							Label{AssignTo: &settingsStatus},
							Label{AssignTo: &resolvedLabel},
							VSpacer{},
						},
					},
				},
			},
		},
	}).Create(); err != nil {
		walk.MsgBox(nil, "QEMU Manager", "Failed to create window: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	assignMissingControlIDs(mw)
	applyDarkTheme(mw)
	// Walk always creates a menu toolbar; hide the empty strip so it
	// does not overlay the tab headers. There is no menu bar.
	if tb := mw.ToolBar(); tb != nil {
		tb.SetVisible(false)
	}
	// Never restore a previously selected tab: Virtual Machines (index 0)
	// is always the panel shown on startup.
	mw.SetPersistent(false)
	tabWidget.SetPersistent(false)

	fillSettings(core.Settings())
	refreshResolved()
	refreshVMs()

	mw.Closing().Attach(func(canceled *bool, _ walk.CloseReason) {
		if err := core.Stop(); err != nil {
			walk.MsgBox(mw, "QEMU Manager", "Shutdown error: "+err.Error(), walk.MsgBoxIconError)
		}
	})

	mw.Show()
	// Compact Rufus-sized window on every start, even if a previous
	// session left it maximized.
	if win.IsZoomed(mw.Handle()) {
		win.ShowWindow(mw.Handle(), win.SW_RESTORE)
	}
	_ = mw.SetSize(walk.Size{Width: 640, Height: 600})
	// Virtual Machines is always the default panel. This runs after Show
	// because Walk restores the previously selected tab during Show.
	_ = tabWidget.SetCurrentIndex(0)
	tabWidget.Pages().At(0).SetVisible(true)
	tabWidget.Pages().At(1).SetVisible(false)
	walk.App().Run()
}

func splitArgs(text string) []string {
	var args []string
	for _, line := range strings.Split(text, "\n") {
		if arg := strings.TrimSpace(line); arg != "" {
			args = append(args, arg)
		}
	}
	return args
}

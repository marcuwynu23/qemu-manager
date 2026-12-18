package vm

import "testing"

func TestValidateDiskSizeGB(t *testing.T) {
	base := VM{Name: "vm", MemoryMB: 1024, CPUs: 1}

	for _, size := range []int{0, 1, 64, 1048576} {
		v := base
		v.DiskSizeGB = size
		if err := v.Validate(); err != nil {
			t.Errorf("DiskSizeGB=%d: unexpected error %v", size, err)
		}
	}
	for _, size := range []int{-1, 1048577} {
		v := base
		v.DiskSizeGB = size
		if err := v.Validate(); err == nil {
			t.Errorf("DiskSizeGB=%d: expected error, got nil", size)
		}
	}
}

func TestDiskSizeGBDocumentRoundTrip(t *testing.T) {
	want := VM{VMID: 100, Name: "vm", DiskSizeGB: 32, MemoryMB: 2048, CPUs: 2}
	if got := DecodeVM(want.Document()); got.DiskSizeGB != want.DiskSizeGB {
		t.Fatalf("DiskSizeGB = %d, want %d", got.DiskSizeGB, want.DiskSizeGB)
	}
}

func TestProfileDocumentRoundTrip(t *testing.T) {
	want := VM{
		VMID:        100,
		Name:        "talos-node1",
		MemoryMB:    6144,
		CPUs:        4,
		Machine:     "q35",
		CPUModel:    "max",
		Accel:       "tcg,thread=multi",
		UEFI:        true,
		ExtraDrives: []Drive{{Path: `D:\data.qcow2`, Interface: "virtio", Format: "qcow2", ReadOnly: true}},
		NICs:        []NIC{{Model: "e1000", HostForwards: []string{"tcp:127.0.0.1:6443-:6443"}}},
	}
	got := DecodeVM(want.Document())
	if got.Machine != want.Machine || got.CPUModel != want.CPUModel || got.Accel != want.Accel || !got.UEFI {
		t.Fatalf("profile = %+v", got)
	}
	if len(got.ExtraDrives) != 1 || got.ExtraDrives[0] != want.ExtraDrives[0] {
		t.Fatalf("ExtraDrives = %+v", got.ExtraDrives)
	}
	if len(got.NICs) != 1 || got.NICs[0].Model != "e1000" || len(got.NICs[0].HostForwards) != 1 {
		t.Fatalf("NICs = %+v", got.NICs)
	}
}

func TestValidateDriveAndNIC(t *testing.T) {
	if err := ValidateDrive(Drive{Path: `D:\a.qcow2`, Interface: "virtio"}); err != nil {
		t.Fatalf("ValidateDrive valid: %v", err)
	}
	if err := ValidateDrive(Drive{Path: `D:\a.qcow2`, Interface: "bogus"}); err == nil {
		t.Fatal("ValidateDrive accepted bogus interface")
	}
	if err := ValidateNIC(NIC{Model: "e1000", HostForwards: []string{"udp::5353-:53"}}); err != nil {
		t.Fatalf("ValidateNIC valid: %v", err)
	}
	if err := ValidateNIC(NIC{HostForwards: []string{"http://x"}}); err == nil {
		t.Fatal("ValidateNIC accepted malformed forward")
	}
}

func TestSeedISOValidationAndRoundTrip(t *testing.T) {
	valid := VM{Name: "vm", MemoryMB: 1024, CPUs: 1, SeedISOPath: `D:\seed.iso`}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate valid seed: %v", err)
	}
	invalid := valid
	invalid.SeedISOPath = `D:\seed.img`
	if err := invalid.Validate(); err == nil {
		t.Fatal("Validate accepted .img seed path")
	}
	if got := DecodeVM(valid.Document()); got.SeedISOPath != valid.SeedISOPath {
		t.Fatalf("SeedISOPath round-trip = %q, want %q", got.SeedISOPath, valid.SeedISOPath)
	}
	if cfg := valid.RunConfig(); cfg.SeedISOPath != valid.SeedISOPath {
		t.Fatalf("RunConfig SeedISOPath = %q", cfg.SeedISOPath)
	}
}

func TestValidateImagePathBranches(t *testing.T) {
	for _, tt := range []struct {
		name string
		fn   func(string) error
		path string
	}{
		{"iso empty", ValidateISO, ""},
		{"iso spaces", ValidateISO, "   "},
		{"iso nul", ValidateISO, "a\x00b.iso"},
		{"iso wrong ext", ValidateISO, `C:\disk.qcow2`},
		{"iso uppercase ok", ValidateISO, `C:\BOOT.ISO`},
		{"disk nul", ValidateDisk, "a\x00b.qcow2"},
		{"disk ok", ValidateDisk, `C:\disk.img`},
	} {
		err := tt.fn(tt.path)
		wantErr := !(tt.name == "iso uppercase ok" || tt.name == "disk ok")
		if wantErr && err == nil {
			t.Errorf("%s: expected error for %q", tt.name, tt.path)
		}
		if !wantErr && err != nil {
			t.Errorf("%s: unexpected error for %q: %v", tt.name, tt.path, err)
		}
	}
}

func TestVMValidateBranches(t *testing.T) {
	base := VM{Name: "vm", MemoryMB: 1024, CPUs: 1}
	tests := []struct {
		name   string
		mutate func(v *VM)
	}{
		{"empty name", func(v *VM) { v.Name = "  " }},
		{"nul qemu path", func(v *VM) { v.QEMUPath = "a\x00b" }},
		{"memory zero", func(v *VM) { v.MemoryMB = 0 }},
		{"cpus zero", func(v *VM) { v.CPUs = -1 }},
		{"bad iso", func(v *VM) { v.ISOPath = `C:\boot.img` }},
		{"bad disk", func(v *VM) { v.DiskPath = `C:\boot.iso` }},
		{"machine newline", func(v *VM) { v.Machine = "q35\nsmp" }},
		{"cpu nul", func(v *VM) { v.CPUModel = "max\x00" }},
		{"accel cr", func(v *VM) { v.Accel = "tcg\r" }},
		{"bad extra arg", func(v *VM) { v.ExtraArgs = []string{"-x\n-y"} }},
	}
	for _, tt := range tests {
		v := base
		tt.mutate(&v)
		if err := v.Validate(); err == nil {
			t.Errorf("%s: expected validation error", tt.name)
		}
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("base VM should validate: %v", err)
	}
}

func TestValidateDriveBranches(t *testing.T) {
	for _, tt := range []struct {
		name  string
		drive Drive
		valid bool
	}{
		{"minimal", Drive{Path: `D:\a.qcow2`}, true},
		{"ide raw", Drive{Path: `D:\a.img`, Interface: "ide", Format: "raw"}, true},
		{"sata vmdk", Drive{Path: `D:\a.qcow2`, Interface: "sata", Format: "vmdk"}, true},
		{"bad path ext", Drive{Path: `D:\a.iso`}, false},
		{"bad format", Drive{Path: `D:\a.qcow2`, Format: "vhd"}, false},
		{"empty path", Drive{}, false},
	} {
		err := ValidateDrive(tt.drive)
		if tt.valid && err != nil {
			t.Errorf("%s: unexpected %v", tt.name, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("%s: expected error", tt.name)
		}
	}
}

func TestValidateHostForwardTable(t *testing.T) {
	cases := []struct {
		fwd   string
		valid bool
	}{
		{"tcp:127.0.0.1:50000-:50000", true},
		{"udp::5353-:53", true},
		{"tcp:0.0.0.0:8080-:80", true},
		{"tcp:127.0.0.1:8000-8010-:80", true},
		{"", false},
		{"tcp:127.0.0.1:80", false},
		{"http:127.0.0.1:80-:80", false},
		{"tcp:127.0.0.1:abc-:80", false},
		{"tcp:127.0.0.1:99999-:80", false},
		{"tcp:127.0.0.1:-:80", false},
		{"tcp:127.0.0.1:80-:", false},
		{"tcp:127.0.0.1:80-:99999", false},
	}
	for _, tt := range cases {
		err := ValidateHostForward(tt.fwd)
		if tt.valid && err != nil {
			t.Errorf("ValidateHostForward(%q): unexpected %v", tt.fwd, err)
		}
		if !tt.valid && err == nil {
			t.Errorf("ValidateHostForward(%q): expected error", tt.fwd)
		}
	}
}

func TestDecodeVMNumericAndInvalidJSON(t *testing.T) {
	cases := []struct {
		name string
		doc  map[string]any
	}{
		{"int types", map[string]any{"vmid": 100, "memory_mb": int32(2048), "cpus": 2, "disk_size_gb": float64(10)}},
		{"invalid drives json", map[string]any{"vmid": float64(1), "extra_drives": "not-json"}},
		{"invalid nics json", map[string]any{"vmid": float64(1), "nics": "{broken"}},
		{"missing fields", map[string]any{}},
	}
	for _, tt := range cases {
		got := DecodeVM(tt.doc)
		switch tt.name {
		case "int types":
			if got.VMID != 100 || got.MemoryMB != 2048 || got.CPUs != 2 || got.DiskSizeGB != 10 {
				t.Errorf("%s: got %+v", tt.name, got)
			}
		case "invalid drives json":
			if got.ExtraDrives != nil {
				t.Errorf("%s: ExtraDrives = %v, want nil", tt.name, got.ExtraDrives)
			}
		case "invalid nics json":
			if got.NICs != nil {
				t.Errorf("%s: NICs = %v, want nil", tt.name, got.NICs)
			}
		}
	}
}

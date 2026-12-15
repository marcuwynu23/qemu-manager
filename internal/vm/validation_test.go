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

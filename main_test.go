package main

import "testing"

func TestSplitArgs(t *testing.T) {
	got := splitArgs("  -accel whpx  \n\n-m 512\n")
	want := []string{"-accel whpx", "-m 512"}
	if len(got) != len(want) {
		t.Fatalf("splitArgs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitArgs = %v, want %v", got, want)
		}
	}
}

func TestSplitArgsEdgeCases(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"only blanks", " \n\t\n  ", nil},
		{"single", "-smp 2", []string{"-smp 2"}},
		{"crlf", "-a\r\n-b\r\n", []string{"-a", "-b"}},
		{"tabs trimmed", "\t-x\t\n", []string{"-x"}},
	}
	for _, tt := range cases {
		got := splitArgs(tt.in)
		if len(got) != len(tt.want) {
			t.Errorf("%s: splitArgs(%q) = %v, want %v", tt.name, tt.in, got, tt.want)
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("%s: splitArgs(%q)[%d] = %q, want %q", tt.name, tt.in, i, got[i], tt.want[i])
			}
		}
	}
}

func TestVMListModel(t *testing.T) {
	model := &vmListModel{}
	if got := model.ItemCount(); got != 0 {
		t.Fatalf("empty ItemCount = %d, want 0", got)
	}
	model.SetItems([]string{"100 vm-a", "101 vm-b"})
	if got := model.ItemCount(); got != 2 {
		t.Fatalf("ItemCount = %d, want 2", got)
	}
	if got := model.Value(0); got != "100 vm-a" {
		t.Fatalf("Value(0) = %v, want %q", got, "100 vm-a")
	}
	if got := model.Value(1); got != "101 vm-b" {
		t.Fatalf("Value(1) = %v, want %q", got, "101 vm-b")
	}
	model.SetItems(nil)
	if got := model.ItemCount(); got != 0 {
		t.Fatalf("cleared ItemCount = %d, want 0", got)
	}
}

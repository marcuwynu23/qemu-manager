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

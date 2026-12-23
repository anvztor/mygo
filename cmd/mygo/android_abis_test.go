package main

import (
	"slices"
	"testing"
)

func TestAndroidABIs(t *testing.T) {
	phones := []string{"arm64-v8a", "armeabi-v7a"}
	for _, tc := range []struct {
		abis []string
		arch string
		want []string
	}{
		{nil, "", []string{"arm64-v8a", "armeabi-v7a", "x86_64"}},
		{phones, "", phones},
		{phones, "amd64", []string{"x86_64"}}, // asked for by name
		{phones, "arm64", []string{"arm64-v8a"}},
	} {
		got, err := Android{ABIs: tc.abis}.abisFor(tc.arch)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("abis %v, arch %q: %v, %v; want %v", tc.abis, tc.arch, got, err, tc.want)
		}
	}
	if _, err := (Android{ABIs: []string{"arm64"}}).abisFor(""); err == nil {
		t.Error("an ABI Android has no name for is refused")
	}
	if _, err := (Android{}).abisFor("mips"); err == nil {
		t.Error("an unknown architecture is refused")
	}
}

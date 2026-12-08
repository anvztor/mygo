package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAndroidCleartextHosts(t *testing.T) {
	res := t.TempDir()
	if err := writeAndroidNetworkSecurity(res, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(res, "xml")); !os.IsNotExist(err) {
		t.Fatal("no hosts, no file")
	}
	if err := writeAndroidNetworkSecurity(res, []string{"127.0.0.1", "localhost"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(res, "xml", "mygo_network_security.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`cleartextTrafficPermitted="true"`, `>127.0.0.1</domain>`, `>localhost</domain>`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in\n%s", want, b)
		}
	}
	if err := writeAndroidNetworkSecurity(res, []string{"a b"}); err == nil {
		t.Error("a host with a space is refused")
	}
	c := &Config{}
	c.Android.CleartextHosts = []string{"127.0.0.1"}
	if m := string(androidManifest(c, nil)); !strings.Contains(m, `android:networkSecurityConfig="@xml/mygo_network_security"`) {
		t.Errorf("manifest names no config:\n%s", m)
	}
	if m := string(androidManifest(&Config{}, nil)); strings.Contains(m, "networkSecurityConfig") {
		t.Error("no hosts, no config in the manifest")
	}
}

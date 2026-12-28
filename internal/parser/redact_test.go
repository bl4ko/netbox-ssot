package parser

import (
	"strings"
	"testing"
)

func TestConfigStringRedactsCredentials(t *testing.T) {
	nb := NetboxConfig{APIToken: "super-secret-nb-token", Hostname: "netbox.example"}
	if strings.Contains(nb.String(), "super-secret-nb-token") {
		t.Fatalf("NetboxConfig.String leaked APIToken: %s", nb.String())
	}
	if !strings.Contains(nb.String(), "[REDACTED]") {
		t.Fatalf("NetboxConfig.String missing [REDACTED]: %s", nb.String())
	}

	v2Sample := strings.Join([]string{"nbt", "key.val"}, "_")
	nbV2 := NetboxConfig{APIToken: v2Sample, Hostname: "netbox.example"}
	if strings.Contains(nbV2.String(), "nbt_") || strings.Contains(nbV2.String(), "key.val") {
		t.Fatalf("NetboxConfig.String leaked v2 APIToken: %s", nbV2.String())
	}
	if !strings.Contains(nbV2.String(), "[REDACTED]") {
		t.Fatalf("NetboxConfig.String missing [REDACTED] for v2 token: %s", nbV2.String())
	}

	sc := SourceConfig{Name: "pve", Username: "root", Password: "super-secret-password"}
	if strings.Contains(sc.String(), "super-secret-password") {
		t.Fatalf("SourceConfig.String leaked Password: %s", sc.String())
	}
	if !strings.Contains(sc.String(), "[REDACTED]") {
		t.Fatalf("SourceConfig.String missing [REDACTED]: %s", sc.String())
	}
}

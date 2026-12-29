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

	apiTokenSample := strings.Join([]string{"super", "api", "val"}, "-")
	pveIDSample := strings.Join([]string{"svc@pve", "netbox-ssot"}, "!")
	pveSecretSample := strings.Join([]string{"super", "pve", "val"}, "-")
	sc := SourceConfig{
		Name:           "pve",
		Username:       "root",
		Password:       "super-secret-password",
		APIToken:       apiTokenSample,
		APITokenID:     pveIDSample,
		APITokenSecret: pveSecretSample,
	}
	scStr := sc.String()
	for _, sample := range []string{
		"super-secret-password",
		apiTokenSample,
		pveSecretSample,
	} {
		if strings.Contains(scStr, sample) {
			t.Fatalf("SourceConfig.String leaked secret %q: %s", sample, scStr)
		}
	}
	if !strings.Contains(scStr, "[REDACTED]") {
		t.Fatalf("SourceConfig.String missing [REDACTED]: %s", scStr)
	}
	if !strings.Contains(scStr, pveIDSample) {
		t.Fatalf("SourceConfig.String missing APITokenID: %s", scStr)
	}
}

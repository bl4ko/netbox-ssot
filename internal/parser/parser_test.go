package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func TestValidonfig(t *testing.T) {
	filename := filepath.Join("../../testdata/parser", "valid_config1.yaml")
	want := &Config{
		Logger: &LoggerConfig{
			Level: 2,
			Dest:  "test",
		},
		Netbox: &NetboxConfig{
			APIToken:               "netbox-token",
			Hostname:               "netbox.example.com",
			HTTPScheme:             "https",
			Port:                   666,
			ValidateCert:           true,
			Timeout:                constants.DefaultAPITimeout,
			Tag:                    constants.SsotTagName,
			TagColor:               constants.SsotTagColor,
			RemoveOrphans:          false,
			RemoveOrphansAfterDays: 5,
		},
		Sources: []SourceConfig{
			{
				Name:       "testolvm",
				Type:       "ovirt",
				HTTPScheme: "http",
				Port:       443,
				Hostname:   "testolvm.example.com",
				Username:   "admin@internal",
				Password:   "adminpass",
				IgnoredSubnets: []string{
					"172.16.0.0/12",
					"192.168.0.0/16",
					"fd00::/8",
				},
				ValidateCert: true,
				Tag:          "testing",
				TagColor:     "ff0000",
			}, {
				Name:       "paloalto",
				Type:       "paloalto",
				HTTPScheme: "http",
				Port:       443,
				Hostname:   "palo.example.com",
				Username:   "svcuser",
				Password:   "svcpassword",
				IgnoredSubnets: []string{
					"172.16.0.0/12",
					"192.168.0.0/16",
					"fd00::/8",
				},
				CollectArpData: true,
				ValidateCert:   true,
				TagColor:       constants.SourceTagColorMap[constants.PaloAlto],
				Tag:            "Source: paloalto",
				VlanSiteRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Default"},
				},
				VlanGroupRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Default"},
				},
				VlanGroupSiteRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Default"},
				},
				VlanTenantRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Default"},
				},
			},
			{
				Name:       "prodolvm",
				Type:       "ovirt",
				Port:       80,
				HTTPScheme: "https",
				Hostname:   "ovirt.example.com",
				Username:   "admin",
				Password:   "adminpass",
				IgnoredSubnets: []string{
					"172.16.0.0/12",
				},
				ValidateCert: true,
				Tag:          "Source: prodolvm",
				TagColor:     "aa1409",
				ClusterSiteRelations: utils.RegexRelations{
					{Regex: "Cluster_NYC", Value: "New York"},
					{Regex: "Cluster_FFM.*", Value: "Frankfurt"},
					{Regex: "Datacenter_BERLIN/*", Value: "Berlin"},
				},
				HostSiteRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Berlin"},
				},
				ClusterTenantRelations: utils.RegexRelations{
					{Regex: ".*Stark", Value: "Stark Industries"},
					{Regex: ".*", Value: "Default"},
				},
				HostTenantRelations: utils.RegexRelations{
					{Regex: ".*Health", Value: "Health Department"},
					{Regex: ".*", Value: "Default"},
				},
				VMTenantRelations: utils.RegexRelations{
					{Regex: ".*Health", Value: "Health Department"},
					{Regex: ".*", Value: "Default"},
				},
				DatacenterClusterGroupRelations: utils.RegexRelations{
					{Regex: ".*", Value: "Default"},
				},
			},
		},
	}
	got, err := ParseConfig(filename)
	if err != nil {
		t.Errorf("ParseConfig() error = %v", err)
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got = %+v\nwant %+v\n", got, want)
	}
}

func TestParseValidConfigs(t *testing.T) {
	testCases := []struct {
		filename string
	}{
		{
			filename: "valid_config1.yaml",
		},
		{
			filename: "valid_config2.yaml",
		},
		{
			filename: "valid_config3.yaml",
		},
		{
			filename: "valid_config4.yaml",
		},
		{
			filename: "valid_config5.yaml",
		},
		{
			filename: "valid_config6.yaml",
		},
		{
			filename: "valid_config7.yaml",
		},
		{
			filename: "valid_config8.yaml",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.filename, func(t *testing.T) {
			filename := filepath.Join("../../testdata/parser", tc.filename)
			_, err := ParseConfig(filename)
			if err != nil {
				t.Errorf("error parsing config: %s", err)
			}
		})
	}
}

func TestIgnoreFlags(t *testing.T) {
	filename := filepath.Join("../../testdata/parser", "valid_config8.yaml")
	config, err := ParseConfig(filename)
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if len(config.Sources) != 1 {
		t.Fatalf("expected 1 source, got %d", len(config.Sources))
	}
	src := config.Sources[0]

	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"ignoreTags", src.IgnoreTags, true},
		{"ignoreVMDisks", src.IgnoreVMDisks, true},
		{"ignoreVMTemplates", src.IgnoreVMTemplates, true},
		{"ignoreAssetTags", src.IgnoreAssetTags, true},
		{"removeStaleTags", src.RemoveStaleTags, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestIgnoreFlagsDefaultFalse(t *testing.T) {
	filename := filepath.Join("../../testdata/parser", "valid_config2.yaml")
	config, err := ParseConfig(filename)
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	for _, src := range config.Sources {
		if src.IgnoreTags {
			t.Errorf("source %s: ignoreTags should default to false", src.Name)
		}
		if src.IgnoreVMDisks {
			t.Errorf("source %s: ignoreVMDisks should default to false", src.Name)
		}
	}
}

type configTestCase struct {
	filename    string
	expectedErr string
}

func TestParseConfigInvalidConfigs(t *testing.T) {
	testCases := []configTestCase{
		{filename: "invalid_config1.yaml", expectedErr: "netbox.hostname: cannot be empty"},
		{
			filename:    "invalid_config2.yaml",
			expectedErr: "netbox.port: must be between 0 and 65535. Is 333333",
		},
		{filename: "invalid_config3.yaml", expectedErr: "testolvm.type is not valid"},
		{
			filename:    "invalid_config4.yaml",
			expectedErr: "netbox.httpScheme: must be either http or https. Is httpd",
		},
		{
			filename:    "invalid_config5.yaml",
			expectedErr: "prodovirt.httpScheme: must be either http or https. Is httpd",
		},
		{
			filename: "invalid_config6.yaml",
			expectedErr: "testolvm.hostTenantRelations: invalid regex relation: This should not work. " +
				"Should be of format: regex = value",
		},
		{
			filename:    "invalid_config7.yaml",
			expectedErr: "prodolvm.hostTenantRelations: invalid regex: [a-z++, in relation: [a-z++ = Should not work",
		},
		{
			filename:    "invalid_config8.yaml",
			expectedErr: "testolvm.port: must be between 0 and 65535. Is 1111111",
		},
		{filename: "invalid_config9.yaml", expectedErr: "logger.level: must be between 0 and 3"},
		{filename: "invalid_config10.yaml", expectedErr: "netbox.timeout: cannot be negative"},
		{filename: "invalid_config11.yaml", expectedErr: "netbox.apiToken: cannot be empty"},
		{
			filename:    "invalid_config12.yaml",
			expectedErr: "netbox.tagColor: must be a string of 6 hexadecimal characters",
		},
		{
			filename:    "invalid_config13.yaml",
			expectedErr: "netbox.tagColor: must be a string of 6 lowercase hexadecimal characters",
		},
		{
			filename:    "invalid_config14.yaml",
			expectedErr: "netbox.sourcePriority: len(config.Netbox.SourcePriority) != len(config.Sources)",
		},
		{
			filename:    "invalid_config15.yaml",
			expectedErr: "netbox.sourcePriority: wrongone doesn't exist in the sources array",
		},
		{filename: "invalid_config16.yaml", expectedErr: "source name: cannot be empty"},
		{filename: "invalid_config17.yaml", expectedErr: "wrong.hostname: cannot be empty"},
		{filename: "invalid_config18.yaml", expectedErr: "wrong.username: cannot be empty"},
		{filename: "invalid_config19.yaml", expectedErr: "wrong.password: cannot be empty"},
		{
			filename:    "invalid_config20.yaml",
			expectedErr: "wrong.ignoredSubnets: wrong format: 172.16.0.1",
		},
		{
			filename:    "invalid_config21.yaml",
			expectedErr: "wrong.interfaceFilter: wrong format: error parsing regexp: missing closing ): `($a[ba]`",
		},
		{
			filename:    "invalid_config22.yaml",
			expectedErr: "wrong.hostSiteRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config23.yaml",
			expectedErr: "wrong.clusterSiteRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config24.yaml",
			expectedErr: "wrong.clusterTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config25.yaml",
			expectedErr: "wrong.hostTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config26.yaml",
			expectedErr: "wrong.vmTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config27.yaml",
			expectedErr: "wrong.vlanGroupRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config28.yaml",
			expectedErr: "wrong.vlanTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config29.yaml",
			expectedErr: "logger.level: 2dasf is not a valid level",
		},
		{
			filename:    "invalid_config30.yaml",
			expectedErr: "fortigate.apiToken is required for fortigate",
		},
		{
			filename:    "invalid_config31.yaml",
			expectedErr: "netbox.removeOrphansAfterDays has no effect when netbox.removeOrphans is set to true",
		},
		{
			filename:    "invalid_config32.yaml",
			expectedErr: "wrong.datacenterClusterGroupRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config33.yaml",
			expectedErr: "wrong.caFile: open \\//: no such file or directory",
		},
		{
			filename:    "invalid_config34.yaml",
			expectedErr: "netbox.caFile: open wrong path: no such file or directory",
		},
		{
			filename:    "invalid_config35.yaml",
			expectedErr: "netbox.RemoveOrphansAfterDays: must be positive integer",
		},
		{
			filename:    "invalid_config36.yaml",
			expectedErr: "wrong.wlanTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{filename: "invalid_config37.yaml", expectedErr: "logger.dest: 7 is not a valid type"},
		{
			filename: "invalid_config38.yaml",
			expectedErr: "logger: yaml: unmarshal errors:\n  line 1: cannot unmarshal !!str `this sh...`" +
				" into map[string]interface {}",
		},
		{
			filename:    "invalid_config39.yaml",
			expectedErr: "wrong.vmRoleRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config40.yaml",
			expectedErr: "wrong.hostRoleRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config41.yaml",
			expectedErr: "wrong.datacenterClusterGroupRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config42.yaml",
			expectedErr: "wrong.vlanTenantRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config43.yaml",
			expectedErr: "wrong.vlanGroupRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config44.yaml",
			expectedErr: "wrong.customFieldMappings: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config45.yaml",
			expectedErr: "yaml: unmarshal errors:\n  line 18: cannot unmarshal !!int `123421334` into parser.realSourceConfig",
		},
		{
			filename:    "invalid_config46.yaml",
			expectedErr: "wrong.permittedSubnets: wrong format: 172.16.0.1",
		},
		{
			filename:    "invalid_config47.yaml",
			expectedErr: "wrong.vlanSiteRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config48.yaml",
			expectedErr: "wrong.vlanGroupSiteRelations: invalid regex: (wrong(), in relation: (wrong() = wwrong",
		},
		{
			filename:    "invalid_config49.yaml",
			expectedErr: "wrong.vlanFilter: wrong format: error parsing regexp: missing closing ): `($a[ba]`",
		},
		{
			filename:    "invalid_config1111.yaml",
			expectedErr: "open ../../testdata/parser/invalid_config1111.yaml: no such file or directory",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.filename, func(t *testing.T) {
			filename := filepath.Join("../../testdata/parser", tc.filename)
			_, err := ParseConfig(filename)
			if err == nil {
				t.Errorf("Expected error for %v, got nil", tc.filename)
			} else if strings.TrimSpace(err.Error()) != strings.TrimSpace(tc.expectedErr) {
				t.Errorf("Expected error: %v, got: %v", tc.expectedErr, err)
			}
		})
	}
}

func TestValidateCertDefaultsAndSSHFiles(t *testing.T) {
	dir := t.TempDir()
	caFile := filepath.Join(dir, "ca.pem")
	knownHosts := filepath.Join(dir, "known_hosts")
	sshConfig := filepath.Join(dir, "ssh_config")
	const testFilePerm = 0o600
	for _, p := range []string{caFile, knownHosts, sshConfig} {
		if err := os.WriteFile(p, []byte("placeholder\n"), testFilePerm); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	writeCfg := func(name, content string) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), testFilePerm); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	t.Run("defaults validateCert true and accepts explicit false without caFile", func(t *testing.T) {
		p := writeCfg("explicit.yaml", fmt.Sprintf(`
netbox:
  apiToken: tok
  hostname: nb.example.com
  validateCert: false
source:
  - name: r1
    type: ios-xe
    hostname: r1.example.com
    username: admin
    password: secret
    knownHostsFile: %q
    sshConfigFile: %q
  - name: r2
    type: ios-xe
    hostname: r2.example.com
    username: admin
    password: secret
    validateCert: false
`, knownHosts, sshConfig))
		cfg, err := ParseConfig(p)
		if err != nil {
			t.Fatalf("ParseConfig() error = %v", err)
		}
		if cfg.Netbox.ValidateCert {
			t.Errorf("netbox.ValidateCert = true, want false")
		}
		if !cfg.Sources[0].ValidateCert {
			t.Errorf("r1.ValidateCert = false, want default true")
		}
		if cfg.Sources[0].KnownHostsFile != knownHosts || cfg.Sources[0].SSHConfigFile != sshConfig {
			t.Errorf("unexpected SSH file paths: %+v", cfg.Sources[0])
		}
		if cfg.Sources[1].ValidateCert {
			t.Errorf("r2.ValidateCert = true, want explicit false")
		}
	})

	t.Run("rejects netbox caFile with validateCert false", func(t *testing.T) {
		p := writeCfg("nb-conflict.yaml", fmt.Sprintf(`
netbox:
  apiToken: tok
  hostname: nb.example.com
  validateCert: false
  caFile: %q
`, caFile))
		_, err := ParseConfig(p)
		if err == nil || !strings.Contains(err.Error(), "netbox.caFile") {
			t.Fatalf("expected netbox.caFile conflict error, got %v", err)
		}
	})

	t.Run("rejects source caFile with validateCert false", func(t *testing.T) {
		p := writeCfg("src-conflict.yaml", fmt.Sprintf(`
netbox:
  apiToken: tok
  hostname: nb.example.com
source:
  - name: pve
    type: proxmox
    hostname: pve.example.com
    username: root@pam
    password: secret
    validateCert: false
    caFile: %q
`, caFile))
		_, err := ParseConfig(p)
		if err == nil || !strings.Contains(err.Error(), "pve.caFile") {
			t.Fatalf("expected pve.caFile conflict error, got %v", err)
		}
	})

	t.Run("rejects unreadable knownHostsFile", func(t *testing.T) {
		p := writeCfg("bad-kh.yaml", `
netbox:
  apiToken: tok
  hostname: nb.example.com
source:
  - name: r1
    type: ios-xe
    hostname: r1.example.com
    username: admin
    password: secret
    knownHostsFile: /nonexistent/known_hosts
`)
		_, err := ParseConfig(p)
		if err == nil || !strings.Contains(err.Error(), "r1.knownHostsFile") {
			t.Fatalf("expected r1.knownHostsFile error, got %v", err)
		}
	})
}

func TestProxmoxAuthConfig(t *testing.T) {
	dir := t.TempDir()
	const testFilePerm = 0o600

	writeCfg := func(name, sourceYAML string) string {
		t.Helper()
		content := fmt.Sprintf(`
netbox:
  apiToken: tok
  hostname: nb.example.com
source:
%s
`, sourceYAML)
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), testFilePerm); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return p
	}

	t.Run("accepts valid apiTokenID and apiTokenSecret", func(t *testing.T) {
		p := writeCfg("pve-token.yaml", `  - name: pve
    type: proxmox
    hostname: pve.example.com
    port: 8006
    apiTokenID: svc@pve!netbox-ssot
    apiTokenSecret: example-secret-value`)
		cfg, err := ParseConfig(p)
		if err != nil {
			t.Fatalf("ParseConfig() error = %v", err)
		}
		if len(cfg.Sources) != 1 {
			t.Fatalf("len(Sources) = %d, want 1", len(cfg.Sources))
		}
		got := cfg.Sources[0]
		if got.APITokenID != "svc@pve!netbox-ssot" {
			t.Errorf("APITokenID = %q, want %q", got.APITokenID, "svc@pve!netbox-ssot")
		}
		if got.APITokenSecret != "example-secret-value" {
			t.Errorf("APITokenSecret = %q, want %q", got.APITokenSecret, "example-secret-value")
		}
	})

	t.Run("accepts valid username and password", func(t *testing.T) {
		p := writeCfg("pve-userpass.yaml", `  - name: pve
    type: proxmox
    hostname: pve.example.com
    port: 8006
    username: svc@pve
    password: secret`)
		if _, err := ParseConfig(p); err != nil {
			t.Fatalf("ParseConfig() error = %v", err)
		}
	})

	invalidCases := []struct {
		name        string
		sourceYAML  string
		expectedErr string
	}{
		{
			name: "missing apiTokenSecret",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: svc@pve!netbox-ssot`,
			expectedErr: "pve.apiTokenSecret: cannot be empty when apiTokenID is set",
		},
		{
			name: "missing apiTokenID",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: cannot be empty when apiTokenSecret is set",
		},
		{
			name: "invalid apiTokenID missing bang",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: svc@pve
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "invalid apiTokenID missing realm",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: svc!netbox-ssot
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "invalid apiTokenID empty token name",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: svc@pve!
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "invalid apiTokenID contains equals",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: svc@pve!netbox-ssot=secret
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "invalid apiTokenID empty user",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: "@pve!netbox-ssot"
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "invalid apiTokenID empty realm",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    apiTokenID: "svc@!netbox-ssot"
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve.apiTokenID: must be in format 'user@realm!tokenid'",
		},
		{
			name: "both apiToken and username/password set",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    username: svc@pve
    password: secret
    apiTokenID: svc@pve!netbox-ssot
    apiTokenSecret: example-secret-value`,
			expectedErr: "pve: cannot configure both apiTokenID/apiTokenSecret and username/password",
		},
		{
			name: "missing all auth fields",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com`,
			expectedErr: "pve.username: cannot be empty",
		},
		{
			name: "missing password",
			sourceYAML: `  - name: pve
    type: proxmox
    hostname: pve.example.com
    username: svc@pve`,
			expectedErr: "pve.password: cannot be empty",
		},
	}

	for i, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			p := writeCfg(fmt.Sprintf("pve-invalid-%d.yaml", i), tc.sourceYAML)
			_, err := ParseConfig(p)
			if err == nil {
				t.Fatalf("ParseConfig() error = nil, want %q", tc.expectedErr)
			}
			if err.Error() != tc.expectedErr {
				t.Errorf("ParseConfig() error = %q, want %q", err.Error(), tc.expectedErr)
			}
		})
	}
}

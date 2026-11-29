package utils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

func ExtractCPUArch(input string) string {
	re := regexp.MustCompile(`(?:x86_64|i[3-6]86|aarch64|arm64|ppc64le|s390x|mips64|riscv64)`)

	match := re.FindString(input)

	return match
}

func CPUArchToBits(arch string) string {
	archMap := map[string]string{
		"x86_64":  "64-bit",
		"amd64":   "64-bit",
		"i386":    "32-bit",
		"i486":    "32-bit",
		"i586":    "32-bit",
		"i686":    "32-bit",
		"aarch64": "64-bit",
		"arm64":   "64-bit",
		"arm":     "32-bit",
		"arm32":   "32-bit",
		"ppc64le": "64-bit",
		"s390x":   "64-bit",
		"mips64":  "64-bit",
		"riscv64": "64-bit",
	}

	if bits, exists := archMap[arch]; exists {
		return bits
	}
	return arch
}

func GeneratePlatformName(osDistribution string, osMajorVersion string, cpuArch string) string {
	if osDistribution != "" {
		osDistribution = SerializeOSName(osDistribution)
	} else {
		osDistribution = constants.DefaultOSName
	}

	if osMajorVersion != "" {
		osMajorVersion = fmt.Sprintf(" %s", osMajorVersion)
	}

	if cpuArch != "" {
		if !strings.Contains(osDistribution, "(") {
			cpuArch = fmt.Sprintf(" (%s)", CPUArchToBits(cpuArch))
		} else {
			cpuArch = ""
		}
	}

	return fmt.Sprintf("%s%s%s", osDistribution, osMajorVersion, cpuArch)
}

func GenerateDeviceTypeSlug(manufacturerName string, modelName string) string {
	manufacturerSlug := Slugify(manufacturerName)
	modelSlug := Slugify(modelName)
	return fmt.Sprintf("%s-%s", manufacturerSlug, modelSlug)
}

var ManufacturerMap = map[string]string{
	".*Cisco.*":    "Cisco",
	".*Fortinet.*": "Fortinet",
	".*Dell.*":     "Dell",
	"FTS Corp":     "Fujitsu",
	".*Fujitsu.*":  "Fujitsu",
	"^HP$":         "HPE",
	"^HP .*":       "HPE",
	".*Huawei.*":   "Huawei",
	".*Inspur.*":   "Inspur",
	".*Intel.*":    "Intel",
	"LEN":          "Lenovo",
	".*Nvidea.*":   "Nvidia",
	".*Samsung.*":  "Samsung",
}

func SerializeManufacturerName(manufacturer string) string {
	for regex, name := range ManufacturerMap {
		matched, _ := regexp.MatchString(regex, manufacturer)
		if matched {
			return name
		}
	}
	return manufacturer
}

var SpecificOSMap = map[string]string{
	"rhcos_x64":                           "RHCOS (64bit)",
	".*Red Hat Enterprise Linux CoreOS.*": "RHCOS",

	".*windows_2022.*": "Microsoft Windows 2022",

	".*ol_5x64.*":              "Oracle Linux 5 (64-bit)",
	".*ol_6x64.*":              "Oracle Linux 6 (64-bit)",
	".*ol_7x64.*":              "Oracle Linux 7 (64-bit)",
	".*ol_8x64.*":              "Oracle Linux 8 (64-bit)",
	".*ol_9x64.*":              "Oracle Linux 9 (64-bit)",
	"Microsoft Windows Server": "Microsoft Windows Server",
}

var UniversalOSMap = map[string]string{
	".*Red Hat Enterprise Linux.*": "RHEL",

	".*Windows.*": "Microsoft Windows",

	".*ol_.*":                 "Oracle Linux",
	"^Oracle$":                "Oracle Linux",
	".*Oracle Linux Server.*": "Oracle Linux",

	".*Centos.*": "Centos Linux",

	".*Rocky.*": "Rocky Linux",

	".*Alma.*": "Alma Linux",

	".*Ubuntu.*": "Ubuntu Linux",
}

func SerializeOSName(os string) string {
	if os == constants.DefaultOSName {
		return os
	}
	for regex, name := range SpecificOSMap {
		matched, _ := regexp.MatchString(regex, os)
		if matched {
			return name
		}
	}
	for regex, name := range UniversalOSMap {
		matched, _ := regexp.MatchString(regex, os)
		if matched {
			return name
		}
	}
	return os
}

package utils

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

func ReverseLookup(ipAddress string) string {
	TIMEOUT := 2 * time.Second //nolint:mnd
	ctx, cancel := context.WithTimeout(context.Background(), TIMEOUT)
	defer cancel()

	ipAddress = strings.Split(ipAddress, "/")[0]

	resolver := &net.Resolver{}
	names, err := resolver.LookupAddr(ctx, ipAddress)
	if err != nil || len(names) == 0 {
		return ""
	}

	domain := strings.TrimSuffix(names[0], ".")
	return domain
}

func Lookup(hostname string) string {
	TIMEOUT := 2 * time.Second //nolint:mnd
	ctx, cancel := context.WithTimeout(context.Background(), TIMEOUT)
	defer cancel()
	resolver := &net.Resolver{}
	addrs, err := resolver.LookupIPAddr(ctx, hostname)
	if err != nil || len(addrs) == 0 {
		return ""
	}
	return addrs[0].IP.String()
}

func SerializeMask(mask string) string {
	if strings.Contains(mask, ".") {
		maskBits, _ := MaskToBits(mask)
		return fmt.Sprintf("%d", maskBits)
	}
	return mask
}

func MaskToBits(mask string) (int, error) {
	ipMask := net.IPMask(net.ParseIP(mask).To4())
	if ipMask == nil {
		return 0, fmt.Errorf("invalid mask: %s", mask)
	}
	ones, _ := ipMask.Size()
	return ones, nil
}

func GetIPVersion(ipAddress string) int {
	ip := net.ParseIP(ipAddress)
	if ip == nil {
		return 0
	}
	if ip.To4() != nil {
		return constants.IPv4
	}
	return constants.IPv6
}

func RemoveZoneIndexFromIPAddress(ipAddress string) string {
	if strings.Contains(ipAddress, "%") {
		base := strings.Split(ipAddress, "%")[0]
		maskArr := strings.Split(ipAddress, "/")
		mask := ""
		if len(maskArr) > 1 {
			mask = "/" + maskArr[1]
		}
		ipAddress = base + mask
	}
	return ipAddress
}

func SubnetContainsIPAddress(ipAddress string, subnet string) bool {
	ipAddress = RemoveZoneIndexFromIPAddress(ipAddress)
	address := strings.Split(ipAddress, "/")[0]
	ip := net.ParseIP(address)
	if ip == nil {
		return false
	}
	_, ipnet, err := net.ParseCIDR(subnet)
	if err != nil {
		return false
	}
	return ipnet.Contains(ip)
}

func VerifySubnet(subnet string) bool {
	_, _, err := net.ParseCIDR(subnet)
	return err == nil
}

func subnetsContainIPAddress(ipAddress string, subnets []string) bool {
	for _, subnet := range subnets {
		if SubnetContainsIPAddress(ipAddress, subnet) {
			return true
		}
	}
	return false
}

func IsPermittedIPAddress(
	ipAddress string,
	permittedSubnets []string,
	ignoredSubnets []string,
) bool {
	if subnetsContainIPAddress(ipAddress, ignoredSubnets) {
		return false
	}
	if len(permittedSubnets) == 0 {
		return true
	}
	return subnetsContainIPAddress(ipAddress, permittedSubnets)
}

func GetPrefixAndMaskFromIPAddress(ipAddress string) (string, int, error) {
	_, ipNet, err := net.ParseCIDR(ipAddress)
	if err != nil {
		return "", 0, err
	}
	maskBits, _ := ipNet.Mask.Size()
	return ipNet.String(), maskBits, err
}

func IsHostPrefix(ipAddress string) bool {
	_, ipNet, err := net.ParseCIDR(ipAddress)
	if err != nil {
		return false
	}
	maskBits, _ := ipNet.Mask.Size()
	if ipNet.IP.To4() != nil {
		return maskBits == constants.MaxIPv4MaskBits
	}
	return maskBits == constants.MaxIPv6MaskBits
}

func GetIPAddressWithoutMask(ipAddress string) string {
	if idx := strings.LastIndex(ipAddress, "/"); idx != -1 {
		return ipAddress[:idx]
	}
	return ipAddress
}

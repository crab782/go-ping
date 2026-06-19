package netutil

import (
	"fmt"
	"net"
)

// ParseCIDR 解析 CIDR 格式的网段，返回可用 IP 列表
// 输入：CIDR 字符串（如 "192.168.1.0/24"）
// 输出：IP 列表 []string、总 IP 数 int、错误 error
// 排除网络地址和广播地址
func ParseCIDR(cidr string) ([]string, int, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid CIDR format: %w", err)
	}

	if ip.To4() == nil {
		return nil, 0, fmt.Errorf("only IPv4 is supported")
	}

	var ips []string
	totalIPs := 0

	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); incrementIP(ip) {
		totalIPs++
		// 排除网络地址和广播地址
		if !isNetworkAddress(ip, ipNet) && !isBroadcastAddress(ip, ipNet) {
			ips = append(ips, ip.String())
		}
	}

	return ips, totalIPs, nil
}

// incrementIP 递增 IP 地址
func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// isNetworkAddress 判断是否为网络地址（主机位全为 0）
func isNetworkAddress(ip net.IP, ipNet *net.IPNet) bool {
	networkIP := ipNet.IP.Mask(ipNet.Mask)
	return ip.Equal(networkIP)
}

// isBroadcastAddress 判断是否为广播地址（主机位全为 1）
func isBroadcastAddress(ip net.IP, ipNet *net.IPNet) bool {
	broadcastIP := getBroadcastAddress(ipNet)
	return ip.Equal(broadcastIP)
}

// getBroadcastAddress 计算广播地址
func getBroadcastAddress(ipNet *net.IPNet) net.IP {
	ip := ipNet.IP.Mask(ipNet.Mask)
	broadcast := make(net.IP, len(ip))
	copy(broadcast, ip)

	ones, bits := ipNet.Mask.Size()
	hostBits := bits - ones

	for i := 0; i < hostBits; i++ {
		pos := len(broadcast) - 1 - (i / 8)
		bit := uint(i % 8)
		broadcast[pos] |= (1 << bit)
	}

	return broadcast
}

// CountIPs 计算 CIDR 网段中的 IP 总数（包括网络地址和广播地址）
func CountIPs(cidr string) (int, error) {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return 0, fmt.Errorf("invalid CIDR format: %w", err)
	}

	ones, bits := ipNet.Mask.Size()
	hostBits := bits - ones

	return 1 << hostBits, nil
}

// GetNetworkInfo 获取网段的详细信息
func GetNetworkInfo(cidr string) (network, broadcast, mask string, totalIPs int, err error) {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", "", "", 0, fmt.Errorf("invalid CIDR format: %w", err)
	}

	networkIP := ipNet.IP.Mask(ipNet.Mask).String()
	broadcastIP := getBroadcastAddress(ipNet).String()
	ones, bits := ipNet.Mask.Size()
	mask = fmt.Sprintf("%d", ones)
	totalIPs = 1 << (bits - ones)

	return networkIP, broadcastIP, mask, totalIPs, nil
}

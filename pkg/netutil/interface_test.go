package netutil

import (
	"strings"
	"testing"
)

func TestParseCIDR(t *testing.T) {
	tests := []struct {
		name          string
		cidr          string
		wantTotalIPs  int
		wantIPCount   int
		wantErr       bool
		errContains   string
		checkNetwork  bool
		networkAddr   string
		broadcastAddr string
	}{
		{
			name:         "/24 网段",
			cidr:         "192.168.1.0/24",
			wantTotalIPs: 256,
			wantIPCount:  254, // 256 - 网络地址 - 广播地址
			wantErr:      false,
		},
		{
			name:         "/16 网段",
			cidr:         "192.168.0.0/16",
			wantTotalIPs: 65536,
			wantIPCount:  65534, // 65536 - 2
			wantErr:      false,
		},
		{
			name:         "/8 网段",
			cidr:         "10.0.0.0/8",
			wantTotalIPs: 16777216,
			wantIPCount:  16777214, // 16777216 - 2
			wantErr:      false,
		},
		{
			name:         "/30 网段 (最小可用)",
			cidr:         "192.168.1.0/30",
			wantTotalIPs: 4,
			wantIPCount:  2, // 4 - 2
			wantErr:      false,
		},
		{
			name:         "/28 网段",
			cidr:         "192.168.1.0/28",
			wantTotalIPs: 16,
			wantIPCount:  14, // 16 - 2
			wantErr:      false,
		},
		{
			name:        "无效 CIDR",
			cidr:        "invalid",
			wantErr:     true,
			errContains: "invalid CIDR format",
		},
		{
			name:        "IPv6 地址",
			cidr:        "2001:db8::/32",
			wantErr:     true,
			errContains: "only IPv4 is supported",
		},
		{
			name:        "缺失掩码",
			cidr:        "192.168.1.0",
			wantErr:     true,
			errContains: "invalid CIDR format",
		},
		{
			name:         "非标准网络地址 /24",
			cidr:         "192.168.1.128/24",
			wantTotalIPs: 256,
			wantIPCount:  254,
			wantErr:      false,
		},
		{
			name:         "/25 网段",
			cidr:         "192.168.1.0/25",
			wantTotalIPs: 128,
			wantIPCount:  126,
			wantErr:      false,
		},
		{
			name:         "/27 网段",
			cidr:         "192.168.1.0/27",
			wantTotalIPs: 32,
			wantIPCount:  30,
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ips, totalIPs, err := ParseCIDR(tt.cidr)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCIDR() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("ParseCIDR() error = %v, want error containing %v", err, tt.errContains)
				}
				return
			}

			if totalIPs != tt.wantTotalIPs {
				t.Errorf("ParseCIDR() totalIPs = %v, want %v", totalIPs, tt.wantTotalIPs)
			}

			if len(ips) != tt.wantIPCount {
				t.Errorf("ParseCIDR() len(ips) = %v, want %v", len(ips), tt.wantIPCount)
			}

			// 验证 IP 格式
			for i, ip := range ips {
				if !isValidIPv4(ip) {
					t.Errorf("ParseCIDR() ip[%d] = %v is not a valid IPv4", i, ip)
				}
			}

			// 验证不包含网络地址和广播地址
			if tt.checkNetwork {
				for _, ip := range ips {
					if ip == tt.networkAddr {
						t.Errorf("ParseCIDR() should not include network address %v", tt.networkAddr)
					}
					if ip == tt.broadcastAddr {
						t.Errorf("ParseCIDR() should not include broadcast address %v", tt.broadcastAddr)
					}
				}
			}
		})
	}
}

func TestParseCIDR_SpecificIPs(t *testing.T) {
	tests := []struct {
		name       string
		cidr       string
		shouldHave []string
		shouldNotHave []string
	}{
		{
			name: "/24 网段边界检查",
			cidr: "192.168.1.0/24",
			shouldHave: []string{
				"192.168.1.1",
				"192.168.1.128",
				"192.168.1.254",
			},
			shouldNotHave: []string{
				"192.168.1.0",   // 网络地址
				"192.168.1.255", // 广播地址
			},
		},
		{
			name: "/30 网段边界检查",
			cidr: "192.168.1.0/30",
			shouldHave: []string{
				"192.168.1.1",
				"192.168.1.2",
			},
			shouldNotHave: []string{
				"192.168.1.0",   // 网络地址
				"192.168.1.3",   // 广播地址
			},
		},
		{
			name: "/16 网段边界检查",
			cidr: "192.168.0.0/16",
			shouldHave: []string{
				"192.168.0.1",
				"192.168.255.254",
			},
			shouldNotHave: []string{
				"192.168.0.0",     // 网络地址
				"192.168.255.255", // 广播地址
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ips, _, err := ParseCIDR(tt.cidr)
			if err != nil {
				t.Fatalf("ParseCIDR() unexpected error = %v", err)
			}

			ipMap := make(map[string]bool)
			for _, ip := range ips {
				ipMap[ip] = true
			}

			for _, ip := range tt.shouldHave {
				if !ipMap[ip] {
					t.Errorf("ParseCIDR() should have IP %v", ip)
				}
			}

			for _, ip := range tt.shouldNotHave {
				if ipMap[ip] {
					t.Errorf("ParseCIDR() should not have IP %v", ip)
				}
			}
		})
	}
}

func TestCountIPs(t *testing.T) {
	tests := []struct {
		name     string
		cidr     string
		wantIPs  int
		wantErr  bool
	}{
		{name: "/8", cidr: "10.0.0.0/8", wantIPs: 16777216, wantErr: false},
		{name: "/16", cidr: "192.168.0.0/16", wantIPs: 65536, wantErr: false},
		{name: "/24", cidr: "192.168.1.0/24", wantIPs: 256, wantErr: false},
		{name: "/25", cidr: "192.168.1.0/25", wantIPs: 128, wantErr: false},
		{name: "/26", cidr: "192.168.1.0/26", wantIPs: 64, wantErr: false},
		{name: "/27", cidr: "192.168.1.0/27", wantIPs: 32, wantErr: false},
		{name: "/28", cidr: "192.168.1.0/28", wantIPs: 16, wantErr: false},
		{name: "/29", cidr: "192.168.1.0/29", wantIPs: 8, wantErr: false},
		{name: "/30", cidr: "192.168.1.0/30", wantIPs: 4, wantErr: false},
		{name: "invalid", cidr: "invalid", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIPs, err := CountIPs(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("CountIPs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && gotIPs != tt.wantIPs {
				t.Errorf("CountIPs() = %v, want %v", gotIPs, tt.wantIPs)
			}
		})
	}
}

func TestGetNetworkInfo(t *testing.T) {
	tests := []struct {
		name         string
		cidr         string
		wantNetwork  string
		wantBroadcast string
		wantMask     string
		wantTotalIPs int
		wantErr      bool
	}{
		{
			name:         "/24",
			cidr:         "192.168.1.0/24",
			wantNetwork:  "192.168.1.0",
			wantBroadcast: "192.168.1.255",
			wantMask:     "24",
			wantTotalIPs: 256,
			wantErr:      false,
		},
		{
			name:         "/16",
			cidr:         "192.168.0.0/16",
			wantNetwork:  "192.168.0.0",
			wantBroadcast: "192.168.255.255",
			wantMask:     "16",
			wantTotalIPs: 65536,
			wantErr:      false,
		},
		{
			name:         "/30",
			cidr:         "192.168.1.0/30",
			wantNetwork:  "192.168.1.0",
			wantBroadcast: "192.168.1.3",
			wantMask:     "30",
			wantTotalIPs: 4,
			wantErr:      false,
		},
		{
			name:    "invalid",
			cidr:    "invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			network, broadcast, mask, totalIPs, err := GetNetworkInfo(tt.cidr)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetNetworkInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if network != tt.wantNetwork {
					t.Errorf("GetNetworkInfo() network = %v, want %v", network, tt.wantNetwork)
				}
				if broadcast != tt.wantBroadcast {
					t.Errorf("GetNetworkInfo() broadcast = %v, want %v", broadcast, tt.wantBroadcast)
				}
				if mask != tt.wantMask {
					t.Errorf("GetNetworkInfo() mask = %v, want %v", mask, tt.wantMask)
				}
				if totalIPs != tt.wantTotalIPs {
					t.Errorf("GetNetworkInfo() totalIPs = %v, want %v", totalIPs, tt.wantTotalIPs)
				}
			}
		})
	}
}

func isValidIPv4(ip string) bool {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		// 简单验证，不要求完美
		for _, c := range part {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

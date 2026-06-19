package scanner

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/mdlayher/arp"
)

const (
	arpCacheTTL = 5 * time.Minute
)

type macEntry struct {
	mac       string
	timestamp time.Time
	ttl       time.Duration
}

type ARPScanner struct {
	cache sync.Map
}

func NewARPScanner() *ARPScanner {
	return &ARPScanner{
		cache: sync.Map{},
	}
}

func (s *ARPScanner) GetMAC(ctx context.Context, ip string) (string, error) {
	if mac, ok := s.getFromCache(ip); ok {
		return mac, nil
	}

	mac, err := s.sendARPRequest(ctx, ip)
	if err != nil {
		return "", err
	}

	s.addToCache(ip, mac)
	return mac, nil
}

func (s *ARPScanner) getFromCache(ip string) (string, bool) {
	if val, ok := s.cache.Load(ip); ok {
		entry := val.(*macEntry)
		if time.Since(entry.timestamp) < entry.ttl {
			return entry.mac, true
		}
		s.cache.Delete(ip)
	}
	return "", false
}

func (s *ARPScanner) addToCache(ip, mac string) {
	entry := &macEntry{
		mac:       mac,
		timestamp: time.Now(),
		ttl:       arpCacheTTL,
	}
	s.cache.Store(ip, entry)
}

func (s *ARPScanner) sendARPRequest(ctx context.Context, ip string) (string, error) {
	ipAddr, err := netip.ParseAddr(ip)
	if err != nil {
		return "", &net.AddrError{Err: "invalid IP address", Addr: ip}
	}

	ipBytes := ipAddr.As4()
	iface, err := getInterfaceForIP(net.IP(ipBytes[:]))
	if err != nil {
		return "", err
	}

	client, err := arp.Dial(iface)
	if err != nil {
		return "", err
	}
	defer client.Close()

	done := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		mac, err := client.Resolve(ipAddr)
		if err != nil {
			errChan <- err
			return
		}
		done <- formatMAC(mac.String())
	}()

	select {
	case <-ctx.Done():
		return "", ErrContextCancelled
	case err := <-errChan:
		return "", err
	case mac := <-done:
		return mac, nil
	}
}

func getInterfaceForIP(targetIP net.IP) (*net.Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok {
				if ipNet.Contains(targetIP) && !ipNet.IP.IsLoopback() {
					if ipNet.IP.To4() != nil {
						return &iface, nil
					}
				}
			}
		}
	}

	return nil, ErrNetworkUnreachable
}

func formatMAC(mac string) string {
	mac = mac
	if len(mac) >= 17 {
		return mac
	}
	return mac
}

func (s *ARPScanner) ClearCache() {
	s.cache = sync.Map{}
}

func (s *ARPScanner) CleanExpiredCache() {
	s.cache.Range(func(key, value interface{}) bool {
		ip := key.(string)
		entry := value.(*macEntry)
		if time.Since(entry.timestamp) >= entry.ttl {
			s.cache.Delete(ip)
		}
		return true
	})
}

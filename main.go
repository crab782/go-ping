package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"check-go-env/api"
	"check-go-env/api/handler"
	"check-go-env/config"
	"check-go-env/database"
	"check-go-env/repository"
	"check-go-env/scanner"
	"check-go-env/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	db, err := database.NewDatabase(cfg.DatabasePath)
	if err != nil {
		fmt.Printf("Failed to initialize database: %v\n", err)
		os.Exit(1)
	}

	if err := database.InitDatabase(db); err != nil {
		fmt.Printf("Failed to initialize database tables: %v\n", err)
		os.Exit(1)
	}

	deviceRepo := repository.NewDeviceRepository(db)
	userRepo := repository.NewUserRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)
	pingResultRepo := repository.NewPingResultRepository(db)
	scanHistoryRepo := repository.NewScanHistoryRepository(db)
	autoScanScheduleRepo := repository.NewAutoScanScheduleRepository(db)

	pingScanner := scanner.NewPingScanner(2*time.Second, 50)
	arpScanner := scanner.NewARPScanner()
	ouiLookup := scanner.NewOUILookup()
	if err := ouiLookup.LoadOUIDatabase(cfg.OUIFilePath); err != nil {
		fmt.Printf("Warning: Failed to load OUI database: %v\n", err)
	}

	compositeScanner := NewCompositeScanner(pingScanner, arpScanner)

	authService := service.NewAuthService(userRepo)
	deviceService := service.NewDeviceService(deviceRepo, pingResultRepo)
	exportService := service.NewExportService(deviceRepo)
	scanService := service.NewScanService(compositeScanner, deviceRepo, pingResultRepo, scanHistoryRepo, ouiLookup)
	scanScheduler := service.NewScanScheduler(scanService, autoScanScheduleRepo)
	settingsService := service.NewSettingsService(settingsRepo, scanScheduler)

	authHandler := handler.NewAuthHandler(authService)
	deviceHandler := handler.NewDeviceHandler(deviceService, exportService)
	scanHandler := handler.NewScanHandler(scanService)
	settingsHandler := handler.NewSettingsHandler(settingsService)
	scheduleHandler := handler.NewScheduleHandler(scanScheduler)

	router := api.NewRouter(authHandler, deviceHandler, scanHandler, settingsHandler, scheduleHandler, authService)

	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())

	router.Setup(engine)

	serverAddr := fmt.Sprintf(":%d", cfg.ServerPort)
	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("Starting server on %s\n", serverAddr)
		fmt.Printf("Database: %s\n", cfg.DatabasePath)
		fmt.Printf("Frontend URL: %s\n", cfg.FrontendURL)
		fmt.Println("Press Ctrl+C to stop")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Server shutdown error: %v\n", err)
	}

	scanScheduler.Stop()

	closeDB(db)

	fmt.Println("Server stopped")
}

func closeDB(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		return
	}
	sqlDB.Close()
}

type CompositeScanner struct {
	pingScanner *scanner.PingScanner
	arpScanner  *scanner.ARPScanner
}

func NewCompositeScanner(pingScanner *scanner.PingScanner, arpScanner *scanner.ARPScanner) *CompositeScanner {
	return &CompositeScanner{
		pingScanner: pingScanner,
		arpScanner:  arpScanner,
	}
}

func (s *CompositeScanner) Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error) {
	return s.pingScanner.Ping(ctx, ip, timeout)
}

func (s *CompositeScanner) PingBatch(ctx context.Context, ips []string, workers int, callback scanner.ProgressCallback) map[string]int {
	return s.pingScanner.PingBatch(ctx, ips, workers, callback)
}

func (s *CompositeScanner) GetMAC(ctx context.Context, ip string) (string, error) {
	return s.arpScanner.GetMAC(ctx, ip)
}

func (s *CompositeScanner) GetLocalNetwork() (string, error) {
	return getLocalNetwork()
}

func (s *CompositeScanner) ParseCIDR(cidr string) ([]string, error) {
	return parseCIDR(cidr)
}

func getLocalNetwork() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok {
				if ipNet.IP.To4() != nil && !ipNet.IP.IsLoopback() {
					ones, _ := ipNet.Mask.Size()
					return fmt.Sprintf("%s/%d", ipNet.IP.Mask(ipNet.Mask).String(), ones), nil
				}
			}
		}
	}

	return "", fmt.Errorf("no suitable network interface found")
}

func parseCIDR(cidr string) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	if ip.To4() == nil {
		return nil, fmt.Errorf("only IPv4 is supported")
	}

	var ips []string
	for ip := ip.Mask(ipNet.Mask); ipNet.Contains(ip); incrementIP(ip) {
		if !isNetworkAddress(ip, ipNet) && !isBroadcastAddress(ip, ipNet) {
			ips = append(ips, ip.String())
		}
	}

	return ips, nil
}

func incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func isNetworkAddress(ip net.IP, ipNet *net.IPNet) bool {
	networkIP := ipNet.IP.Mask(ipNet.Mask)
	return ip.Equal(networkIP)
}

func isBroadcastAddress(ip net.IP, ipNet *net.IPNet) bool {
	broadcastIP := getBroadcastAddress(ipNet)
	return ip.Equal(broadcastIP)
}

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

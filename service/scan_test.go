package service

import (
"context"
"testing"
"time"

"check-go-env/models"
"check-go-env/scanner"
"github.com/stretchr/testify/mock"
)

// MockScannerForTest 模拟 Scanner
type MockScannerForTest struct {
mock.Mock
}

func (m *MockScannerForTest) Ping(ctx context.Context, ip string, timeout time.Duration) (bool, int, error) {
args := m.Called(ctx, ip, timeout)
return args.Bool(0), args.Int(1), args.Error(2)
}

func (m *MockScannerForTest) PingBatch(ctx context.Context, ips []string, workers int, callback scanner.ProgressCallback) map[string]int {
args := m.Called(ctx, ips, workers)
if args.Get(0) != nil {
result := args.Get(0).(map[string]int)
// 调用回调
for i, ip := range ips {
if callback != nil {
callback(i+1, len(ips), 1, ip, 10)
}
}
return result
}
// 默认返回
result := make(map[string]int)
for i, ip := range ips {
result[ip] = 10
if callback != nil {
callback(i+1, len(ips), 1, ip, 10)
}
}
return result
}

func (m *MockScannerForTest) GetMAC(ctx context.Context, ip string) (string, error) {
args := m.Called(ctx, ip)
return args.String(0), args.Error(1)
}

func (m *MockScannerForTest) GetLocalNetwork() (string, error) {
args := m.Called()
return args.String(0), args.Error(1)
}

func (m *MockScannerForTest) ParseCIDR(cidr string) ([]string, error) {
args := m.Called(cidr)
if args.Get(0) != nil {
return args.Get(0).([]string), args.Error(1)
}
return nil, args.Error(1)
}

type MockPingResultRepository struct {
mock.Mock
}

func (m *MockPingResultRepository) Create(ctx context.Context, result *models.PingResult) error {
args := m.Called(ctx, result)
return args.Error(0)
}

func (m *MockPingResultRepository) ListByDevice(ctx context.Context, deviceID uint, limit int) ([]models.PingResult, error) {
args := m.Called(ctx, deviceID, limit)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).([]models.PingResult), args.Error(1)
}

func (m *MockPingResultRepository) DeleteOlderThan(ctx context.Context, t time.Time) error {
args := m.Called(ctx, t)
return args.Error(0)
}

func (m *MockPingResultRepository) DeleteByDeviceID(ctx context.Context, deviceID uint) error {
args := m.Called(ctx, deviceID)
return args.Error(0)
}

type MockScanHistoryRepository struct {
mock.Mock
}

func (m *MockScanHistoryRepository) Create(ctx context.Context, history *models.ScanHistory) error {
args := m.Called(ctx, history)
return args.Error(0)
}

func (m *MockScanHistoryRepository) Update(ctx context.Context, history *models.ScanHistory) error {
args := m.Called(ctx, history)
return args.Error(0)
}

func (m *MockScanHistoryRepository) List(ctx context.Context, page, size int) ([]models.ScanHistory, int64, error) {
args := m.Called(ctx, page, size)
if args.Get(0) == nil {
return nil, 0, args.Error(2)
}
return args.Get(0).([]models.ScanHistory), args.Get(1).(int64), args.Error(2)
}

func (m *MockScanHistoryRepository) GetLatest(ctx context.Context) (*models.ScanHistory, error) {
args := m.Called(ctx)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*models.ScanHistory), args.Error(1)
}

func TestScanService_Basic(t *testing.T) {
ctx := context.Background()

mockScanner := new(MockScannerForTest)
mockDeviceRepo := new(MockDeviceRepository)
mockPingResultRepo := new(MockPingResultRepository)
mockScanHistoryRepo := new(MockScanHistoryRepository)

mockScanner.On("ParseCIDR", "192.168.1.0/24").Return([]string{"192.168.1.1", "192.168.1.2"}, nil)
mockScanner.On("PingBatch", mock.Anything, mock.Anything, mock.Anything).Return(map[string]int{
"192.168.1.1": 10,
"192.168.1.2": 15,
})
mockScanner.On("GetMAC", mock.Anything, mock.Anything).Return("AA:BB:CC:DD:EE:FF", nil)

mockDeviceRepo.On("GetByIP", mock.Anything, mock.Anything).Return((*models.Device)(nil), nil)
mockDeviceRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
mockDeviceRepo.On("Update", mock.Anything, mock.Anything).Return(nil)
mockDeviceRepo.On("BatchUpdateOnline", mock.Anything, mock.Anything).Return(nil)

mockPingResultRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

mockScanHistoryRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
mockScanHistoryRepo.On("Update", mock.Anything, mock.Anything).Return(nil)

scanService := NewScanService(mockScanner, mockDeviceRepo, mockPingResultRepo, mockScanHistoryRepo)

opts := ScanOptions{
IPRange: "192.168.1.0/24",
Timeout: 2 * time.Second,
Workers: 10,
}

err := scanService.StartScan(ctx, opts)
if err != nil {
t.Errorf("StartScan failed: %v", err)
}

time.Sleep(200 * time.Millisecond)

status := scanService.GetScanStatus()
if status.Total == 0 {
t.Error("Expected total > 0")
}

mockScanner.AssertExpectations(t)
}

func TestScanService_GetScanStatus_Initial(t *testing.T) {
mockScanner := new(MockScannerForTest)
mockDeviceRepo := new(MockDeviceRepository)
mockPingResultRepo := new(MockPingResultRepository)
mockScanHistoryRepo := new(MockScanHistoryRepository)

scanService := NewScanService(mockScanner, mockDeviceRepo, mockPingResultRepo, mockScanHistoryRepo)

status := scanService.GetScanStatus()
if status.Running {
t.Error("Expected scan to be not running initially")
}
if status.Progress != 0.0 {
t.Errorf("Expected progress 0.0, got %f", status.Progress)
}
}

func TestScanService_GetScanHistory(t *testing.T) {
ctx := context.Background()

mockScanner := new(MockScannerForTest)
mockDeviceRepo := new(MockDeviceRepository)
mockPingResultRepo := new(MockPingResultRepository)

testHistories := []models.ScanHistory{
{ID: 1, IPRange: "192.168.1.0/24", Status: "completed", TotalIPs: 254, ScannedIPs: 254, FoundDevices: 10},
{ID: 2, IPRange: "192.168.0.0/24", Status: "completed", TotalIPs: 254, ScannedIPs: 254, FoundDevices: 5},
}

mockScanHistoryRepo := &MockScanHistoryRepository{}
mockScanHistoryRepo.On("List", mock.Anything, 1, 10).Return(testHistories, int64(len(testHistories)), nil)

scanService := NewScanService(mockScanner, mockDeviceRepo, mockPingResultRepo, mockScanHistoryRepo)

histories, total, err := scanService.GetScanHistory(ctx, 1, 10)
if err != nil {
t.Errorf("GetScanHistory failed: %v", err)
}

if total != 2 {
t.Errorf("Expected total 2, got %d", total)
}

if len(histories) != 2 {
t.Errorf("Expected 2 histories, got %d", len(histories))
}
}

func TestScanService_InvalidCIDR(t *testing.T) {
ctx := context.Background()

mockScanner := new(MockScannerForTest)
mockDeviceRepo := new(MockDeviceRepository)
mockPingResultRepo := new(MockPingResultRepository)
mockScanHistoryRepo := new(MockScanHistoryRepository)

mockScanner.On("ParseCIDR", "invalid").Return([]string(nil), scanner.ErrNetworkUnreachable)

scanService := NewScanService(mockScanner, mockDeviceRepo, mockPingResultRepo, mockScanHistoryRepo)

opts := ScanOptions{
IPRange: "invalid",
Timeout: 2 * time.Second,
Workers: 10,
}

err := scanService.StartScan(ctx, opts)
if err == nil {
t.Error("Expected error for invalid CIDR")
}
}

func TestScanService_EmptyIPRange(t *testing.T) {
ctx := context.Background()

mockScanner := new(MockScannerForTest)
mockDeviceRepo := new(MockDeviceRepository)
mockPingResultRepo := new(MockPingResultRepository)
mockScanHistoryRepo := new(MockScanHistoryRepository)

mockScanner.On("ParseCIDR", "192.168.1.0/24").Return([]string{}, nil)

scanService := NewScanService(mockScanner, mockDeviceRepo, mockPingResultRepo, mockScanHistoryRepo)

opts := ScanOptions{
IPRange: "192.168.1.0/24",
Timeout: 2 * time.Second,
Workers: 10,
}

err := scanService.StartScan(ctx, opts)
if err == nil {
t.Error("Expected error for empty IP range")
}
}

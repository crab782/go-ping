import { useState } from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Header } from '@/components/layout/Header';
import { LoginPage } from '@/components/auth/LoginPage';
import { StatsCard } from '@/components/StatsCard';
import { SettingsPanel } from '@/components/SettingsPanel';
import { ScanProgressBar } from '@/components/scan/ScanProgressBar';
import { DeviceCard } from '@/components/device/DeviceCard';
import { DeviceTable } from '@/components/device/DeviceTable';
import { DeviceDetailDialog } from '@/components/device/DeviceDetailDialog';
import { SearchBar } from '@/components/device/SearchBar';
import { FilterDropdown } from '@/components/device/FilterDropdown';
import { ToastContainer } from '@/components/ui/ToastContainer';
import { useAuth } from '@/hooks/useAuth';
import { useDevices } from '@/hooks/useDevices';
import { useDeviceFilter } from '@/hooks/useDeviceFilter';
import { useScanProgress } from '@/hooks/useScanProgress';
import { scanAPI } from '@/api/scan';
import { settingsAPI } from '@/api/settings';
import { deviceAPI } from '@/api/device';
import type { Device, Settings } from '@/types';

const queryClient = new QueryClient();

function MainPage() {
  const { isAuthenticated, loading } = useAuth();
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [selectedDevice, setSelectedDevice] = useState<Device | null>(null);
  const [settings, setSettings] = useState<Settings>({
    id: '1',
    enable_auto_scan: false,
    auto_scan_cron: '',
    scan_interval: 30,
    ip_range: '192.168.1.0/24',
    ping_timeout: 1000,
    workers: 10,
    created_at: '',
    updated_at: '',
  });

  const { progress, isScanning } = useScanProgress(1000);
  const { devices } = useDevices({});
  const { filters, filteredDevices, updateFilters } = useDeviceFilter(devices);

  const handleStartScan = async () => {
    try {
      await scanAPI.start({});
    } catch (error) {
      console.error('启动扫描失败:', error);
    }
  };

  const handleRefresh = () => {
    window.location.reload();
  };

  const handleSettingsSave = async (newSettings: Settings) => {
    try {
      await settingsAPI.update(newSettings);
      setSettings(newSettings);
    } catch (error) {
      console.error('保存设置失败:', error);
    }
  };

  const handleDeviceSave = async (deviceData: Partial<Device>) => {
    if (!selectedDevice) return;
    try {
      await deviceAPI.update(selectedDevice.id, deviceData);
    } catch (error) {
      console.error('更新设备失败:', error);
    }
  };

  const onlineCount = devices.filter((d) => d.is_online).length;
  const offlineCount = devices.filter((d) => !d.is_online).length;

  return (
    <div className="min-h-screen bg-background">
      <Header
        onRefresh={handleRefresh}
        onSettings={() => setSettingsOpen(true)}
        onStartScan={handleStartScan}
        isScanning={isScanning}
      />

      <main className="container mx-auto p-4 space-y-4">
        {/* 进度条 */}
        {isScanning && <ScanProgressBar progress={progress} />}

        {/* 统计卡片 */}
        <StatsCard
          online={onlineCount}
          offline={offlineCount}
          total={devices.length}
          isScanning={isScanning}
          progress={progress?.progress}
        />

        {/* 搜索和筛选 */}
        <div className="flex gap-4 items-center">
          <SearchBar
            value={filters.search ?? ''}
            onChange={(value) => updateFilters({ search: value })}
            onClear={() => updateFilters({ search: '' })}
          />
          <FilterDropdown
            value={filters.online}
            onChange={(value) => updateFilters({ online: value })}
          />
        </div>

        {/* 设备列表 - 移动端显示卡片，桌面端显示表格 */}
        <div className="hidden md:block">
          <DeviceTable
            devices={filteredDevices}
            onDeviceClick={(device) => setSelectedDevice(device)}
          />
        </div>
        <div className="md:hidden">
          {filteredDevices.map((device) => (
            <DeviceCard
              key={device.id}
              device={device}
              onClick={() => setSelectedDevice(device)}
            />
          ))}
        </div>
      </main>

      {/* 设置面板 */}
      <SettingsPanel
        open={settingsOpen}
        onOpenChange={setSettingsOpen}
        settings={settings}
        onSave={handleSettingsSave}
      />

      {/* 设备详情弹窗 */}
      <DeviceDetailDialog
        device={selectedDevice}
        open={!!selectedDevice}
        onOpenChange={(open) => !open && setSelectedDevice(null)}
        onSave={handleDeviceSave}
      />

      <ToastContainer />
    </div>
  );
}

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, loading } = useAuth();

  if (loading) {
    return <div>加载中...</div>;
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" />;
  }

  return <>{children}</>;
}

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <ProtectedRoute>
              <MainPage />
            </ProtectedRoute>
          }
        />
      </Routes>
    </QueryClientProvider>
  );
}

export default App;

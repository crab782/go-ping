import { Card, CardContent } from '@/components/ui/card';
import type { Device } from '@/types';
import { formatDate } from '@/lib/utils';
import { Wifi, WifiOff } from 'lucide-react';

interface DeviceCardProps {
  device: Device;
  onClick?: () => void;
}

export function DeviceCard({ device, onClick }: DeviceCardProps) {
  return (
    <Card className="mb-3 cursor-pointer hover:shadow-md transition-shadow" onClick={onClick}>
      <CardContent className="p-4">
        <div className="flex items-start justify-between mb-3">
          <div className="flex items-center gap-2">
            {device.is_online ? (
              <Wifi className="h-5 w-5 text-green-500" />
            ) : (
              <WifiOff className="h-5 w-5 text-gray-400" />
            )}
            <h3 className="font-semibold">{device.ip}</h3>
          </div>
          <span className={`text-xs px-2 py-1 rounded ${
            device.is_online ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'
          }`}>
            {device.is_online ? '在线' : '离线'}
          </span>
        </div>
        
        <div className="space-y-1 text-sm">
          <div className="flex justify-between">
            <span className="text-muted-foreground">MAC:</span>
            <span className="font-mono">{device.mac}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-muted-foreground">厂商:</span>
            <span>{device.vendor}</span>
          </div>
          {device.hostname && (
            <div className="flex justify-between">
              <span className="text-muted-foreground">主机:</span>
              <span>{device.hostname}</span>
            </div>
          )}
          <div className="flex justify-between">
            <span className="text-muted-foreground">最近:</span>
            <span>{formatDate(device.last_seen)}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

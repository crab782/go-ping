import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import type { Device } from '@/types';
import { formatDate } from '@/lib/utils';
import { Wifi, WifiOff } from 'lucide-react';

interface DeviceDetailDialogProps {
  device: Device | null;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSave: (device: Partial<Device>) => void;
}

export function DeviceDetailDialog({ device, open, onOpenChange, onSave }: DeviceDetailDialogProps) {
  if (!device) return null;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl">
        <DialogHeader>
          <DialogTitle>设备详情</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 py-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <Label>IP 地址</Label>
              <div className="flex items-center gap-2 mt-1">
                {device.is_online ? (
                  <Wifi className="h-4 w-4 text-green-500" />
                ) : (
                  <WifiOff className="h-4 w-4 text-gray-400" />
                )}
                <span className="font-mono">{device.ip}</span>
              </div>
            </div>
            <div>
              <Label>MAC 地址</Label>
              <div className="font-mono mt-1">{device.mac}</div>
            </div>
            <div>
              <Label>厂商</Label>
              <div className="mt-1">{device.vendor}</div>
            </div>
            <div>
              <Label>主机名</Label>
              <div className="mt-1">{device.hostname || '-'}</div>
            </div>
            <div>
              <Label>首次发现</Label>
              <div className="mt-1">{formatDate(device.first_seen)}</div>
            </div>
            <div>
              <Label>最近在线</Label>
              <div className="mt-1">{formatDate(device.last_seen)}</div>
            </div>
            <div>
              <Label>备注</Label>
              <Input
                defaultValue={device.notes}
                placeholder="添加备注..."
                onBlur={(e) => onSave({ notes: e.target.value })}
              />
            </div>
            <div className="flex items-center justify-between">
              <Label>收藏</Label>
              <Switch
                checked={device.is_favorite}
                onCheckedChange={(checked) => onSave({ is_favorite: checked })}
              />
            </div>
          </div>
        </div>
        <div className="flex justify-end">
          <Button onClick={() => onOpenChange(false)}>关闭</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import type { Device } from '@/types';
import { formatDate } from '@/lib/utils';
import { Wifi, WifiOff } from 'lucide-react';

interface DeviceTableProps {
  devices: Device[];
  onDeviceClick?: (device: Device) => void;
}

export function DeviceTable({ devices, onDeviceClick }: DeviceTableProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>状态</TableHead>
          <TableHead>IP 地址</TableHead>
          <TableHead>MAC 地址</TableHead>
          <TableHead>厂商</TableHead>
          <TableHead>主机名</TableHead>
          <TableHead>首次发现</TableHead>
          <TableHead>最近在线</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {devices.map((device) => (
          <TableRow
            key={device.id}
            className={`${device.is_online ? 'bg-green-50' : 'bg-gray-50'} cursor-pointer hover:bg-blue-50`}
            onClick={() => onDeviceClick?.(device)}
          >
            <TableCell>
              {device.is_online ? (
                <Wifi className="h-4 w-4 text-green-500" />
              ) : (
                <WifiOff className="h-4 w-4 text-gray-400" />
              )}
            </TableCell>
            <TableCell className="font-medium">{device.ip}</TableCell>
            <TableCell className="font-mono">{device.mac}</TableCell>
            <TableCell>{device.vendor}</TableCell>
            <TableCell>{device.hostname || '-'}</TableCell>
            <TableCell>{formatDate(device.first_seen)}</TableCell>
            <TableCell>{formatDate(device.last_seen)}</TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

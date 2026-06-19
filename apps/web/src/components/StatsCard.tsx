import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Wifi, WifiOff, History, Loader2 } from 'lucide-react';
import { Progress } from '@/components/ui/progress';

interface StatsCardProps {
  online: number;
  offline: number;
  total: number;
  isScanning?: boolean;
  progress?: number;
}

export function StatsCard({ online, offline, total, isScanning, progress }: StatsCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>实时统计</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-3 gap-4">
          <div className="flex flex-col items-center p-4 bg-green-50 rounded-lg">
            <Wifi className="h-6 w-6 text-green-500 mb-2" />
            <span className="text-2xl font-bold text-green-600">{online}</span>
            <span className="text-sm text-muted-foreground">在线</span>
          </div>
          
          <div className="flex flex-col items-center p-4 bg-gray-50 rounded-lg">
            <WifiOff className="h-6 w-6 text-gray-400 mb-2" />
            <span className="text-2xl font-bold text-gray-600">{offline}</span>
            <span className="text-sm text-muted-foreground">离线</span>
          </div>
          
          <div className="flex flex-col items-center p-4 bg-blue-50 rounded-lg">
            <History className="h-6 w-6 text-blue-500 mb-2" />
            <span className="text-2xl font-bold text-blue-600">{total}</span>
            <span className="text-sm text-muted-foreground">历史</span>
          </div>
        </div>
        
        {isScanning && progress !== undefined && (
          <div className="mt-4 space-y-2">
            <div className="flex items-center gap-2">
              <Loader2 className="h-4 w-4 animate-spin" />
              <span className="text-sm text-muted-foreground">
                扫描进度：{(progress * 100).toFixed(0)}%
              </span>
            </div>
            <Progress value={progress * 100} className="w-full" />
          </div>
        )}
      </CardContent>
    </Card>
  );
}

import { Progress } from '@/components/ui/progress';
import { Loader2 } from 'lucide-react';
import type { ScanProgress } from '@/types';

interface ScanProgressBarProps {
  progress: ScanProgress | null;
}

export function ScanProgressBar({ progress }: ScanProgressBarProps) {
  if (!progress?.is_running) return null;

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-sm">
        <div className="flex items-center gap-2">
          <Loader2 className="h-4 w-4 animate-spin" />
          <span>扫描中...</span>
        </div>
        <span className="text-muted-foreground">
          {progress.scanned_ips} / {progress.total_ips}
        </span>
      </div>
      <Progress value={progress.progress * 100} className="w-full" />
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span>当前 IP: {progress.current_ip}</span>
        <span>已发现：{progress.found_devices}</span>
      </div>
    </div>
  );
}

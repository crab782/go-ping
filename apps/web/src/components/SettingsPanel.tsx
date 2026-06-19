import { useState } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import type { Settings } from '@/types';
import { toast } from '@/hooks/use-toast';

interface SettingsPanelProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  settings: Settings;
  onSave: (settings: Settings) => void;
}

export function SettingsPanel({ open, onOpenChange, settings, onSave }: SettingsPanelProps) {
  const [form, setForm] = useState<Settings>(settings);

  const handleSave = () => {
    onSave(form);
    onOpenChange(false);
    toast({
      variant: 'success' as any,
      title: '保存成功',
      description: '设置已更新',
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>扫描设置</DialogTitle>
        </DialogHeader>
        
        <div className="space-y-4 py-4">
          <div className="flex items-center justify-between">
            <Label>自动扫描</Label>
            <Switch
              checked={form.enable_auto_scan ?? false}
              onCheckedChange={(checked) => setForm({ ...form, enable_auto_scan: checked })}
            />
          </div>
          
          {form.enable_auto_scan && (
            <div className="space-y-2">
              <Label>Cron 表达式</Label>
              <Input
                value={form.auto_scan_cron || ''}
                onChange={(e) => setForm({ ...form, auto_scan_cron: e.target.value })}
                placeholder="0 */30 * * * *"
              />
              <p className="text-xs text-muted-foreground">
                示例：0 */30 * * * * 表示每 30 分钟
              </p>
            </div>
          )}
          
          <div className="space-y-2">
            <Label>扫描间隔（秒）</Label>
            <Input
              type="number"
              value={form.scan_interval}
              onChange={(e) => setForm({ ...form, scan_interval: parseInt(e.target.value) })}
            />
          </div>
          
          <div className="space-y-2">
            <Label>IP 范围</Label>
            <Input
              value={form.ip_range}
              onChange={(e) => setForm({ ...form, ip_range: e.target.value })}
              placeholder="192.168.1.0/24"
            />
          </div>
          
          <div className="space-y-2">
            <Label>Ping 超时（毫秒）</Label>
            <Input
              type="number"
              value={form.ping_timeout ?? 1000}
              onChange={(e) => setForm({ ...form, ping_timeout: parseInt(e.target.value) })}
            />
          </div>
          
          <div className="space-y-2">
            <Label>并发数</Label>
            <Input
              type="number"
              value={form.workers ?? 10}
              onChange={(e) => setForm({ ...form, workers: parseInt(e.target.value) })}
            />
          </div>
        </div>
        
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={handleSave}>
            保存
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}

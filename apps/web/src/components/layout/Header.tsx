import { Button } from '@/components/ui/button';
import { RefreshCw, Settings, Wifi, Play, User } from 'lucide-react';
import { useAuth } from '@/hooks/useAuth';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

interface HeaderProps {
  onRefresh: () => void;
  onSettings: () => void;
  onStartScan: () => void;
  isScanning?: boolean;
}

export function Header({ onRefresh, onSettings, onStartScan, isScanning }: HeaderProps) {
  const { user, logout } = useAuth();

  return (
    <header className="sticky top-0 z-50 w-full border-b bg-background/95 backdrop-blur">
      <div className="flex h-14 items-center justify-between px-4">
        <div className="flex items-center gap-2">
          <Wifi className="h-6 w-6" />
          <h1 className="text-lg font-semibold">WiFi 设备检测</h1>
        </div>
        
        <div className="flex items-center gap-2">
          {isScanning && (
            <span className="text-sm text-muted-foreground">
              扫描中...
            </span>
          )}
          
          <Button variant="outline" size="sm" onClick={onStartScan} disabled={isScanning}>
            <Play className="h-4 w-4 mr-2" />
            开始扫描
          </Button>
          
          <Button variant="outline" size="icon" onClick={onRefresh}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          
          <Button variant="outline" size="icon" onClick={onSettings}>
            <Settings className="h-4 w-4" />
          </Button>
          
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="icon">
                <User className="h-5 w-5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuLabel>
                <div className="flex flex-col space-y-1">
                  <p className="text-sm font-medium">{user?.username}</p>
                  <p className="text-xs text-muted-foreground">{user?.role}</p>
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={logout}>登出</DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  );
}

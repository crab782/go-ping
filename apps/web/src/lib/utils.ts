import { type ClassValue, clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';
import { format, formatDistanceToNow, parseISO } from 'date-fns';
import { zhCN } from 'date-fns/locale';

/**
 * 合并 Tailwind CSS 类名
 */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

/**
 * 格式化 MAC 地址（转换为大写并用冒号分隔）
 */
export function formatMAC(mac: string): string {
  if (!mac) return '';
  return mac
    .replace(/[^a-fA-F0-9]/g, '')
    .toUpperCase()
    .match(/.{1,2}/g)
    ?.join(':') || mac;
}

/**
 * 格式化日期
 */
export function formatDate(date: string | Date, formatStr = 'yyyy-MM-dd HH:mm:ss'): string {
  try {
    const dateObj = typeof date === 'string' ? parseISO(date) : date;
    return format(dateObj, formatStr, { locale: zhCN });
  } catch (error) {
    return '';
  }
}

/**
 * 格式化相对时间（如：5 分钟前）
 */
export function formatRelativeTime(date: string | Date): string {
  try {
    const dateObj = typeof date === 'string' ? parseISO(date) : date;
    return formatDistanceToNow(dateObj, { addSuffix: true, locale: zhCN });
  } catch (error) {
    return '';
  }
}

/**
 * 计算 IP 地址范围
 */
export function calculateNetworkRange(ip: string, cidr: number): { start: string; end: string; count: number } {
  const ipParts = ip.split('.').map(Number);
  const ipInt =
    (ipParts[0] << 24) + (ipParts[1] << 16) + (ipParts[2] << 8) + ipParts[3];
  const mask = ~((1 << (32 - cidr)) - 1);
  const network = ipInt & mask;
  const broadcast = network | ((1 << (32 - cidr)) - 1);

  const toIpString = (int: number) => {
    return [
      (int >>> 24) & 0xff,
      (int >>> 16) & 0xff,
      (int >>> 8) & 0xff,
      int & 0xff,
    ].join('.');
  };

  return {
    start: toIpString(network + 1),
    end: toIpString(broadcast - 1),
    count: broadcast - network - 1,
  };
}

/**
 * 根据延迟获取颜色
 */
export function getLatencyColor(latency: number | undefined): string {
  if (latency === undefined) return 'text-muted-foreground';
  if (latency < 50) return 'text-green-500';
  if (latency < 100) return 'text-yellow-500';
  if (latency < 200) return 'text-orange-500';
  return 'text-red-500';
}

/**
 * 格式化延迟
 */
export function formatLatency(latency: number | undefined): string {
  if (latency === undefined) return '-';
  return `${latency.toFixed(1)}ms`;
}

/**
 * 验证 IP 地址
 */
export function isValidIP(ip: string): boolean {
  const ipRegex = /^(\d{1,3}\.){3}\d{1,3}$/;
  if (!ipRegex.test(ip)) return false;
  return ip.split('.').every(part => {
    const num = parseInt(part, 10);
    return num >= 0 && num <= 255;
  });
}

/**
 * 验证 CIDR
 */
export function isValidCIDR(cidr: string): boolean {
  const [ip, prefix] = cidr.split('/');
  if (!ip || !prefix) return false;
  const prefixNum = parseInt(prefix, 10);
  return isValidIP(ip) && prefixNum >= 0 && prefixNum <= 32;
}

/**
 * 生成 UUID
 */
export function generateUUID(): string {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

/**
 * 格式化 IP 地址
 * 当前为简单实现，可直接返回 IP 字符串
 * 未来可扩展为添加前导零、验证等
 */
export function formatIP(ip: string): string {
  return ip;
}

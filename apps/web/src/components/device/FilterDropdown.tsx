import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

interface FilterDropdownProps {
  value?: boolean;
  onChange: (value?: boolean) => void;
}

export function FilterDropdown({ value, onChange }: FilterDropdownProps) {
  return (
    <Select
      value={value === undefined ? 'all' : value ? 'online' : 'offline'}
      onValueChange={(val) => {
        if (val === 'all') onChange(undefined);
        else onChange(val === 'online');
      }}
    >
      <SelectTrigger className="w-[150px]">
        <SelectValue placeholder="状态筛选" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="all">全部</SelectItem>
        <SelectItem value="online">在线</SelectItem>
        <SelectItem value="offline">离线</SelectItem>
      </SelectContent>
    </Select>
  );
}

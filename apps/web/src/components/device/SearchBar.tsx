import { SearchInput } from '@/components/ui/search-input';

interface SearchBarProps {
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
}

export function SearchBar({ value, onChange, onClear }: SearchBarProps) {
  return (
    <div className="w-full max-w-sm">
      <SearchInput
        placeholder="搜索 IP、MAC、厂商..."
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onClear={onClear}
      />
    </div>
  );
}

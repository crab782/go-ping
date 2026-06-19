import * as React from 'react';
import { X } from 'lucide-react';
import { Button } from './button';
import { Input } from './input';
import { cn } from '@/lib/utils';

export interface SearchInputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  onClear?: () => void;
  showClearButton?: boolean;
}

export const SearchInput = React.forwardRef<HTMLInputElement, SearchInputProps>(
  ({ className, type, onClear, showClearButton = true, ...props }, ref) => {
    const hasValue = props.value !== '' && props.value !== undefined && props.value !== null;

    return (
      <div className="relative">
        <Input
          type={type}
          className={cn('pr-10', className)}
          ref={ref}
          {...props}
        />
        {showClearButton && hasValue && onClear && (
          <Button
            variant="ghost"
            size="icon"
            className="absolute right-0 top-0 h-full px-3 hover:bg-transparent"
            onClick={onClear}
            type="button"
          >
            <X className="h-4 w-4 text-muted-foreground" />
            <span className="sr-only">清除</span>
          </Button>
        )}
      </div>
    );
  }
);

SearchInput.displayName = 'SearchInput';

import { X } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

export function SortedBySize({ onClear }: { readonly onClear: () => void }) {
  return (
    <Button
      self="flex-start"
      px="$3"
      iconAfter={X}
      aria-label="Largest first. Show the newest first again"
      onPress={onClear}
    >
      Largest first
    </Button>
  );
}

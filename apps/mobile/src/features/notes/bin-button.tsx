import { Trash2 } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

type BinButtonProps = {
  readonly label: string;
  readonly busy?: boolean;
  readonly onPress: () => void;
};

export function BinButton({ label, busy = false, onPress }: BinButtonProps) {
  return (
    <Button
      look="ghost"
      width={44}
      p={0}
      aria-label={label}
      busy={busy}
      icon={Trash2}
      onPress={onPress}
    />
  );
}

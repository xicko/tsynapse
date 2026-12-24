import type { ArrowUp } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

type SquareButtonProps = {
  readonly label: string;
  readonly icon: typeof ArrowUp;
  readonly busy: boolean;
  readonly disabled?: boolean;
  readonly primary?: boolean;
  readonly onPress: () => void;
};

export function SquareButton({
  label,
  icon: Icon,
  busy,
  disabled = false,
  primary = false,
  onPress,
}: SquareButtonProps) {
  const off = busy || disabled;
  return (
    <Button
      aria-label={label}
      width={44}
      p={0}
      look={primary ? 'primary' : 'secondary'}
      icon={<Icon size={20} />}
      disabled={off}
      busy={busy}
      opacity={disabled ? 0.4 : 1}
      onPress={onPress}
    />
  );
}

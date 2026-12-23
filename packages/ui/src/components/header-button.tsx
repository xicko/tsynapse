import type { X } from '@tamagui/lucide-icons';
import { Button } from './button';

type HeaderButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: () => void;
  readonly disabled?: boolean;
};

export function HeaderButton({ label, icon, onPress, disabled = false }: HeaderButtonProps) {
  return (
    <Button
      aria-label={label}
      aspectRatio={1}
      icon={icon}
      self="center"
      justify="center"
      items="center"
      m="$3"
      p={0}
      disabled={disabled}
      onPress={onPress}
    />
  );
}

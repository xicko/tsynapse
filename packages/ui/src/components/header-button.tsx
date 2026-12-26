import type { X } from '@tamagui/lucide-icons';
import type { GestureResponderEvent } from 'react-native';

import { Button } from './button';

type HeaderButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: (event: GestureResponderEvent) => void;
  readonly disabled?: boolean;
  readonly opensMenu?: boolean;
};

export function HeaderButton({
  label,
  icon,
  onPress,
  disabled = false,
  opensMenu = false,
}: HeaderButtonProps) {
  return (
    <Button
      aria-label={label}
      {...(opensMenu ? { 'aria-haspopup': 'menu' as const } : {})}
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

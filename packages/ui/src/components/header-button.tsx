import type { X } from '@tamagui/lucide-icons';
import type { GestureResponderEvent } from 'react-native';

import { IconButton } from './icon-button';

type HeaderButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: (event: GestureResponderEvent) => void;
  readonly disabled?: boolean;
  readonly opensMenu?: boolean;
};

export function HeaderButton({ opensMenu = false, ...button }: HeaderButtonProps) {
  return (
    <IconButton
      {...(opensMenu ? { 'aria-haspopup': 'menu' as const } : {})}
      look="secondary"
      self="center"
      m="$3"
      {...button}
    />
  );
}

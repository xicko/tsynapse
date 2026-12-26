import type { X } from '@tamagui/lucide-icons';

import { IconButton } from './icon-button';

type HeaderButtonProps = {
  readonly label: string;
  readonly icon: typeof X;
  readonly onPress: (event: GestureResponderEvent) => void;
  readonly disabled?: boolean;
  readonly opensMenu?: boolean;
};

export function HeaderButton(props: HeaderButtonProps) {
  return <IconButton look="secondary" self="center" m="$3" {...props} />;
}

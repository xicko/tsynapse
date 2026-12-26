import { ChevronDown, type X } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';

import { Button, type ButtonProps } from '../components/button';
import { menuTrigger } from '../menu/menu-trigger';
import type { MenuItem } from '../menu/open-menu';
import { showMenu } from '../menu/show-menu';

import { Joined } from './shown/joined';

type SplitButtonProps = Pick<ButtonProps, 'busy' | 'disabled'> & {
  readonly children: string;
  readonly look?: 'primary' | 'secondary';
  readonly icon?: typeof X;
  readonly more: string;
  readonly items: readonly MenuItem[];
  readonly onPress: () => void;
};

export function SplitButton({
  children,
  look = 'secondary',
  more,
  items,
  busy = false,
  disabled = false,
  icon,
  onPress,
}: SplitButtonProps) {
  const off = busy || disabled;
  return (
    <Joined label={children} self="flex-start" shrink={1}>
      <Button
        {...(Platform.OS === 'web' || off ? {} : menuTrigger(more, items))}
        look={look}
        shrink={1}
        height="$8"
        busy={busy}
        disabled={disabled}
        icon={icon}
        onPress={onPress}
      >
        {children}
      </Button>
      <Button
        look={look}
        shrink={0}
        width="$8"
        height="$8"
        p="$0"
        aria-label={more}
        aria-haspopup="menu"
        disabled={off || items.length === 0}
        icon={ChevronDown}
        onPress={(pressed) => showMenu(more, items, pressed)}
      />
    </Joined>
  );
}

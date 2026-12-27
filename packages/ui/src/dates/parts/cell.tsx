import { t } from '@lingui/core/macro';
import { Platform } from 'react-native';
import { styled, View } from 'tamagui';

import { reachable } from '../../components/pressable';
import { Text } from '../../components/text';
import { faded } from '../../theme/faded';
import { focusRing } from '../../theme/focus-ring';
import { oneLineOrTwo } from '../../theme/letters';

const CellFrame = styled(View, {
  tag: 'button',
  flex: 1,
  minW: 0,
  minH: '$8',
  p: 0,
  items: 'center',
  justify: 'center',
  borderWidth: '$line.hairline',
  borderColor: 'transparent',
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
  variants: {
    marked: { true: { borderColor: '$borderStrong' } },
    chosen: {
      true: { bg: '$accent', hoverStyle: { bg: '$accent' }, pressStyle: { bg: '$accent' } },
    },
  } as const,
});

type CellProps = {
  readonly text: string;
  readonly said: string;
  readonly role: 'button' | 'radio';
  readonly chosen: boolean;
  readonly marked?: boolean;
  readonly inSpan?: boolean;
  readonly disabled?: boolean;
  readonly inTabOrder: boolean;
  readonly onReach?: (() => void) | undefined;
  readonly onPress: () => void;
};

const isBrowser = Platform.OS === 'web';
const linesOf = (text: string) => (text.includes(' ') ? oneLineOrTwo() : 1);

function saidOf({ role, said, chosen }: Pick<CellProps, 'role' | 'said' | 'chosen'>) {
  if (role === 'radio') return { 'aria-label': said, 'aria-checked': chosen };
  if (!isBrowser) return { 'aria-label': said, 'aria-selected': chosen };
  return { 'aria-label': chosen ? t`${said}, chosen` : said };
}

export function Cell({
  text,
  said,
  role,
  chosen,
  marked = false,
  inSpan = false,
  disabled = false,
  inTabOrder,
  onReach,
  onPress,
}: CellProps) {
  return (
    <CellFrame
      {...reachable}
      {...saidOf({ role, said, chosen })}
      role={role}
      aria-disabled={disabled}
      tabIndex={inTabOrder ? 0 : -1}
      chosen={chosen}
      marked={marked}
      disabled={disabled}
      opacity={disabled ? faded.off : 1}
      pointerEvents={disabled ? 'none' : 'auto'}
      onPress={disabled ? undefined : onPress}
      {...(isBrowser && onReach ? { onMouseEnter: onReach } : {})}
    >
      <Text
        fontSize="$3"
        fontWeight={chosen || marked ? '600' : '400'}
        color={chosen ? '$onAccent' : inSpan ? '$accentText' : '$color'}
        text="center"
        numberOfLines={linesOf(text)}
      >
        {text}
      </Text>
    </CellFrame>
  );
}

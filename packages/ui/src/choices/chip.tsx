import { t } from '@lingui/core/macro';
import { X } from '@tamagui/lucide-icons';
import type { ReactElement } from 'react';
import { styled, View } from 'tamagui';

import { orNoName } from '../components/name-parts';
import { offLook, reachable } from '../components/pressable';
import { RingOver } from '../components/ring-over';
import { Text } from '../components/text';
import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';

const ChipTarget = styled(View, {
  tag: 'button',
  justify: 'center',
  maxW: '100%',
  minH: '$8',
  minW: '$8',
  p: 0,
  borderWidth: 0,
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { opacity: faded.hovered },
  pressStyle: { opacity: faded.pressed },
  focusVisibleStyle: focusRing,
  rounded: '$4',
});

const ChipFace = styled(View, {
  flexDirection: 'row',
  items: 'center',
  justify: 'center',
  gap: '$1.5',
  maxW: '100%',
  minH: '$7',
  px: '$3',
  py: '$1.5',
  borderWidth: '$line.hairline',
  borderColor: '$borderButton',
  rounded: '$4',
  bg: '$surface',
  variants: {
    chosen: {
      true: {
        borderColor: '$accentText',
        bg: '$accentSurface',
      },
    },
  } as const,
});

type ChipProps = {
  readonly label: string;
  readonly name?: string;
  readonly icon?: ReactElement;
  readonly busy?: boolean;
  readonly disabled?: boolean;
} & (
  | { readonly chosen: boolean; readonly onChange: (chosen: boolean) => void }
  | { readonly onRemove: () => void }
);

function roleOf(chip: ChipProps, shown: string) {
  if ('onRemove' in chip) {
    const { name = t`Remove ${shown}`, onRemove } = chip;
    return { role: 'button', 'aria-label': name, onPress: onRemove } as const;
  }
  const { name = shown, chosen, onChange } = chip;
  return {
    role: 'checkbox',
    'aria-label': name,
    'aria-checked': chosen,
    onPress: () => onChange(!chosen),
  } as const;
}

export function Chip(chip: ChipProps) {
  const { label, icon, busy = false, disabled = false } = chip;
  const shown = orNoName(label);
  const { onPress, ...role } = roleOf(chip, shown);
  const isRemovable = 'onRemove' in chip;
  const chosen = 'chosen' in chip && chip.chosen;
  const off = disabled || (busy && isRemovable);
  return (
    <ChipTarget
      {...reachable}
      {...role}
      aria-disabled={off}
      aria-busy={busy}
      disabled={disabled}
      {...offLook(disabled)}
      onPress={off ? undefined : onPress}
    >
      <ChipFace chosen={chosen}>
        <RingOver busy={busy}>
          {icon ? <View shrink={0}>{icon}</View> : null}
          <Text
            shrink={1}
            minW={0}
            fontSize="$2"
            fontWeight="500"
            select="none"
            numberOfLines={1}
            color={chosen ? '$accentText' : '$color'}
          >
            {shown}
          </Text>
          {isRemovable ? (
            <View shrink={0}>
              <X size="$icon.small" color="$textMuted" />
            </View>
          ) : null}
        </RingOver>
      </ChipFace>
    </ChipTarget>
  );
}

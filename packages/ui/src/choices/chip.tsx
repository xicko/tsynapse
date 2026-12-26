import { X } from '@tamagui/lucide-icons';
import type { ReactElement } from 'react';
import { styled, Text, View } from 'tamagui';

import { isBlank, noName } from '../components/name-parts';
import { focusRing, reachable, unavailable } from '../components/pressable';
import { RingOver } from '../components/ring-over';

const ChipTarget = styled(View, {
  tag: 'button',
  group: true,
  justify: 'center',
  maxW: '100%',
  minH: '$8',
  p: 0,
  borderWidth: 0,
  bg: 'transparent',
  cursor: 'pointer',
  outlineWidth: 0,
});

const ChipFace = styled(View, {
  flexDirection: 'row',
  items: 'center',
  gap: '$1.5',
  maxW: '100%',
  minH: 36,
  px: '$3',
  py: '$1.5',
  borderWidth: 1,
  borderColor: '$borderButton',
  rounded: '$4',
  bg: '$surface',
  '$group-hover': { bg: '$surfaceHover' },
  '$group-press': { bg: '$surfacePress' },
  '$group-focusVisible': focusRing,
  variants: {
    chosen: {
      true: {
        borderColor: '$accentText',
        bg: '$accentSurface',
        '$group-hover': { bg: '$accentSurface' },
        '$group-press': { bg: '$accentSurface' },
      },
    },
  } as const,
});

type ChipProps = {
  readonly label: string;
  readonly icon?: ReactElement;
  readonly busy?: boolean;
  readonly disabled?: boolean;
} & (
  | { readonly chosen: boolean; readonly onChange: (chosen: boolean) => void }
  | { readonly onRemove: () => void }
);

function roleOf(chip: ChipProps, name: string) {
  if ('onRemove' in chip) {
    return { role: 'button', 'aria-label': `Remove ${name}`, onPress: chip.onRemove } as const;
  }
  const { chosen, onChange } = chip;
  return {
    role: 'checkbox',
    'aria-label': name,
    'aria-checked': chosen,
    onPress: () => onChange(!chosen),
  } as const;
}

export function Chip(chip: ChipProps) {
  const { label, icon, busy = false, disabled = false } = chip;
  const name = isBlank(label) ? noName : label;
  const { onPress, ...role } = roleOf(chip, name);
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
      opacity={disabled ? unavailable : 1}
      onPress={off ? undefined : onPress}
    >
      <ChipFace chosen={chosen}>
        <RingOver busy={busy}>
          {icon}
          <Text
            shrink={1}
            fontSize="$2"
            fontWeight="500"
            select="none"
            numberOfLines={1}
            color={chosen ? '$accentText' : '$color'}
          >
            {name}
          </Text>
          {isRemovable ? <X size={16} color="$textMuted" /> : null}
        </RingOver>
      </ChipFace>
    </ChipTarget>
  );
}

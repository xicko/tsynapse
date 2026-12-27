import type { ReactNode } from 'react';
import { styled, View, YStack } from 'tamagui';

import { orNoName } from '../components/name-parts';
import { offLook } from '../components/pressable';
import { RadioItem, type ChoiceValue } from '../components/radio-group';
import { RingOver } from '../components/ring-over';
import { Text } from '../components/text';
import { focusRing } from '../theme/focus-ring';

const TileFrame = styled(YStack, {
  tag: 'button',
  width: '100%',
  minH: '$8',
  items: 'center',
  gap: '$1',
  px: '$1',
  py: '$2',
  borderWidth: '$line.hairline',
  borderColor: 'transparent',
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
  variants: {
    chosen: {
      true: {
        bg: '$accentSurface',
        borderColor: '$accentText',
        hoverStyle: { bg: '$accentSurface' },
        pressStyle: { bg: '$accentSurface' },
      },
    },
  } as const,
});

type RadioTileProps = {
  readonly value: ChoiceValue;
  readonly label: string;
  readonly detail?: string | undefined;
  readonly name?: string | undefined;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly children: ReactNode;
};

export function RadioTile({
  value,
  label,
  detail,
  name = [orNoName(label), detail].filter(Boolean).join(', '),
  busy = false,
  disabled = false,
  children,
}: RadioTileProps) {
  return (
    <RadioItem value={value} disabled={disabled}>
      {(attributes, chosen) => (
        <TileFrame
          {...attributes}
          aria-label={name}
          chosen={chosen}
          {...offLook(attributes.disabled)}
        >
          <View grow={1} items="center" justify="center">
            <RingOver busy={busy && chosen}>{children}</RingOver>
          </View>
          <Text fontSize="$1" text="center" numberOfLines={1} color="$color">
            {orNoName(label)}
          </Text>
          {detail ? (
            <Text fontSize="$1" text="center" numberOfLines={1} color="$textMuted">
              {detail}
            </Text>
          ) : null}
        </TileFrame>
      )}
    </RadioItem>
  );
}

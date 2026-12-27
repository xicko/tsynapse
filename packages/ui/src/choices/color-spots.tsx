import { Check } from '@tamagui/lucide-icons';
import { styled, useThemeName, View, XStack } from 'tamagui';

import { offLook } from '../components/pressable';
import { RadioGroup, RadioItem, type RadioGroupProps } from '../components/radio-group';
import { Text } from '../components/text';
import { focusRing } from '../theme/focus-ring';
import type { ColorName } from '../theme/palette';
import { solidOf } from '../theme/themes';

const Target = styled(View, {
  tag: 'button',
  grow: 1,
  items: 'center',
  justify: 'center',
  minW: '$true',
  minH: '$8',
  p: 0,
  borderWidth: 0,
  bg: 'transparent',
  rounded: '$4',
  cursor: 'pointer',
  hoverStyle: { bg: '$controlHover' },
  pressStyle: { bg: '$controlPress' },
  focusVisibleStyle: focusRing,
});

type Spot<Value> = { readonly value: Value; readonly label: string };

function ColorSpot({ value, label }: Spot<ColorName>) {
  const { solid, on } = solidOf(useThemeName().startsWith('light') ? 'light' : 'dark', value);
  return (
    <RadioItem value={value}>
      {(attributes, chosen) => (
        <Target {...attributes} aria-label={label} {...offLook(attributes.disabled)}>
          <View
            width="$6"
            height="$6"
            rounded="$round"
            items="center"
            justify="center"
            style={{ backgroundColor: solid }}
          >
            {chosen ? <Check size="$icon.standard" color={on} /> : null}
          </View>
        </Target>
      )}
    </RadioItem>
  );
}

const inOneHalf = 4;

type ColorSpotsProps<Value extends ColorName> = RadioGroupProps<Value> & {
  readonly choices: readonly Spot<Value>[];
};

export function ColorSpots<Value extends ColorName>({ choices, ...group }: ColorSpotsProps<Value>) {
  const halves = [choices.slice(0, inOneHalf), choices.slice(inOneHalf)];
  return (
    <RadioGroup {...group}>
      <Text fontSize="$3" color="$textMuted">
        {group.label}
      </Text>
      <XStack flexWrap="wrap">
        {halves.map((half) => (
          <XStack key={half[0]?.value} grow={1}>
            {half.map((spot) => (
              <ColorSpot key={spot.value} {...spot} />
            ))}
          </XStack>
        ))}
      </XStack>
    </RadioGroup>
  );
}

import { useDirection } from '@tamagui/use-direction';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { styled, Text, View, XStack } from 'tamagui';

import type { Choice } from '../components/choice-group';
import { orNoName } from '../components/name-parts';
import { offLook } from '../components/pressable';
import {
  RadioGroup,
  RadioItem,
  type ChoiceValue,
  type RadioGroupProps,
} from '../components/radio-group';
import { RingOver } from '../components/ring-over';
import { settleCurve } from '../theme/curves';
import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';
import { motion } from '../theme/motion';
import { scale } from '../theme/scale';

const SegmentFrame = styled(View, {
  tag: 'button',
  flex: 1,
  flexBasis: 0,
  minW: 0,
  items: 'center',
  justify: 'center',
  px: '$2',
  py: '$1.5',
  borderWidth: 0,
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { opacity: faded.hovered },
  pressStyle: { opacity: faded.pressed },
  focusVisibleStyle: focusRing,
});

type ChosenPlaceProps = { readonly at: number; readonly of: number };

function ChosenPlace({ at, of }: ChosenPlaceProps) {
  const isCalm = useReducedMotion();
  const steps = useDirection() === 'rtl' ? -at : at;
  return (
    <Animated.View
      testID="chosen-place"
      pointerEvents="none"
      style={{
        position: 'absolute',
        top: 0,
        bottom: 0,
        width: `${100 / of}%`,
        padding: scale.space[1],
        opacity: at < 0 ? 0 : 1,
        transform: [{ translateX: at < 0 ? '0%' : `${steps * 100}%` }],
        transitionProperty: ['transform', 'opacity'],
        transitionDuration: isCalm ? 0 : motion.standard,
        transitionTimingFunction: settleCurve,
      }}
    >
      <View
        flex={1}
        rounded="$3"
        borderWidth="$line.hairline"
        borderColor="$accentBorder"
        bg="$accentSurface"
      />
    </Animated.View>
  );
}

type SegmentsProps<Value extends ChoiceValue> = RadioGroupProps<Value> & {
  readonly choices: readonly Choice<Value>[];
};

export function Segments<Value extends ChoiceValue>({
  choices,
  busy = false,
  ...group
}: SegmentsProps<Value>) {
  const at = choices.findIndex(({ value }) => value === group.selected);
  return (
    <RadioGroup {...group} busy={busy}>
      <XStack
        minH="$8"
        items="stretch"
        rounded="$4"
        bg="$control"
        {...offLook(group.disabled === true)}
      >
        <ChosenPlace at={at} of={choices.length} />
        {choices.map(({ value, label, icon, disabled = false }) => (
          <RadioItem key={String(value)} value={value} disabled={disabled}>
            {(attributes, chosen) => (
              <SegmentFrame
                {...attributes}
                aria-label={orNoName(label)}
                {...offLook(disabled && !group.disabled)}
              >
                <RingOver busy={busy && chosen}>
                  {icon ? <View shrink={0}>{icon}</View> : null}
                  <Text
                    shrink={1}
                    minW={0}
                    fontSize="$3"
                    fontWeight="500"
                    text="center"
                    select="none"
                    numberOfLines={2}
                    color={chosen ? '$accentText' : '$textMuted'}
                  >
                    {orNoName(label)}
                  </Text>
                </RingOver>
              </SegmentFrame>
            )}
          </RadioItem>
        ))}
      </XStack>
    </RadioGroup>
  );
}

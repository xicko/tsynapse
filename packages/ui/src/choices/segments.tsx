import { useDirection } from '@tamagui/use-direction';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { styled, View, XStack } from 'tamagui';

import type { Choice } from '../components/choice-group';
import { useChosenInView } from '../components/chosen-in-view';
import { orNoName } from '../components/name-parts';
import { offLook } from '../components/pressable';
import {
  RadioGroup,
  RadioItem,
  type ChoiceValue,
  type RadioGroupProps,
} from '../components/radio-group';
import { RingOver } from '../components/ring-over';
import { Text } from '../components/text';
import { settleCurve } from '../theme/curves';
import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';
import { oneOff } from '../theme/one-off';

const widestLabel = oneOff(220, 'as wide as a label of the tabs may get');
const fillsTheRow = { minWidth: '100%' } as const;

const SegmentFrame = styled(View, {
  tag: 'button',
  grow: 1,
  shrink: 0,
  flexBasis: 'auto',
  minW: '$8',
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

function ChosenPlace({ shown }: { readonly shown: boolean }) {
  return (
    <View
      position="absolute"
      inset="$1"
      pointerEvents="none"
      rounded="$3"
      borderWidth="$line.hairline"
      borderColor="$accentBorder"
      bg="$accentSurface"
      animation="quick"
      animateOnly={['opacity']}
      opacity={shown ? 1 : 0}
    />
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
  const names = choices.map(({ value }) => String(value));
  const chosen = choices.find(({ value }) => value === group.selected);
  const { row, setWidth } = useChosenInView(names, chosen && String(chosen.value));
  return (
    <RadioGroup {...group} busy={busy}>
      <View rounded="$4" bg="$control" overflow="hidden" {...offLook(group.disabled === true)}>
        <ScrollView
          {...row}
          horizontal
          showsHorizontalScrollIndicator={false}
          scrollEventThrottle={16}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={fillsTheRow}
        >
          <XStack grow={1} minH="$8" items="stretch">
            {choices.map(({ value, label, icon, disabled = false }) => (
              <RadioItem key={String(value)} value={value} disabled={disabled}>
                {(attributes, isChosen) => (
                  <SegmentFrame
                    {...attributes}
                    testID={`segment ${String(value)}`}
                    aria-label={orNoName(label)}
                    onLayout={({ nativeEvent }) =>
                      setWidth(String(value), nativeEvent.layout.width)
                    }
                    {...offLook(disabled && !group.disabled)}
                  >
                    <ChosenPlace shown={isChosen} />
                    <RingOver busy={busy && isChosen}>
                      {icon ? <View shrink={0}>{icon}</View> : null}
                      <Text
                        maxW={widestLabel}
                        fontSize="$3"
                        fontWeight="500"
                        select="none"
                        numberOfLines={1}
                        color={isChosen ? '$accentText' : '$textMuted'}
                      >
                        {orNoName(label)}
                      </Text>
                    </RingOver>
                  </SegmentFrame>
                )}
              </RadioItem>
            ))}
          </XStack>
        </ScrollView>
      </View>
    </RadioGroup>
  );
}

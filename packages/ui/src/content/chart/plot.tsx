import { memo } from 'react';
import Svg, { Circle, Path } from 'react-native-svg';
import { useTheme, View } from 'tamagui';

import { Text } from '../../components/text';
import { scale } from '../../theme/scale';

import type { Plan } from './plan';
import { colorOf } from './points';

const { hairline, strong } = scale.line;
const markRadius = scale.space[1];
const roomOfALabel = scale.size[10];

type DrawingProps = {
  readonly plan: Plan;
  readonly width: number;
  readonly height: number;
};

const middleOfAPixel = (place: number) => Math.round(place - hairline / 2) + hairline / 2;

export const Drawing = memo(function Drawing({ plan, width, height }: DrawingProps) {
  const theme = useTheme();
  return (
    <Svg width={width} height={height}>
      <Path
        d={plan.levels.map(({ y }) => `M0 ${middleOfAPixel(y)}H${width}`).join('')}
        stroke={theme.borderColor.val}
        strokeWidth={hairline}
      />
      {plan.paths.map((path, index) => (
        <Path
          key={index}
          d={path}
          fill="none"
          stroke={theme[colorOf(index)].val}
          strokeWidth={strong}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      ))}
    </Svg>
  );
});

type MarksProps = DrawingProps & { readonly index: number; readonly isRead: boolean };

export function Marks({ plan, width, height, index, isRead }: MarksProps) {
  const theme = useTheme();
  const x = plan.places[index] ?? 0;
  return (
    <View position="absolute" t="$0" l="$0" pointerEvents="none">
      <Svg width={width} height={height}>
        {isRead ? (
          <Path
            d={`M${middleOfAPixel(x)} 0V${height}`}
            stroke={theme.borderStrong.val}
            strokeWidth={hairline}
          />
        ) : null}
        {plan.moments[index]?.values.map((value, line) =>
          value === undefined ? null : (
            <Circle
              key={line}
              cx={x}
              cy={plan.heightOf(value)}
              r={markRadius}
              fill={theme[colorOf(line)].val}
              stroke={theme.surface.val}
              strokeWidth={strong}
            />
          ),
        )}
      </Svg>
    </View>
  );
}

type LabelProps = { readonly children: string };

function Label({ children }: LabelProps) {
  return (
    <Text
      shrink={0}
      fontSize="$1"
      color="$textFaint"
      whiteSpace="nowrap"
      fontVariant={['tabular-nums']}
    >
      {children}
    </Text>
  );
}

type LevelsProps = { readonly plan: Plan; readonly format: (value: number) => string };

export function Levels({ plan, format }: LevelsProps) {
  return (
    <View shrink={0} paddingInlineEnd="$2" aria-hidden>
      {plan.levels.map(({ value, y }) => (
        <View key={value} height="$0" y={y} items="flex-end" justify="center">
          <Label>{format(value)}</Label>
        </View>
      ))}
    </View>
  );
}

export function Times({ plan, width }: { readonly plan: Plan; readonly width: number }) {
  return plan.times
    .filter(({ x }) => x >= roomOfALabel / 4 && x <= width - roomOfALabel / 4)
    .map(({ text, x }) => (
      <View key={x} position="absolute" t="$0" l={x - roomOfALabel / 2} width="$10" items="center">
        <Label>{text}</Label>
      </View>
    ));
}

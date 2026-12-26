import type { VitalHistory } from '@tsynapse/api';
import { useState } from 'react';
import Svg, { Path } from 'react-native-svg';
import { Text, useTheme, View, XStack } from 'tamagui';

import { lineOf, type VitalPart } from './vital-line';

const height = 28;
const thin = 1.5;
const floor = 1;

type ThinLineProps = { readonly part: VitalPart; readonly history: VitalHistory | undefined };

function ThinLine({ part, history }: ThinLineProps) {
  const [width, setWidth] = useState(0);
  const { textMuted, borderColor } = useTheme();
  const path =
    history && width > 0
      ? lineOf(part, history.items, {
          from: Date.parse(history.from),
          until: Date.parse(history.until),
          width,
          height,
          edge: thin,
        })
      : '';
  return (
    <View
      flex={1}
      minW={0}
      height={height}
      aria-hidden
      onLayout={({ nativeEvent }) => setWidth(Math.floor(nativeEvent.layout.width))}
    >
      {path ? (
        <Svg width={width} height={height}>
          <Path
            d={`M0 ${height - floor / 2}H${width}`}
            stroke={borderColor.val}
            strokeWidth={floor}
          />
          <Path
            d={path}
            fill="none"
            stroke={textMuted.val}
            strokeWidth={thin}
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        </Svg>
      ) : null}
    </View>
  );
}

type VitalRowProps = {
  readonly label: string;
  readonly value: string;
  readonly said?: string | undefined;
  readonly isKnown?: boolean;
  readonly lines?: number;
  readonly line?: ThinLineProps;
};

export function VitalRow({ label, value, said, isKnown = true, lines = 1, line }: VitalRowProps) {
  return (
    <XStack items="center" gap="$3" minH={lines > 1 ? 48 : 36}>
      <Text width={92} shrink={0} fontSize="$3" color="$textMuted">
        {label}
      </Text>
      {line ? <ThinLine {...line} /> : <View flex={1} />}
      <Text
        width={132}
        shrink={0}
        text="right"
        fontSize="$3"
        fontWeight={isKnown ? '500' : '400'}
        color={isKnown ? '$color' : '$textMuted'}
        fontVariant={['tabular-nums']}
        aria-label={said}
      >
        {value}
      </Text>
    </XStack>
  );
}

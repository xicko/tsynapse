import { useMemo, useState } from 'react';
import Svg, { Path } from 'react-native-svg';
import { useTheme, View } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';

import type { Point } from './chart/points';
import type { Range } from './chart/range';
import { thinPath } from './chart/thin-path';

export type { Point };

const height = oneOff(28, 'fills a row and leaves a little room above and below');
const thin = oneOff(1.5, 'quieter than the words beside it');
const { hairline } = scale.line;

type ThinLineProps = Range & { readonly points: readonly Point[] };

export function ThinLine({ points, from, until, low, high, longestStep }: ThinLineProps) {
  const [width, setWidth] = useState(0);
  const { textMuted, borderColor } = useTheme();
  const path = useMemo(
    () =>
      width > 0
        ? thinPath(points, { from, until, low, high, longestStep }, { width, height, edge: thin })
        : '',
    [points, from, until, low, high, longestStep, width],
  );
  return (
    <View
      aria-hidden
      flex={1}
      minW="$0"
      height={height}
      onLayout={({ nativeEvent }) => setWidth(Math.floor(nativeEvent.layout.width))}
    >
      {path ? (
        <Svg width={width} height={height}>
          <Path
            d={`M0 ${height - hairline / 2}H${width}`}
            stroke={borderColor.val}
            strokeWidth={hairline}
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

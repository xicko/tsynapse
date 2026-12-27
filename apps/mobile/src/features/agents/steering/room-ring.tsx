import { fullnessOf, scale } from '@tsynapse/ui';
import Svg, { Circle } from 'react-native-svg';
import { useTheme } from 'tamagui';

const size = scale.icon.standard;
const line = scale.line.strong;
const middle = size / 2;
const radius = (size - line) / 2;
const around = 2 * Math.PI * radius;

export function RoomRing({ percent }: { readonly percent: number }) {
  const { borderStrong, dangerText, textMuted, warningText } = useTheme();
  const circle = { cx: middle, cy: middle, r: radius, strokeWidth: line, fill: 'none' } as const;
  const color = { calm: textMuted, close: warningText, full: dangerText }[fullnessOf(percent)];
  return (
    <Svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} aria-hidden>
      <Circle {...circle} stroke={borderStrong.val} />
      {percent > 0 ? (
        <Circle
          {...circle}
          stroke={color.val}
          strokeLinecap="round"
          strokeDasharray={`${(around * percent) / 100} ${around}`}
          transform={`rotate(-90 ${middle} ${middle})`}
        />
      ) : null}
    </Svg>
  );
}

import { View } from 'tamagui';

import { MarkedFocus } from '../shown/marked-focus';
import { inDirection, stepTo } from '../shown/step-to';

import type { DotsProps } from './dots-props';

const pressable = { cursor: 'pointer' } as const;
const widthOfADot = 24;

export function Dots(props: DotsProps) {
  const { label, said, index, count, hasDots, isMirrored, onChoose, children } = props;
  const last = count - 1;
  return (
    <View>
      <MarkedFocus
        role="slider"
        tabIndex={0}
        aria-label={label}
        aria-valuemin={1}
        aria-valuemax={count}
        aria-valuenow={index + 1}
        aria-valuetext={said}
        style={pressable}
        onClick={({ clientX, currentTarget }) => {
          const { left, width } = currentTarget.getBoundingClientRect();
          const fromTheMiddle = (clientX - left - width / 2) * (isMirrored ? -1 : 1);
          const wanted = hasDots
            ? Math.round(fromTheMiddle / widthOfADot + last / 2)
            : index + Math.sign(fromTheMiddle);
          onChoose(Math.min(last, Math.max(0, wanted)));
        }}
        onKeyDown={(event) => {
          const next = stepTo(inDirection(event.key, isMirrored), index, last);
          if (next === undefined) return;
          event.preventDefault();
          onChoose(next);
        }}
      >
        {children}
      </MarkedFocus>
    </View>
  );
}

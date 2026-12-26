import { View } from 'tamagui';

import { MarkedFocus } from '../shown/marked-focus';
import { stepTo } from '../shown/step-to';

import { nearest } from './points';
import type { ReaderProps } from './reader-props';

const look = { height: '100%', cursor: 'crosshair', touchAction: 'pan-y' } as const;

export function Reader({ label, said, places, index, height, onRead, children }: ReaderProps) {
  const leave = () => onRead(undefined);
  return (
    <View width="100%" height={height}>
      <MarkedFocus
        role="slider"
        tabIndex={0}
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={places.length - 1}
        aria-valuenow={index}
        aria-valuetext={said}
        style={look}
        onPointerMove={({ clientX, currentTarget }) =>
          onRead(nearest(places, clientX - currentTarget.getBoundingClientRect().left))
        }
        onPointerLeave={leave}
        onPointerCancel={leave}
        onBlur={leave}
        onKeyDown={(event) => {
          const next = stepTo(event.key, index, places.length - 1);
          if (next === undefined) return;
          event.preventDefault();
          onRead(next);
        }}
      >
        {children}
      </MarkedFocus>
    </View>
  );
}

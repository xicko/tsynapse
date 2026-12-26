import { useState } from 'react';
import { View } from 'tamagui';

import { focusRing } from '../../theme/focus-ring';

import type { SidewaysProps } from './sideways';

const scroller = { display: 'flex', overflowX: 'auto', outline: 'none' } as const;

export function Sideways({ label, needs, children }: SidewaysProps) {
  const [width, setWidth] = useState(needs);
  const [isMarked, setMarked] = useState(false);
  const scrolls = needs > width;
  return (
    <View onLayout={({ nativeEvent }) => setWidth(nativeEvent.layout.width)}>
      <div
        {...(scrolls ? { role: 'region', 'aria-label': label, tabIndex: 0 } : {})}
        style={scroller}
        onFocus={({ target, currentTarget }) =>
          setMarked(target === currentTarget && target.matches(':focus-visible'))
        }
        onBlur={() => setMarked(false)}
      >
        {children}
      </div>
      {isMarked ? (
        <View position="absolute" inset="$0" rounded="$4" pointerEvents="none" {...focusRing} />
      ) : null}
    </View>
  );
}

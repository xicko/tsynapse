import { useState } from 'react';
import { View } from 'tamagui';

import { MarkedFocus } from '../shown/marked-focus';

import type { SidewaysProps } from './sideways';

const scroller = { display: 'flex', overflowX: 'auto' } as const;

export function Sideways({ label, needs, children }: SidewaysProps) {
  const [width, setWidth] = useState(needs);
  const scrolls = needs > width;
  return (
    <View onLayout={({ nativeEvent }) => setWidth(nativeEvent.layout.width)}>
      <MarkedFocus
        {...(scrolls ? { role: 'region', 'aria-label': label, tabIndex: 0 } : {})}
        style={scroller}
      >
        {children}
      </MarkedFocus>
    </View>
  );
}

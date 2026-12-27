import { useRef, useState } from 'react';
import { View } from 'react-native';

import { MarkedFocus } from '../shown/marked-focus';

import type { SidewaysProps } from './wide-props';

const scroller = { display: 'flex', overflowX: 'auto', overflowY: 'hidden' } as const;
const fillsTheWidth = { flexDirection: 'row', flexGrow: 1, flexShrink: 0 } as const;

export function Wide({ label, inside, children }: SidewaysProps) {
  const widths = useRef({ given: 0, needed: 0 });
  const [scrolls, setScrolls] = useState(false);
  const measure = (known: Partial<typeof widths.current>) => {
    widths.current = { ...widths.current, ...known };
    setScrolls(widths.current.needed > widths.current.given);
  };
  return (
    <View onLayout={({ nativeEvent }) => measure({ given: nativeEvent.layout.width })}>
      <MarkedFocus
        {...(scrolls ? { role: 'group', 'aria-label': label, tabIndex: 0 } : {})}
        style={scroller}
      >
        <View
          style={[fillsTheWidth, inside]}
          onLayout={({ nativeEvent }) => measure({ needed: nativeEvent.layout.width })}
        >
          {children}
        </View>
      </MarkedFocus>
    </View>
  );
}

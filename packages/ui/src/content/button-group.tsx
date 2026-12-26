import { useState, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { Joined } from './shown/joined';

type ButtonGroupProps = { readonly label: string; readonly children: ReactNode };

export function ButtonGroup({ label, children }: ButtonGroupProps) {
  const { width } = useWindowDimensions();
  const [room, setRoom] = useState(width);
  const [needed, setNeeded] = useState(0);
  const isStacked = needed > room;
  return (
    <View
      width="100%"
      items={isStacked ? 'stretch' : 'flex-start'}
      onLayout={({ nativeEvent }) => setRoom(nativeEvent.layout.width)}
    >
      <Joined
        label={label}
        stacked={isStacked}
        shrink={0}
        onLayout={({ nativeEvent }) => {
          if (!isStacked) setNeeded(nativeEvent.layout.width);
        }}
      >
        {children}
      </Joined>
    </View>
  );
}

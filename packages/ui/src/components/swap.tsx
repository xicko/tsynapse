import { useState, type ReactNode } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';

import { FadeIn } from './fade-in';

type SwapProps = {
  readonly at: string;
  readonly quick?: boolean;
  readonly style?: StyleProp<ViewStyle>;
  readonly children: ReactNode;
};

export function Swap({ at, quick = false, style, children }: SwapProps) {
  const [last, setLast] = useState({ at, hasChanged: false });
  if (last.at !== at) setLast({ at, hasChanged: true });
  return (
    <FadeIn key={at} still={!last.hasChanged} quick={quick} style={style}>
      {children}
    </FadeIn>
  );
}

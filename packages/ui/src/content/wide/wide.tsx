import { ScrollView } from 'react-native';

import type { SidewaysProps } from './wide-props';

const fillsTheWidth = { flexGrow: 1 } as const;

export function Wide({ inside, children }: SidewaysProps) {
  return (
    <ScrollView horizontal contentContainerStyle={[fillsTheWidth, inside]}>
      {children}
    </ScrollView>
  );
}

import type { ReactNode } from 'react';
import { ScrollView } from 'react-native';

export type SidewaysProps = {
  readonly label: string;
  readonly needs: number;
  readonly children: ReactNode;
};

const fillsTheWidth = { flexGrow: 1 } as const;

export function Sideways({ children }: SidewaysProps) {
  return (
    <ScrollView horizontal contentContainerStyle={fillsTheWidth}>
      {children}
    </ScrollView>
  );
}

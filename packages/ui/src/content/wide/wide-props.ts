import type { ReactNode } from 'react';
import type { ViewStyle } from 'react-native';

export type SidewaysProps = {
  readonly label: string;
  readonly inside?: Pick<ViewStyle, 'paddingHorizontal' | 'paddingBottom'>;
  readonly children: ReactNode;
};

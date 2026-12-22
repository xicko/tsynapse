import type { ReactNode } from 'react';
import { View } from 'tamagui';

import type { ChosenFile } from './on-device/types';

export type DropZoneProps = {
  readonly onFiles: (files: readonly ChosenFile[]) => void;
  readonly onRefused: (problem: string) => void;
  readonly fill?: boolean;
  readonly children: ReactNode;
};

export function DropZone({ fill = false, children }: DropZoneProps) {
  return <View flex={fill ? 1 : undefined}>{children}</View>;
}

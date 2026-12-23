import type { ReactNode } from 'react';

import type { ChosenFile } from './on-device/types';

export type DropZoneProps = {
  readonly onFiles: (files: readonly ChosenFile[]) => void;
  readonly onRefused: (problem: string) => void;
  readonly children: ReactNode;
};

export function DropZone({ children }: DropZoneProps) {
  return children;
}

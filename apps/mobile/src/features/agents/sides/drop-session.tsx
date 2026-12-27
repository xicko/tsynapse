import type { ReactNode } from 'react';

import type { SidePlace } from './sides';

export type DropZone = {
  readonly place: SidePlace | undefined;
  readonly left: number;
  readonly width: number;
};

export type DropSessionProps = {
  readonly zones: readonly DropZone[];
  readonly children: ReactNode;
};

export const DropSession = ({ children }: DropSessionProps): ReactNode => children;

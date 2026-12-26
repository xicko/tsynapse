import type { ReactNode } from 'react';

import type { Attached } from './attachment';

export type AttachAreaProps = {
  readonly draftName: string;
  readonly initial?: readonly Attached[];
  readonly to?: string;
  readonly closed?: boolean;
  readonly onlyInside?: boolean;
  readonly children: ReactNode;
};

export function AttachArea({ children }: AttachAreaProps) {
  return children;
}

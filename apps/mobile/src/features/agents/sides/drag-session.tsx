import type { ReactNode } from 'react';

export type DragSessionProps = {
  readonly sessionId: string | undefined;
  readonly children: ReactNode;
};

export const DragSession = ({ children }: DragSessionProps): ReactNode => children;

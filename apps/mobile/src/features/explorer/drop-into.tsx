import type { ReactNode } from 'react';

import type { UploadInto } from './use-upload-into';

export type DropIntoProps = {
  readonly onFiles: UploadInto | undefined;
  readonly children: ReactNode;
};

export function DropInto({ children }: DropIntoProps) {
  return children;
}

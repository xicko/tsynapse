import { AboveContent } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';

import { MissingLine } from '@/queries/missing-line';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';

export function PartsOfSheet({ children }: { readonly children: ReactNode }) {
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <AboveContent value={<MissingLine parts={parts} inGap="$4" />}>{children}</AboveContent>
    </PartsOfPage>
  );
}

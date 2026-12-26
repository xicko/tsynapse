import { SheetProvider } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';

import { HearsPage } from '@/queries/hears-page';

export function SheetsHost({ children }: { readonly children: ReactNode }) {
  return (
    <HearsPage>
      <SheetProvider>{children}</SheetProvider>
    </HearsPage>
  );
}

import type { ReactNode } from 'react';
import { SheetProvider } from 'react-native-actions-sheet';

import { HearsPage } from '@/queries/hears-page';

export function SheetsHost({ children }: { readonly children: ReactNode }) {
  return (
    <HearsPage>
      <SheetProvider>{children}</SheetProvider>
    </HearsPage>
  );
}

import { Name } from '@tsynapse/ui';
import { Stack } from 'expo-router';
import { use } from 'react';

import { PageColumn, pageEdge } from '@/components/page-column';

import { PaneWidth } from '../layout-store';
import { useTitleInPage } from '../use-window-title';

export function PageTitle({ children }: { readonly children: string }) {
  const inPane = use(PaneWidth) !== undefined;
  useTitleInPage(inPane ? children : undefined);
  if (!inPane) return <Stack.Screen options={{ title: children }} />;
  return (
    <PageColumn kind="text" pt={pageEdge} pb="$2">
      <Name role="heading" fontSize="$5" fontWeight="600" lines={2}>
        {children}
      </Name>
    </PageColumn>
  );
}

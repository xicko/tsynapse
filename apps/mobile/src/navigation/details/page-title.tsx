import { Text } from '@tsynapse/ui';
import { Stack } from 'expo-router';
import { use } from 'react';

import { PageColumn, pageEdge } from '@/components/page-column';

import { PaneWidth } from '../layout-store';

export function PageTitle({ children }: { readonly children: string }) {
  const inPane = use(PaneWidth) !== undefined;
  if (!inPane) return <Stack.Screen options={{ title: children }} />;
  return (
    <PageColumn kind="text" pt={pageEdge} pb="$2">
      <Name role="heading" fontSize="$5" fontWeight="600" lines={2}>
        {children}
      </Name>
    </PageColumn>
  );
}

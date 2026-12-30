import { Name } from '@tsynapse/ui';
import { Stack } from 'expo-router';
import { use } from 'react';

import { PageColumn, pageEdge } from '@/components/page-column';

import { PaneWidth } from '../layout-store';
import { useTitleInPage } from '../use-window-title';

import { HasKeyboard, useTellSideName } from './side';

type PageTitleProps = { readonly children: string; readonly isInHead?: boolean };

export function PageTitle({ children, isInHead = false }: PageTitleProps) {
  const inPane = use(PaneWidth) !== undefined;
  const isInTitleRow = useTellSideName(children);
  useTitleInPage(inPane && use(HasKeyboard) ? children : undefined);
  if (isInTitleRow) return null;
  if (!inPane) return <Stack.Screen options={{ title: children }} />;
  if (isInHead) return null;
  return (
    <PageColumn kind="text" pt={pageEdge} pb="$2">
      <Name role="heading" fontSize="$5" fontWeight="600" lines={2}>
        {children}
      </Name>
    </PageColumn>
  );
}

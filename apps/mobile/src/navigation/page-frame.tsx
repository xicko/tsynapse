import { RestsWhen } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';
import { Platform, View } from 'react-native';

import { PageIsShown } from '@/events/shown-age';
import { RequestLine } from '@/features/agents/approvals/request-line';
import { NewPageLine } from '@/page/new-page-line';
import { HearsPage } from '@/queries/hears-page';
import { MissingLine } from '@/queries/missing-line';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';

import { AboveSystemBar } from './above-system-bar';

const shownPage = { flex: 1 };
const lines = { overflow: 'hidden' } as const;
const hiddenAfterFading = {
  flex: 1,
  visibility: 'hidden',
  transitionProperty: 'visibility',
  transitionDelay: '200ms',
} as object;
const hiddenPage = Platform.OS === 'web' ? hiddenAfterFading : shownPage;

type PageProps = { readonly children: ReactElement };

export function inPageFrame({ children }: PageProps) {
  return (
    <PageFrame>
      <AboveSystemBar>{children}</AboveSystemBar>
    </PageFrame>
  );
}

export function PageFrame({ children }: PageProps) {
  const focused = useIsFocused();
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <View style={focused ? shownPage : hiddenPage}>
        <View style={lines}>
          <NewPageLine />
          <RequestLine />
          <MissingLine parts={parts} />
        </View>
        <View style={shownPage}>
          <PageIsShown value={focused}>
            <RestsWhen resting={!focused}>
              <HearsPage parts={parts}>{children}</HearsPage>
            </RestsWhen>
          </PageIsShown>
        </View>
      </View>
    </PartsOfPage>
  );
}

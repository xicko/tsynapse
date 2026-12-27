import { RestsWhen } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';
import { View } from 'react-native';

import { PageIsShown } from '@/events/shown-age';
import { PageErrorBoundary } from '@/components/app-error-boundary';
import { RequestLine } from '@/features/agents/approvals/request-line';
import { Guard } from '@/page/guard';
import { NewPageLine } from '@/page/new-page-line';
import { HearsPage } from '@/queries/hears-page';
import { MissingLine } from '@/queries/missing-line';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';

import { AboveSystemBar } from './above-system-bar';
import { useWindowTitle } from './use-window-title';

const shownPage = { flex: 1 };
const lines = { overflow: 'hidden' } as const;

type PageProps = {
  readonly options: { readonly title?: string };
  readonly children: ReactElement;
};

export function inPageFrame({ options, children }: PageProps) {
  return (
    <PageFrame options={options}>
      <AboveSystemBar>{children}</AboveSystemBar>
    </PageFrame>
  );
}

export function PageFrame({ options, children }: PageProps) {
  const focused = useIsFocused();
  useWindowTitle(options.title, focused);
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <PageIsShown value={focused}>
        <View role="main" style={shownPage}>
          <View style={lines}>
            <NewPageLine />
            <RequestLine />
            <MissingLine parts={parts} />
          </View>
          <View style={shownPage}>
            <RestsWhen resting={!focused}>
              <HearsPage parts={parts}>
                <Guard instead={PageErrorBoundary}>{children}</Guard>
              </HearsPage>
            </RestsWhen>
          </View>
        </View>
      </PageIsShown>
    </PartsOfPage>
  );
}

import { t } from '@lingui/core/macro';
import { ArrowLeft, Bot, ClipboardCopy } from '@tamagui/lucide-icons';
import { Button, PageTabs } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, YStack } from 'tamagui';

import type { DesktopShell, DesktopState, PanelOpening } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { hasUnsentText, useKeepUnfinishedWork } from '@/desktop/unfinished-work';
import { ConnectionLine } from '@/events/connection-line';
import { ConnectionWatch } from '@/events/connection-watch';
import { ApprovalPage } from '@/features/agents/approvals/approval-screen';
import { HubSessionProvider } from '@/hub/hub-session';
import { openWith } from '@/navigation/elsewhere';
import { PaneWidth } from '@/navigation/layout-store';
import { HearsPage } from '@/queries/hears-page';
import { MissingLine } from '@/queries/missing-line';
import { PartsOfPage, usePageParts } from '@/queries/missing-parts';

import { CopiedPart } from './copied-part.web';
import { NowPart } from './now-part';
import { RestsWhileAway } from './rests-while-away.web';
import { usePanelLeaves } from './use-panel-leaves.web';
import { useRequestInPanel } from './use-request-in-panel';

type PartsProps = { readonly shell: DesktopShell; readonly state: DesktopState };

const tabsWith = (requests: number) =>
  [
    { name: 'now', label: t`Now`, icon: Bot, count: requests },
    {
      name: 'copied',
      label: t({ message: 'Copied', context: 'the page with what was copied' }),
      icon: ClipboardCopy,
    },
  ] as const;

function usePart({ part, times }: PanelOpening) {
  const [chosen, setChosen] = useState({ part, times });
  const choose = (next: PanelOpening['part']) => setChosen({ part: next, times });
  return [chosen.times === times ? chosen.part : part, choose] as const;
}

function Parts({ shell, state }: PartsProps) {
  const { panelOpening, requestsWaiting } = state;
  const [part, choose] = usePart(panelOpening);
  const { shown, show, leave } = useRequestInPanel(panelOpening);
  const parts = usePageParts();
  const { width } = useWindowDimensions();

  useEffect(
    () =>
      openWith((message) => {
        if (message.approvalId) show(message.approvalId);
        else void shell.openFromPanel(message);
      }),
    [shell, show],
  );

  const notes = (
    <>
      <ConnectionLine isAlone />
      <MissingLine parts={parts} />
    </>
  );
  const isAtRequest = part === 'now' && shown !== undefined;
  return (
    <PartsOfPage value={parts}>
      <HearsPage parts={parts}>
        {isAtRequest ? null : (
          <PageTabs
            label={t`Parts of the panel`}
            tabs={tabsWith(requestsWaiting)}
            selected={part}
            onSelect={choose}
          >
            {notes}
            {part === 'copied' ? (
              <CopiedPart shell={shell} state={state} />
            ) : (
              <NowPart shell={shell} />
            )}
          </PageTabs>
        )}
        {shown ? (
          <View flex={1} minH={0} display={isAtRequest ? 'flex' : 'none'}>
            <Button
              look="ghost"
              self="flex-start"
              icon={ArrowLeft}
              onPress={leave}
            >{t`Back`}</Button>
            {notes}
            <PaneWidth value={width}>
              <ApprovalPage key={shown} approvalId={shown} />
            </PaneWidth>
          </View>
        ) : null}
      </HearsPage>
    </PartsOfPage>
  );
}

export function Panel() {
  const state = useDesktopStore((store) => store.state);
  const shell = findShell();
  usePanelLeaves();
  useKeepUnfinishedWork(hasUnsentText);
  return (
    <View flex={1} bg="$background">
      <YStack
        flex={1}
        minH={0}
        borderWidth={state?.system === 'linux' ? '$line.hairline' : 0}
        borderColor="$borderColor"
      >
        {shell && state?.hub ? (
          <HubSessionProvider key={state.hub} hubUrl={state.hub} saves={false}>
            <RestsWhileAway>
              <ConnectionWatch>
                <Parts shell={shell} state={state} />
              </ConnectionWatch>
            </RestsWhileAway>
          </HubSessionProvider>
        ) : null}
      </YStack>
    </View>
  );
}

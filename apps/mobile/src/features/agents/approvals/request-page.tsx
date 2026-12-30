import { t } from '@lingui/core/macro';
import { ArrowUpRight } from '@tamagui/lucide-icons';
import { QuietButton, Swap } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { useState, type ComponentProps, type ReactNode } from 'react';
import { Platform, ScrollView } from 'react-native';
import { View, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { failureMessage } from '@/hub/failure';
import { PageTitle } from '@/navigation/details/page-title';

import { BottomBar, PageWithBar } from '../bottom-bar';
import { returnToSession } from '../open-agent';

import { wasAnsweredBefore, type useDecide } from './approval-queries';
import { KeptBar } from './kept-bar';
import { OutcomeBar } from './outcome-bar';

export type RequestProps = { readonly approval: AgentApproval; readonly session: AgentSession };

type RequestPageProps = RequestProps & {
  readonly title: string;
  readonly computer: string;
  readonly decide: ReturnType<typeof useDecide>;
  readonly bar: ReactNode;
  readonly scroller?: ComponentProps<typeof ScrollView>;
  readonly endMarker?: ComponentProps<typeof View>;
  readonly children: ReactNode;
};

const focusable = Platform.OS === 'web' ? { tabIndex: 0 as const } : {};

export function RequestPage({
  approval,
  session,
  title,
  computer,
  decide,
  bar,
  scroller,
  endMarker,
  children,
}: RequestPageProps) {
  const pending = approval.status === 'pending';
  const [wasPending] = useState(pending);
  const pendingBar = approval.keptAnswer ? 'kept' : 'question';
  const tooLate = wasAnsweredBefore(decide.error) ? failureMessage(decide.error) : undefined;
  return (
    <PageWithBar head={<PageTitle>{title}</PageTitle>}>
      <ScrollView
        {...scroller}
        {...focusable}
        testID="approval-request"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{
          ...columnStyle('text'),
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
        }}
      >
        <YStack gap="$4" pb="$4">
          {children}
        </YStack>
        <View {...endMarker} />
        <QuietButton
          self="flex-start"
          mx="$-2"
          icon={ArrowUpRight}
          onPress={() => returnToSession(session.id)}
        >
          {t`Open the session`}
        </QuietButton>
      </ScrollView>
      <BottomBar leavesRoom>
        <Swap at={pending ? pendingBar : 'outcome'}>
          {pending ? (
            approval.keptAnswer ? (
              <KeptBar
                approval={approval}
                computer={computer}
                tooLate={tooLate}
                onTakeBack={decide.reset}
              />
            ) : (
              bar
            )
          ) : (
            <OutcomeBar
              approval={approval}
              session={session}
              isNew={wasPending}
              tooLate={tooLate}
            />
          )}
        </Swap>
      </BottomBar>
    </PageWithBar>
  );
}

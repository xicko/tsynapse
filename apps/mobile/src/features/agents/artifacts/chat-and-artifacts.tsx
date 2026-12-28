import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { MessagesSquare, Shapes } from '@tamagui/lucide-icons';
import { PageTabs } from '@tsynapse/ui';
import { router } from 'expo-router';
import type { ReactNode } from 'react';
import { Keyboard, Platform, StyleSheet } from 'react-native';
import { View } from 'tamagui';

import { columnWidths } from '@/components/page-column';
import { useTabInAddress } from '@/components/tab-in-address';

import { ArtifactList } from './artifact-list';
import { ToReviewIn } from './to-review';

const views = ['chat', 'artifacts'] as const;
const keepsItsPlace =
  Platform.OS === 'web'
    ? ({ style: { visibility: 'hidden' } } as object)
    : { opacity: 0, 'aria-hidden': true, pointerEvents: 'none' as const };

type ChatAndArtifactsProps = {
  readonly session: AgentSession;
  readonly chat: (isShown: boolean) => ReactNode;
};

export function ChatAndArtifacts({ session, chat }: ChatAndArtifactsProps) {
  const { count = 0, toReview = 0 } = session.artifacts ?? {};
  const [view, choose] = useTabInAddress(views, undefined, 'view');
  const isList = view === 'artifacts' && count > 0;
  const showInChat = (sequence: number) => {
    choose('chat');
    router.setParams({ at: String(sequence) });
  };
  return (
    <PageTabs
      label={t`This session`}
      isRowShown={count > 0}
      columnWidth={columnWidths.text}
      tabs={[
        { name: 'chat', label: t`Conversation`, icon: MessagesSquare },
        { name: 'artifacts', label: t`Artifacts`, icon: Shapes, count: toReview },
      ]}
      selected={isList ? 'artifacts' : 'chat'}
      onSelect={(wanted) => {
        Keyboard.dismiss();
        choose(wanted);
      }}
    >
      <View flex={1} minH={0} {...(isList ? keepsItsPlace : {})}>
        <ToReviewIn session={session} isShown={!isList}>
          {chat(!isList)}
        </ToReviewIn>
      </View>
      {isList ? (
        <View style={StyleSheet.absoluteFill} bg="$background">
          <ArtifactList sessionId={session.id} toReview={toReview} onShowInChat={showInChat} />
        </View>
      ) : null}
    </PageTabs>
  );
}

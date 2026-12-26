import { ArrowLeft, X } from '@tamagui/lucide-icons';
import type { AgentPage } from '@tsynapse/api';
import { Button, EmptyState, LoadingState } from '@tsynapse/ui';
import { Stack, useLocalSearchParams } from 'expo-router';
import { useEffect, useState } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Text, View, XStack } from 'tamagui';

import { addToDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { BesideList } from '@/navigation/details/beside-list';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';
import { QueryView } from '@/queries/query-view';

import { PageWithBar } from '../bottom-bar';
import { closePageOf, keepPageInAddress } from '../open-agent';
import { sessionDraft } from '../sessions/session-draft';
import { revealHidden } from '../text/plain-text';

import { PageActions } from './page-actions';
import { PageFrame } from './page-frame';
import { usePage, usePageAt } from './page-queries';
import { messageFrom } from './reply';
import { ReplyStrip } from './reply-strip';
import { useWantedPages, wantedPage } from './wanted-page';

type PagePlace = { readonly sessionId: string; readonly pageId: string };

const loading = 'Getting the page…';
const failed = 'Could not get the page';

type HeadProps = { readonly sessionId: string; readonly page?: AgentPage | undefined };

function Head({ sessionId, page }: HeadProps) {
  const title = page ? revealHidden(page.title) : 'Page';
  const actions = page ? <PageActions page={page} /> : null;
  const place = usePanelPlace();
  const isBeside = place === 'beside';
  if (!place) return <Stack.Screen options={{ title, headerRight: () => actions }} />;
  return (
    <XStack
      items="center"
      gap="$2"
      px="$2"
      minH={56}
      borderBottomWidth={1}
      borderColor="$borderColor"
    >
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        aria-label={isBeside ? 'Close the page' : 'Back to the agent'}
        icon={isBeside ? <X size={18} /> : <ArrowLeft size={18} />}
        onPress={() => closePageOf(sessionId)}
      />
      <Text role="heading" flex={1} minW={0} fontWeight="600" numberOfLines={1}>
        {title}
      </Text>
      {actions}
    </XStack>
  );
}

type ShownPageProps = { readonly sessionId: string; readonly page: AgentPage };

function ShownPage({ sessionId, page }: ShownPageProps) {
  const { hubUrl } = useHub();
  const { bottom } = useSafeAreaInsets();
  const isBeside = usePanelPlace() === 'beside';
  const [offered, setOffered] = useState<string>();
  const take = () => {
    if (offered === undefined) return;
    addToDraft(hubUrl, sessionDraft(sessionId), messageFrom(page.title, offered), '\n\n');
    setOffered(undefined);
    if (!isBeside) closePageOf(sessionId);
  };
  return (
    <>
      {page.kept ? (
        <Text role="status" fontSize="$2" color="$textMuted" px="$4" py="$2" bg="$field">
          The computer is away. This is the page as it was the last time.
        </Text>
      ) : null}
      <View flex={1} minH={0}>
        <PageFrame pageId={page.id} title={revealHidden(page.title)} onOffered={setOffered} />
      </View>
      <ReplyStrip offered={offered} onTake={take} onLeave={() => setOffered(undefined)} />
      {offered === undefined ? <View height={bottom} /> : null}
    </>
  );
}

function KnownPage({ sessionId, pageId }: PagePlace) {
  const query = usePage(pageId);
  return (
    <>
      <Head sessionId={sessionId} page={query.data} />
      <QueryView query={query} loading={loading} failed={failed}>
        {(page) => <ShownPage sessionId={sessionId} page={page} />}
      </QueryView>
    </>
  );
}

function FoundPage({ pageId }: Pick<PagePlace, 'pageId'>) {
  useEffect(() => keepPageInAddress(pageId), [pageId]);
  return <LoadingState message={loading} />;
}

type WantedPageProps = { readonly sessionId: string; readonly address: string };

function WantedPage({ sessionId, address }: WantedPageProps) {
  return (
    <>
      <Head sessionId={sessionId} />
      <QueryView query={usePageAt(sessionId, address)} loading={loading} failed={failed}>
        {({ id }) => <FoundPage pageId={id} />}
      </QueryView>
    </>
  );
}

export function PagePage({ sessionId, pageId }: PagePlace) {
  const address = useWantedPages(({ addresses }) => addresses[sessionId]);
  const isWanted = pageId === wantedPage;
  return (
    <View flex={1} bg="$background">
      <PageWithBar>
        {!isWanted ? (
          <KnownPage key={pageId} sessionId={sessionId} pageId={pageId} />
        ) : address === undefined ? (
          <>
            <Head sessionId={sessionId} />
            <EmptyState
              title="This page is closed"
              message="Open it again from the answer of the agent."
            />
          </>
        ) : (
          <WantedPage key={address} sessionId={sessionId} address={address} />
        )}
      </PageWithBar>
    </View>
  );
}

export function PageScreen() {
  const { sessionId, pageId } = useLocalSearchParams<PagePlace>();
  return (
    <BesideList list="/agents" itemId={pageId} as="page" within={sessionId}>
      <PagePage sessionId={sessionId} pageId={pageId} />
    </BesideList>
  );
}

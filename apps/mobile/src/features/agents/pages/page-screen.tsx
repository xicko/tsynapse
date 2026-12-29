import { t } from '@lingui/core/macro';
import type { AgentPage } from '@tsynapse/api';
import { EmptyState, LoadingState, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useEffect } from 'react';
import { View } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { addToDraft } from '@/drafts/use-draft';
import { OpenInBrowser } from '@/features/page-view/open-in-browser';
import { PageContent } from '@/features/page-view/page-content';
import { PageHead } from '@/features/page-view/page-head';
import type { PagePlace } from '@/features/page-view/page-place';
import { useHub } from '@/hub/hub-session';
import { BesideList } from '@/navigation/details/beside-list';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';
import { QueryView } from '@/queries/query-view';

import { useReview } from '../artifacts/artifact-queries';
import { PageWithBar } from '../bottom-bar';
import { closeBeside, keepPageInAddress } from '../open-agent';
import { sessionDraft } from '../sessions/session-draft';

import { attachedIn, useAttachedNamesStore } from './attached-page';
import { DocumentOfAgent } from './document-of-agent';
import { PageActions } from './page-actions';
import { usePage, usePageAt } from './page-queries';
import { messageFrom } from './reply';
import { useWantedPagesStore, wantedPage } from './wanted-page';

type PageOfSession = { readonly sessionId: string; readonly pageId: string };

const loading = t`Getting the page…`;
const failed = t`Could not get the page`;

const words = {
  heading: t`The page offers this text for your message`,
  take: t`Put it into the message`,
};

type HeadProps = { readonly sessionId: string; readonly page?: AgentPage | undefined };

function Head({ sessionId, page }: HeadProps) {
  return (
    <PageHead
      title={page ? revealHidden(page.title) : t`Page`}
      back={t`Back to the agent`}
      onClose={() => closeBeside(sessionId)}
    >
      {page ? <PageActions page={page} /> : null}
    </PageHead>
  );
}

type OfferedPageProps = {
  readonly sessionId: string;
  readonly place: PagePlace;
  readonly title: string;
  readonly onShown?: () => void;
};

function OfferedPage({ sessionId, place, title, onShown }: OfferedPageProps) {
  const { hubUrl } = useHub();
  const isBeside = usePanelPlace() === 'beside';
  const take = (offered: string) => {
    addToDraft(hubUrl, sessionDraft(sessionId), messageFrom(title, offered), '\n\n');
    if (!isBeside) closeBeside(sessionId);
  };
  return (
    <PageContent
      place={place}
      title={revealHidden(title)}
      words={words}
      onTake={take}
      onState={(state) => state === 'shown' && onShown?.()}
    />
  );
}

type ShownPageProps = { readonly sessionId: string; readonly page: AgentPage };

function ShownPage({ sessionId, page }: ShownPageProps) {
  const { mutate: review } = useReview();
  return (
    <>
      {page.kept ? (
        <Text role="status" fontSize="$2" color="$textMuted" px="$4" py="$2" bg="$field">
          {t`This is the copy on the hub. The file on the computer may have changed since.`}
        </Text>
      ) : null}
      {page.markdown ? (
        <DocumentOfAgent page={page} />
      ) : (
        <OfferedPage
          sessionId={sessionId}
          place={`/agent-pages/${page.id}`}
          title={page.title}
          onShown={() => review({ contentIds: [page.id] })}
        />
      )}
    </>
  );
}

type AttachedPageProps = { readonly sessionId: string; readonly attachmentId: string };

function AttachedPage({ sessionId, attachmentId }: AttachedPageProps) {
  const title = useAttachedNamesStore(({ names }) => names[attachmentId]) ?? t`Attached page`;
  const place = `/agent-attachments/${attachmentId}/page` as const;
  return (
    <>
      <PageHead
        title={revealHidden(title)}
        back={t`Back to the agent`}
        onClose={() => closeBeside(sessionId)}
      >
        <OpenInBrowser place={place} />
      </PageHead>
      <OfferedPage sessionId={sessionId} place={place} title={title} />
    </>
  );
}

function KnownPage({ sessionId, pageId }: PageOfSession) {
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

function FoundPage({ sessionId, pageId }: PageOfSession) {
  useEffect(() => keepPageInAddress(sessionId, pageId), [sessionId, pageId]);
  return <LoadingState message={loading} />;
}

type WantedPageProps = { readonly sessionId: string; readonly address: string };

function WantedPage({ sessionId, address }: WantedPageProps) {
  return (
    <>
      <Head sessionId={sessionId} />
      <QueryView query={usePageAt(sessionId, address)} loading={loading} failed={failed}>
        {({ id }) => <FoundPage sessionId={sessionId} pageId={id} />}
      </QueryView>
    </>
  );
}

export function PageOfAgent({ sessionId, pageId }: PageOfSession) {
  const address = useWantedPagesStore(({ addresses }) => addresses[sessionId]);
  const isWanted = pageId === wantedPage;
  const attachmentId = attachedIn(pageId);
  return (
    <View flex={1} bg="$background">
      <PageWithBar>
        {attachmentId !== undefined ? (
          <AttachedPage key={pageId} sessionId={sessionId} attachmentId={attachmentId} />
        ) : !isWanted ? (
          <KnownPage key={pageId} sessionId={sessionId} pageId={pageId} />
        ) : address === undefined ? (
          <>
            <Head sessionId={sessionId} />
            <EmptyState
              title={t`This page is closed`}
              message={t`Open it again from the answer of the agent.`}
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
  const { sessionId, pageId } = useLocalSearchParams<PageOfSession>();
  return (
    <BesideList list="/agents" itemId={pageId} as="page" within={sessionId}>
      <PageOfAgent sessionId={sessionId} pageId={pageId} />
    </BesideList>
  );
}

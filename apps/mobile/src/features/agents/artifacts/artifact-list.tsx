import type { AgentArtifact } from '@tsynapse/api';
import { ChevronRight, Check, MessageSquareText } from '@tamagui/lucide-icons';
import { Button, Reveal, Row, StatusDot, Text, type MenuItem } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { PictureViewer } from '@/features/files/view/picture-viewer';
import { useHubAddress } from '@/hub/use-hub-address';
import { openPage } from '@/navigation/places';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { attachmentAddress } from '../attachments/attachment';
import { usePages } from '../pages/pages-of';
import { revealHidden } from '../text/plain-text';

import { useArtifacts, useReview } from './artifact-queries';
import { byDay, detailOf, iconOf } from './artifact-words';

const sentFiles = { pathname: '/storage', params: { tab: 'sent' } } as const;

type ArtifactRowProps = {
  readonly artifact: AgentArtifact;
  readonly now: number;
  readonly onOpen: () => void;
  readonly onShowInChat: () => void;
  readonly onReviewed: () => void;
};

function ArtifactRow({ artifact, now, onOpen, onShowInChat, onReviewed }: ArtifactRowProps) {
  const { reviewed, sequence } = artifact;
  const title = revealHidden(artifact.title);
  const detail = detailOf(artifact, now);
  const actions: readonly MenuItem[] = [
    ...(sequence > 0
      ? [
          {
            name: 'chat',
            label: 'Show in the chat',
            icon: MessageSquareText,
            run: onShowInChat,
          },
        ]
      : []),
    ...(reviewed
      ? []
      : [{ name: 'reviewed', label: 'Mark as reviewed', icon: Check, run: onReviewed }]),
  ];
  return (
    <Row
      icon={iconOf(artifact)}
      title={title}
      titleLines={2}
      detail={detail}
      label={[title, detail, reviewed ? undefined : 'to review'].filter(Boolean).join(', ')}
      trailing={
        <XStack items="center" gap="$2">
          {reviewed ? null : <StatusDot tone="accent" />}
          <ChevronRight size="$icon.standard" color="$textFaint" />
        </XStack>
      }
      actions={actions}
      onPress={onOpen}
    />
  );
}

type ReviewAllProps = { readonly toReview: number; readonly onPress: () => void };

function ReviewAll({ toReview, onPress }: ReviewAllProps) {
  return (
    <Reveal open={toReview > 1}>
      <XStack items="center" justify="space-between" gap="$3" pb="$3" px="$1">
        <Text fontSize="$2" color="$textMuted">
          {`${toReview} to review`}
        </Text>
        <Button look="outline" icon={Check} onPress={onPress}>
          Mark all as reviewed
        </Button>
      </XStack>
    </Reveal>
  );
}

type ArtifactListProps = {
  readonly sessionId: string;
  readonly toReview: number;
  readonly onShowInChat: (sequence: number) => void;
};

export function ArtifactList({ sessionId, toReview, onShowInChat }: ArtifactListProps) {
  const query = useArtifacts(sessionId);
  const { mutate: review } = useReview();
  const hubAddress = useHubAddress();
  const pages = usePages();
  const now = useNow();
  const [picture, setPicture] = useState<AgentArtifact>();
  const newest = query.data?.[0]?.id;

  const open = (artifact: AgentArtifact) => {
    const { id, kind, contentId, address, reviewed } = artifact;
    if (!reviewed) review({ ids: [id] });
    if (kind === 'file') openPage(sentFiles);
    else if (kind === 'picture') setPicture(artifact);
    else if (address) pages?.openAt(address);
    else if (contentId) pages?.open(contentId);
  };
  return (
    <>
      <GroupedList
        query={query}
        loading="Loading what the agent made…"
        failed="Could not load what the agent made"
        empty={{
          title: 'Nothing yet',
          message: 'Pages, documents, pictures and files that the agent makes for you are here.',
        }}
        header={
          <ReviewAll
            toReview={newest ? toReview : 0}
            onPress={() => newest && review({ sessionId, through: newest })}
          />
        }
        groupsOf={(artifacts) => byDay(artifacts, now)}
        keyOf={({ id }) => id}
        renderItem={(artifact) => (
          <ArtifactRow
            artifact={artifact}
            now={now}
            onOpen={() => open(artifact)}
            onShowInChat={() => onShowInChat(artifact.sequence)}
            onReviewed={() => review({ ids: [artifact.id] })}
          />
        )}
      />
      {picture?.contentId ? (
        <PictureViewer
          address={attachmentAddress(hubAddress, picture.contentId)}
          name={revealHidden(picture.title)}
          onClose={() => setPicture(undefined)}
        />
      ) : null}
    </>
  );
}

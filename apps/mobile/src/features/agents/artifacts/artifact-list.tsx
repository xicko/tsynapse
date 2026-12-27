import type { AgentArtifact, ReviewArtifactsInputBody } from '@tsynapse/api';
import { Check, Ellipsis, MessageSquareText } from '@tamagui/lucide-icons';
import {
  Button,
  IconButton,
  Reveal,
  Row,
  showMenu,
  StatusDot,
  Text,
  type MenuItem,
} from '@tsynapse/ui';
import { useState } from 'react';
import { View, XStack } from 'tamagui';

import { PictureViewer } from '@/features/files/view/picture-viewer';
import { showFailure } from '@/hub/show-failure';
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
    <XStack items="center">
      <View flex={1} minW={0}>
        <Row
          icon={iconOf(artifact)}
          title={title}
          titleLines={2}
          detail={detail}
          label={[title, detail, reviewed ? undefined : 'to review'].filter(Boolean).join(', ')}
          trailing={reviewed ? null : <StatusDot tone="accent" />}
          actions={actions}
          onPress={onOpen}
        />
      </View>
      {actions.length > 0 ? (
        <View pr="$2">
          <IconButton
            label={`More for ${title}`}
            icon={Ellipsis}
            onPress={(pressed) => showMenu(title, actions, pressed)}
          />
        </View>
      ) : null}
    </XStack>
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

  const mark = (body: ReviewArtifactsInputBody) =>
    review(body, { onError: (error) => showFailure('Not marked', error) });
  const seen = ({ id, reviewed }: AgentArtifact) => reviewed || review({ ids: [id] });
  const open = (artifact: AgentArtifact) => {
    const { kind, contentId, address } = artifact;
    if (kind === 'file') {
      seen(artifact);
      openPage(sentFiles);
    } else if (kind === 'picture') setPicture(artifact);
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
            onPress={() => newest && mark({ sessionId, through: newest })}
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
            onReviewed={() => mark({ ids: [artifact.id] })}
          />
        )}
      />
      {picture?.contentId ? (
        <PictureViewer
          address={attachmentAddress(hubAddress, picture.contentId)}
          name={revealHidden(picture.title)}
          onClose={() => setPicture(undefined)}
          onShown={() => seen(picture)}
        />
      ) : null}
    </>
  );
}

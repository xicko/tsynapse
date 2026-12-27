import { t } from '@lingui/core/macro';
import type { AgentArtifact, ReviewArtifactsInputBody } from '@tsynapse/api';
import {
  Check,
  CircleCheckBig,
  Ellipsis,
  ListChecks,
  MessageSquareText,
  Star,
  StarFull,
  StarOff,
} from '@tamagui/lucide-icons';
import {
  Button,
  confirm,
  IconButton,
  InsteadOfTabs,
  Reveal,
  Row,
  showMenu,
  StatusDot,
  Text,
  type MenuItem,
} from '@tsynapse/ui';
import { useState, type ReactElement } from 'react';
import { View, XStack } from 'tamagui';

import type { EmptyWords } from '@/components/empty-page';
import { PictureViewer } from '@/features/files/view/picture-viewer';
import { showFailure } from '@/hub/show-failure';
import { useHubAddress } from '@/hub/use-hub-address';
import { openPage } from '@/navigation/places';
import { GroupedList } from '@/queries/grouped-list';
import type { ListState } from '@/queries/with-data';
import { SelectionBar, selectionMenu } from '@/selection/selection-bar';
import { useSelection, type Selection } from '@/selection/use-selection';
import { useNow } from '@/time/use-now';

import { attachmentAddress } from '../attachments/attachment';
import { pagesOf } from '../pages/pages-of';
import { revealHidden } from '../text/plain-text';

import { useReview, useStar } from './artifact-queries';
import { byDay, iconOf, partsOf } from './artifact-words';
import { SaveButton } from './save-button';
import { saveToFiles, useSaveToFiles } from './save-to-files';

const mostCounted = 99;
const sentFiles = { pathname: '/storage', params: { tab: 'sent' } } as const;

type ArtifactRowProps = {
  readonly artifact: AgentArtifact;
  readonly now: number;
  readonly isMarked: boolean;
  readonly selection: Selection;
  readonly selectionActions: readonly MenuItem[];
  readonly onOpen: () => void;
  readonly onShowInChat: () => void;
  readonly onReviewed: () => void;
  readonly onSave: () => void;
  readonly onStar: () => void;
};

function ArtifactRow({
  artifact,
  now,
  isMarked,
  selection,
  selectionActions,
  onOpen,
  onShowInChat,
  onReviewed,
  onSave,
  onStar,
}: ArtifactRowProps) {
  const { id, kind, reviewed, starred = false, sequence, sessionTitle, recipient } = artifact;
  const title = revealHidden(artifact.title);
  const isOverAll = sessionTitle !== undefined;
  const marks = [...(isMarked ? [t`to review`] : []), ...(starred ? [t`with a star`] : [])];
  const parts = partsOf(artifact, now);
  const chosen = selection.isChosen([id]);
  const menu: readonly MenuItem[] = [
    ...(sequence > 0
      ? [
          {
            name: 'chat',
            label: t`Show in the chat`,
            icon: MessageSquareText,
            run: onShowInChat,
          },
        ]
      : []),
    ...(reviewed
      ? []
      : [{ name: 'reviewed', label: t`Mark as reviewed`, icon: Check, run: onReviewed }]),
    { name: 'save', ...saveToFiles, run: onSave },
    ...(kind === 'file'
      ? []
      : [
          starred
            ? { name: 'star', label: t`Take the star away`, icon: StarOff, run: onStar }
            : { name: 'star', label: t`Keep it here with a star`, icon: Star, run: onStar },
        ]),
    { name: 'choose', label: t`Select`, icon: ListChecks, run: () => selection.choose([id]) },
  ];
  const actions = selection.choosing ? selectionActions : menu;
  return (
    <XStack items="center" bg={chosen ? '$accentSurface' : 'transparent'}>
      <View flex={1} minW={0}>
        <Row
          icon={chosen ? CircleCheckBig : iconOf(artifact)}
          title={title}
          titleLines={2}
          detail={parts.slice(isOverAll && !recipient ? 1 : 0).join(' · ')}
          label={[title, parts.join(' · '), ...marks].join(', ')}
          trailing={
            marks.length > 0 ? (
              <XStack items="center" gap="$2">
                {starred ? <StarFull size="$icon.small" color="$textMuted" /> : null}
                {isMarked ? <StatusDot tone="accent" /> : null}
              </XStack>
            ) : null
          }
          chosen={chosen}
          actions={actions}
          onPress={(event) => {
            if (!selection.takesPress(event, [id])) onOpen();
          }}
        />
      </View>
      <View pr="$2">
        <IconButton
          label={t`More for ${title}`}
          icon={Ellipsis}
          onPress={(pressed) => showMenu(title, actions, pressed)}
        />
      </View>
    </XStack>
  );
}

type ReviewAllProps = {
  readonly toReview: number;
  readonly isCounted: boolean;
  readonly onPress: () => void;
};

function ReviewAll({ toReview, isCounted, onPress }: ReviewAllProps) {
  const count = toReview > mostCounted ? `${mostCounted}+` : toReview;
  return (
    <Reveal open={toReview > 1}>
      <XStack
        items="center"
        justify={isCounted ? 'space-between' : 'flex-end'}
        gap="$3"
        pb="$3"
        pl="$1"
      >
        {isCounted ? (
          <Text fontSize="$2" color="$textMuted">
            {t`${count} to review`}
          </Text>
        ) : null}
        <Button look="outline" icon={Check} onPress={onPress}>
          {t`Mark all as reviewed`}
        </Button>
      </XStack>
    </Reveal>
  );
}

type ArtifactRowsProps = {
  readonly query: ListState<AgentArtifact>;
  readonly listId?: string;
  readonly header?: ReactElement;
  readonly loading: string;
  readonly failed: string;
  readonly empty: EmptyWords;
  readonly toReview: number;
  readonly isMarked: boolean;
  readonly within?: Pick<ReviewArtifactsInputBody, 'sessionId'>;
  readonly onShowInChat: (artifact: AgentArtifact) => void;
};

export function ArtifactRows({
  query,
  header,
  toReview,
  isMarked,
  within,
  onShowInChat,
  ...list
}: ArtifactRowsProps) {
  const { mutate: review } = useReview();
  const { mutate: star } = useStar();
  const { save } = useSaveToFiles();
  const selection = useSelection((query.data ?? []).map(({ id }) => [id]));
  const hubAddress = useHubAddress();
  const now = useNow();
  const [picture, setPicture] = useState<AgentArtifact>();
  const newest = query.data?.[0]?.id;

  const mark = (body: ReviewArtifactsInputBody) =>
    review(body, { onError: (error) => showFailure(t`Not marked`, error) });
  const seen = ({ id, reviewed }: AgentArtifact) => reviewed || review({ ids: [id] });
  const changeStar = async ({ id, title, starred = false, onlyStar }: AgentArtifact) => {
    const isSure =
      !(starred && onlyStar) ||
      (await confirm({
        title: t`Take the star away?`,
        message: t`Only the star still keeps "${revealHidden(title)}", because the output of its session is gone. Without it, it is deleted from the hub.`,
        confirmLabel: t`Take it away`,
        icon: 'takeBack',
        destroys: true,
      }));
    if (isSure) star({ id, starred: !starred });
  };
  const withChosen = (act: (ids: readonly string[]) => void) => () => {
    selection.clear();
    act(selection.ids);
  };
  const forChosen: readonly MenuItem[] = [
    {
      name: 'reviewed',
      label: t`Mark as reviewed`,
      icon: Check,
      run: withChosen((ids) => mark({ ids })),
    },
    {
      name: 'save',
      ...saveToFiles,
      run: withChosen((ids) => void save(ids.map((id) => ({ id })))),
    },
  ];
  const open = (artifact: AgentArtifact) => {
    const { sessionId, kind, contentId, address } = artifact;
    if (kind === 'file') {
      seen(artifact);
      openPage(sentFiles);
    } else if (kind === 'picture') setPicture(artifact);
    else if (address) pagesOf(sessionId).openAt(address);
    else if (contentId) pagesOf(sessionId).open(contentId);
  };
  return (
    <>
      {selection.choosing ? (
        <InsteadOfTabs>
          <SelectionBar selection={selection} actions={forChosen} />
        </InsteadOfTabs>
      ) : null}
      <GroupedList
        {...list}
        query={query}
        headerStays={header !== undefined}
        header={
          <>
            {header}
            <ReviewAll
              toReview={newest ? toReview : 0}
              isCounted={header === undefined}
              onPress={() => newest && mark({ ...within, through: newest })}
            />
          </>
        }
        groupsOf={(artifacts) => byDay(artifacts, now)}
        keyOf={({ id }) => id}
        renderItem={(artifact) => (
          <ArtifactRow
            artifact={artifact}
            now={now}
            isMarked={isMarked && !artifact.reviewed}
            selection={selection}
            selectionActions={selectionMenu(selection, forChosen)}
            onOpen={() => open(artifact)}
            onShowInChat={() => onShowInChat(artifact)}
            onReviewed={() => mark({ ids: [artifact.id] })}
            onSave={() => void save([{ id: artifact.id }])}
            onStar={() => void changeStar(artifact)}
          />
        )}
      />
      {picture?.contentId ? (
        <PictureViewer
          address={attachmentAddress(hubAddress, picture.contentId)}
          name={revealHidden(picture.title)}
          onClose={() => setPicture(undefined)}
          onShown={() => seen(picture)}
        >
          <SaveButton
            look="secondary"
            contentId={picture.contentId}
            onLeave={() => setPicture(undefined)}
          />
        </PictureViewer>
      ) : null}
    </>
  );
}

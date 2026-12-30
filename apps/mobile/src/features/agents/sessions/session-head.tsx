import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FileDiff, Shapes } from '@tamagui/lucide-icons';
import { Button, IconButton, InsteadOfTabs, scale, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { Stack } from 'expo-router';
import { use, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useHubMissing } from '@/events/connection-watch';
import { ConnectionNotice, titleWithConnection } from '@/navigation/connection-title';
import { TellSideName, useIsInSide } from '@/navigation/details/side';
import { PaneWidth, useContentSize, useHasSidebar } from '@/navigation/layout-store';
import { lettersInHeader } from '@/theme/app-theme';

import { ArtifactsHere } from '../artifacts/artifacts-here';
import { BesideButtons } from '../beside/beside-buttons';
import { openChanges } from '../open-agent';
import { ProjectButton } from '../projects/project-line';

const placeGivesWay = 100;
const roomyFrom = 600;
const lineOfState = scale.lineHeight[2];
const namesFrom = 800;
const forOneButton = scale.size.true + scale.space[2];

export function useIsHeadInHeader(): boolean {
  const isBeside = useIsInSide();
  const inPane = use(PaneWidth) !== undefined;
  return !useHasSidebar() && !inPane && !isBeside;
}

function useIsHeadRoomy(): boolean {
  const { width } = useContentSize();
  const isInHeader = useIsHeadInHeader();
  return !isInHeader && width >= roomyFrom;
}

type TitleProps = {
  readonly title: string;
  readonly label: string;
  readonly state: ReactNode;
  readonly place: string;
  readonly progress: string | undefined;
  readonly open: boolean;
  readonly buttons: number;
  readonly onToggle: () => void;
};

function Title({ title, label, state, place, progress, open, buttons, onToggle }: TitleProps) {
  const { width } = useWindowDimensions();
  const isMissing = useHubMissing();
  const name = (
    <Text
      {...lettersInHeader}
      text="left"
      fontSize="$4"
      fontWeight="600"
      color="$color"
      numberOfLines={1}
    >
      {title}
    </Text>
  );
  return (
    <View
      role="heading"
      aria-level={1}
      width={width - (buttons + 1) * forOneButton - scale.space[4]}
    >
      {isMissing ? (
        <View items="flex-start">
          <FoldHead dense open={open} name={label} onToggle={onToggle}>
            {name}
          </FoldHead>
          <ConnectionNotice />
        </View>
      ) : (
        <FoldHead dense open={open} name={label} onToggle={onToggle}>
          {name}
          <XStack
            items="center"
            columnGap="$2"
            flexWrap="wrap"
            height={lineOfState}
            overflow="hidden"
          >
            <View shrink={0} maxW="100%">
              {state}
            </View>
            <Text
              {...lettersInHeader}
              maxW="100%"
              text="left"
              fontSize="$2"
              color="$textMuted"
              numberOfLines={1}
            >
              {progress ?? place}
            </Text>
          </XStack>
        </FoldHead>
      )}
    </View>
  );
}

function ArtifactsButton() {
  const { count = 0, toReview = 0, isShown = false, show } = use(ArtifactsHere) ?? {};
  if (count === 0) return null;
  const number = toReview > 0 ? String(toReview) : undefined;
  const name = toReview > 0 ? t`Artifacts, ${toReview} to look at` : t`Artifacts`;
  return (
    <Button
      look={isShown ? 'selected' : 'ghost'}
      height="$true"
      minW="$true"
      px="$2"
      icon={<Shapes size="$icon.standard" color="$textMuted" />}
      aria-label={isShown ? t`Back to the conversation` : name}
      onPress={() => show?.(!isShown)}
    >
      {number}
    </Button>
  );
}

type SessionHeadProps = Omit<TitleProps, 'buttons' | 'title'> & {
  readonly session: AgentSession;
  readonly screen: ReactNode;
};

function HeadRow({
  session,
  screen,
  label,
  state,
  place,
  progress,
  open,
  onToggle,
}: SessionHeadProps) {
  const isRoomy = useIsHeadRoomy();
  const isDense = useHasSidebar();
  const isWide = useContentSize().width >= namesFrom;
  const inPane = use(PaneWidth) !== undefined;
  const hasTitleAbove = use(TellSideName) !== undefined || !inPane;
  return (
    <XStack flex={1} items="center" gap="$1" px="$2" bg="$background">
      <View flex={1} minW={0} items="flex-start">
        <View maxW="100%">
          <FoldHead dense open={open} name={label} onToggle={onToggle}>
            <XStack items="center" gap="$3">
              {hasTitleAbove ? null : (
                <Text
                  role="heading"
                  shrink={1}
                  minW={0}
                  fontSize={isDense ? '$2' : '$4'}
                  fontWeight="600"
                  color="$color"
                  numberOfLines={1}
                >
                  {revealHidden(session.title)}
                </Text>
              )}
              <View shrink={hasTitleAbove ? 1 : placeGivesWay} minW={0}>
                {state}
              </View>
              {isWide || (isRoomy && hasTitleAbove) ? (
                <Text
                  shrink={placeGivesWay}
                  minW={0}
                  fontSize="$2"
                  color="$textMuted"
                  numberOfLines={1}
                >
                  {[place, progress].filter(Boolean).join(' · ')}
                </Text>
              ) : null}
            </XStack>
          </FoldHead>
        </View>
      </View>
      {isRoomy ? <ProjectButton session={session} /> : null}
      <ArtifactsButton />
      {screen}
      {session.question ? null : <BesideButtons session={session} />}
    </XStack>
  );
}

export function SessionHead({ session, screen, ...title }: SessionHeadProps) {
  const isInHeader = useIsHeadInHeader();
  const artifacts = use(ArtifactsHere);
  const hasChanges = session.question === undefined;
  const buttons = Number(hasChanges) + Number((artifacts?.count ?? 0) > 0);
  if (!isInHeader) {
    return (
      <>
        <Stack.Screen options={{ headerTitle: titleWithConnection, headerRight: () => null }} />
        <InsteadOfTabs>
          <ArtifactsHere value={artifacts}>
            <HeadRow session={session} screen={screen} {...title} />
          </ArtifactsHere>
        </InsteadOfTabs>
      </>
    );
  }
  return (
    <Stack.Screen
      options={{
        headerTitleAlign: 'left',
        headerTitle: () => (
          <Title {...title} title={revealHidden(session.title)} buttons={buttons} />
        ),
        headerRight: () => (
          <XStack items="center" pr="$1">
            <ArtifactsHere value={artifacts}>
              <ArtifactsButton />
            </ArtifactsHere>
            {hasChanges ? (
              <IconButton
                label={t`Show what changed`}
                icon={FileDiff}
                iconSize="$icon.standard"
                onPress={() => openChanges(session.id)}
              />
            ) : null}
          </XStack>
        ),
      }}
    />
  );
}

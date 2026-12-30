import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FileDiff, Shapes } from '@tamagui/lucide-icons';
import { Button, IconButton, scale, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { Stack } from 'expo-router';
import { use, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { ConnectionLine } from '@/events/connection-line';
import { useHubMissing } from '@/events/connection-watch';
import { titleWithConnection } from '@/navigation/connection-title';
import { useIsInSide } from '@/navigation/details/side';
import { PaneWidth, useHasSidebar } from '@/navigation/layout-store';
import { lettersInHeader } from '@/theme/app-theme';

import { ArtifactsHere } from '../artifacts/artifacts-here';
import { openChanges } from '../open-agent';

const placeGivesWay = 100;
const forOneButton = scale.size.true + scale.space[2];

export function useIsHeadInHeader(): boolean {
  const isBeside = useIsInSide();
  const inPane = use(PaneWidth) !== undefined;
  return !useHasSidebar() && !inPane && !isBeside;
}

type TitleProps = {
  readonly title: string;
  readonly label: string;
  readonly state: ReactNode;
  readonly place: string;
  readonly open: boolean;
  readonly buttons: number;
  readonly onToggle: () => void;
};

function Title({ title, label, state, place, open, buttons, onToggle }: TitleProps) {
  const { width } = useWindowDimensions();
  const isMissing = useHubMissing();
  return (
    <View width={width - (buttons + 1) * forOneButton - scale.space[4]}>
      <FoldHead dense open={open} name={label} onToggle={onToggle}>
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
        {isMissing ? (
          <XStack>
            <ConnectionLine />
          </XStack>
        ) : (
          <XStack items="center" gap="$2">
            {state}
            <Text
              {...lettersInHeader}
              shrink={placeGivesWay}
              minW={0}
              text="left"
              fontSize="$2"
              color="$textMuted"
              numberOfLines={1}
            >
              {place}
            </Text>
          </XStack>
        )}
      </FoldHead>
    </View>
  );
}

function ArtifactsButton() {
  const { count = 0, toReview = 0, isShown = false, show } = use(ArtifactsHere) ?? {};
  if (count === 0) return null;
  const name = toReview > 0 ? t`Artifacts, ${toReview} to look at` : t`Artifacts`;
  return (
    <Button
      look={isShown ? 'selected' : 'ghost'}
      height="$true"
      minW="$true"
      px="$2"
      icon={Shapes}
      aria-label={isShown ? t`Back to the conversation` : name}
      onPress={() => show?.(!isShown)}
    >
      {toReview > 0 ? String(toReview) : undefined}
    </Button>
  );
}

type SessionHeadProps = Omit<TitleProps, 'buttons' | 'title'> & { readonly session: AgentSession };

export function SessionHead({ session, ...title }: SessionHeadProps) {
  const isInHeader = useIsHeadInHeader();
  const artifacts = use(ArtifactsHere);
  const hasChanges = session.question === undefined;
  const buttons = Number(hasChanges) + Number((artifacts?.count ?? 0) > 0);
  if (!isInHeader) {
    return <Stack.Screen options={{ headerTitle: titleWithConnection, headerRight: () => null }} />;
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

import { t } from '@lingui/core/macro';
import type { Node, UnfinishedCode } from '@tsynapse/api';
import { Folder, GitBranch } from '@tamagui/lucide-icons';
import {
  Button,
  endGoesBelow,
  FadeIn,
  Group,
  type MenuItem,
  oneLineOrTwo,
  PlatformIcon,
  Row,
  showMenu,
  SmoothHeight,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { sentence } from '@/features/nodes/capabilities';
import { useTellAnswer } from '@/features/nodes/in-order-of-answers';
import { computerTooOld, hubTooOld } from '@/hub/needs-update';
import { useProblem } from '@/queries/use-problem';
import { useNow } from '@/time/use-now';

import { whoIsOlder } from '../changes/change-queries';
import { revealHidden } from '../text/plain-text';

import { useUnpushed } from './unpushed-queries';
import {
  byRepository,
  keyOf,
  lastPart,
  nameOf,
  shortAnswer,
  whatIsMissing,
  workText,
  type RepositoryWork,
} from './unpushed-words';
import { usePush, type Doing } from './use-push';
import { useWorkMenu } from './use-work-menu';

const shownAtFirst = 5;
const tooOld = { hub: hubTooOld, computer: computerTooOld } as const;

type WorkRowProps = {
  readonly work: UnfinishedCode;
  readonly actions: readonly MenuItem[];
  readonly doing: string | undefined;
};

function WorkRow({ work, actions, doing }: WorkRowProps) {
  const name = nameOf(work);
  const now = useNow();
  return (
    <Row
      icon={work.folder ? Folder : GitBranch}
      title={name}
      titleLines={2}
      detail={doing ?? workText(work, now)}
      actions={actions}
      onPress={(event) => showMenu(name, actions, event)}
    />
  );
}

type RepositoryProps = RepositoryWork & {
  readonly computer: string;
  readonly menuOf: (work: UnfinishedCode) => readonly MenuItem[];
  readonly doing: Doing | undefined;
};

function Repository({ path, work, computer, menuOf, doing }: RepositoryProps) {
  const [all, setAll] = useState(false);
  const name = revealHidden(lastPart(path));
  const shown = all ? work : work.slice(0, shownAtFirst);
  return (
    <YStack gap="$2" role="group" aria-label={t`${name} on ${computer}`}>
      <Text px="$1" fontSize="$2" color="$textMuted" numberOfLines={oneLineOrTwo()}>
        {name}
      </Text>
      <Group>
        {shown.map((one) => (
          <WorkRow
            key={keyOf(one)}
            work={one}
            actions={menuOf(one)}
            doing={doing?.key === keyOf(one) ? doing.text : undefined}
          />
        ))}
      </Group>
      {shown.length < work.length ? (
        <ShowMore
          more={work.length - shown.length}
          of={t`${name} on ${computer}`}
          onPress={() => setAll(true)}
        />
      ) : null}
    </YStack>
  );
}

export function ComputerWork({ node }: { readonly node: Node }) {
  const { data, error, isFetching, refetch } = useUnpushed(node.id);
  const problem = useProblem(error);
  const isHeard = useTellAnswer(node.id, data !== undefined || problem !== undefined);
  const pushing = usePush(node);
  const menuOf = useWorkMenu(node, pushing);
  const older = whoIsOlder(error);
  const said = older ? tooOld[older] : problem ? sentence(problem) : data && whatIsMissing(data);
  const failed = older ? t`Not looked at` : t`No answer`;
  const answer = isFetching ? t`Looking…` : problem ? failed : data && shortAnswer(data);
  if (!isHeard) return null;
  return (
    <YStack gap="$2" role="group" aria-label={node.displayName}>
      <XStack items="center" gap="$2" px="$1" minH="$6">
        <PlatformIcon platform={node.os} />
        <XStack {...endGoesBelow} flex={1} minW={0} items="center" columnGap="$2">
          <Text
            {...textBeforeAnEnd()}
            role="heading"
            fontWeight="600"
            numberOfLines={oneLineOrTwo()}
          >
            {node.displayName}
          </Text>
          {isFetching ? <Waiting /> : null}
          <Text aria-live="polite" fontSize="$2" color="$textMuted">
            {answer}
          </Text>
        </XStack>
      </XStack>
      <SmoothHeight>
        <FadeIn key={data ? 'answered' : problem ? 'failed' : 'asked'}>
          <YStack gap="$4">
            {byRepository(data?.items ?? []).map((repository) => (
              <Repository
                key={repository.path}
                {...repository}
                computer={node.displayName}
                menuOf={menuOf}
                doing={pushing.doing}
              />
            ))}
            {said ? (
              <Text px="$1" fontSize="$2" color="$textMuted">
                {said}
              </Text>
            ) : null}
            {problem && !older && !isFetching ? (
              <Button
                look="outline"
                self="flex-start"
                aria-label={t`Ask ${node.displayName} again`}
                onPress={() => void refetch()}
              >
                {t`Ask again`}
              </Button>
            ) : null}
          </YStack>
        </FadeIn>
      </SmoothHeight>
    </YStack>
  );
}

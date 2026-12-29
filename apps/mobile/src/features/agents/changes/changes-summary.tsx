import { plural, t } from '@lingui/core/macro';
import type {
  AgentFolderChanges,
  AgentSession,
  AgentSessionBranch,
  AgentTurn,
} from '@tsynapse/api';
import { Button, oneLineOrTwo, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { usePanelPlace } from '@/navigation/side-panel/side-panel';
import { useNow } from '@/time/use-now';

import { workplaceName } from '../names';
import { returnToSession } from '../open-agent';
import { isAtWork } from '../opinions/answer-opinions';
import { useOpinions } from '../opinions/opinion-queries';
import { OpinionsMade } from '../opinions/opinion-row';
import { ReviewButton } from '../opinions/review-button';
import { isOpinion } from '../overview/arrange-sessions';
import { BranchLine } from '../publish/branch-line';
import { PublishButton } from '../publish/publish-button';
import { LineCounts } from '../sessions/steps/diff-view';
import { TakeBackButton, WhyNotTakenBack } from '../take-back/take-back-button';

import { countOfFiles } from './counts';
import { aboutRange, leftOutText } from './range-text';
import { type Range } from './ranges';

export type SummaryProps = {
  readonly session: AgentSession;
  readonly changes: AgentFolderChanges;
  readonly computer: string;
  readonly range: Range;
  readonly turns: readonly AgentTurn[];
  readonly inWorktree: boolean;
  readonly branch: AgentSessionBranch | undefined;
  readonly awaitsBranch: boolean;
};

export function ChangesSummary(props: SummaryProps) {
  const { session, changes, computer, range, turns, inWorktree, branch, awaitsBranch } = props;
  const now = useNow();
  const isPanel = usePanelPlace() !== undefined;
  const { added, removed } = changes;
  const place = workplaceName(session);
  const leftOut = leftOutText(changes);
  const opinions = useOpinions(session);
  return (
    <YStack gap="$1" pb="$3">
      <XStack items="center" gap="$2">
        <Text flex={1} minW={0} fontSize="$4" fontWeight="600" numberOfLines={oneLineOrTwo()}>
          {plural(countOfFiles(changes), {
            one: `# file in ${place} on ${computer}`,
            other: `# files in ${place} on ${computer}`,
          })}
        </Text>
        <LineCounts added={added} removed={removed} />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {aboutRange(range, turns, changes, now)}
      </Text>
      {leftOut ? (
        <Text fontSize="$2" color="$textMuted">
          {leftOut}
        </Text>
      ) : null}
      <XStack mt="$1" gap="$2" flexWrap="wrap">
        {isPanel ? null : (
          <Button look="outline" onPress={() => returnToSession(session.id)}>
            {t`Open the session`}
          </Button>
        )}
        <TakeBackButton {...{ session, computer, turns, inWorktree, range }} />
        <PublishButton session={session} computer={computer} branch={branch} />
        {isOpinion(session) ? null : (
          <ReviewButton sessionId={session.id} offered={!opinions.some(isAtWork)} />
        )}
      </XStack>
      <OpinionsMade made={opinions.filter((made) => made.changes)} judgedId={session.id} />
      <WhyNotTakenBack {...{ session, turns, inWorktree, range }} />
      <BranchLine branch={branch} isAwaited={awaitsBranch} computer={computer} session={session} />
    </YStack>
  );
}

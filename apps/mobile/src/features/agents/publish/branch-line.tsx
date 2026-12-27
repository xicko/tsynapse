import { t } from '@lingui/core/macro';
import type { AgentPullRequest, AgentSession, AgentSessionBranch } from '@tsynapse/api';
import { ExternalLink, GitBranch, GitMerge, GitPullRequest } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonRows } from '@tsynapse/ui/show/skeleton-rows';
import { View, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';

import { openPull } from '../open-agent';
import { askToOpen } from '../text/answer/ask-to-open';

import { branchText, helpFor, pullRequestProblem, pullRequestText } from './branch-words';
import { GitHubHelp } from './git-hub-help';

type PullRequestRowProps = {
  readonly pullRequest: AgentPullRequest;
  readonly branch: AgentSessionBranch;
  readonly projectId: string | undefined;
};

function PullRequestRow({ pullRequest, branch, projectId }: PullRequestRowProps) {
  const { number, title, url, state } = pullRequest;
  return (
    <Row
      icon={state === 'merged' ? GitMerge : GitPullRequest}
      title={`#${number} ${revealHidden(title)}`}
      titleLines={2}
      problem={pullRequestProblem(pullRequest)}
      detail={pullRequestText(pullRequest, branch)}
      trailing={projectId ? undefined : <ExternalLink size="$icon.standard" color="$textFaint" />}
      onPress={() => (projectId ? openPull(projectId, number) : void askToOpen(url))}
    />
  );
}

type BranchRowProps = {
  readonly branch: AgentSessionBranch;
  readonly computer: string;
  readonly nodeId: string;
};

function BranchRow({ branch, computer, nodeId }: BranchRowProps) {
  const help = helpFor(branch.pullRequestUnknown, computer);
  return (
    <LinedRow items="flex-start">
      <View shrink={0}>
        <GitBranch size="$icon.large" color="$textMuted" />
      </View>
      <YStack flex={1} minW={0} gap="$0.5">
        {branch.name ? (
          <PlainText code fontSize="$2" numberOfLines={2}>
            {branch.name}
          </PlainText>
        ) : (
          <Text fontSize="$3">{t`On no branch`}</Text>
        )}
        <Text fontSize="$2" color="$textMuted">
          {branchText(branch)}
        </Text>
        <Reveal open={help !== undefined} inGap="$0.5">
          {help ? <GitHubHelp help={help} nodeId={nodeId} /> : null}
        </Reveal>
      </YStack>
    </LinedRow>
  );
}

type BranchLineProps = {
  readonly branch: AgentSessionBranch | undefined;
  readonly isAwaited: boolean;
  readonly computer: string;
  readonly session: AgentSession;
};

export function BranchLine({ branch, isAwaited, computer, session }: BranchLineProps) {
  const isKnown = branch !== undefined && !branch.obstacle;
  return (
    <Reveal open={isKnown || isAwaited} follows inGap="$1">
      {isKnown ? (
        <YStack pt="$2">
          <Group>
            {branch.pullRequest ? (
              <PullRequestRow
                pullRequest={branch.pullRequest}
                branch={branch}
                projectId={session.projectId}
              />
            ) : (
              <BranchRow branch={branch} computer={computer} nodeId={session.nodeId} />
            )}
          </Group>
        </YStack>
      ) : isAwaited ? (
        <View pt="$2">
          <SkeletonRows label={t`Loading the branch…`} rows={1} icon />
        </View>
      ) : null}
    </Reveal>
  );
}

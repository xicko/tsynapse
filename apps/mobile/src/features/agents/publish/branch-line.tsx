import type { AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';
import { ExternalLink, GitBranch, GitMerge, GitPullRequest } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { Text, View, YStack } from 'tamagui';

import { askToOpen } from '../text/answer/ask-to-open';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

import { branchText, helpFor, pullRequestProblem, pullRequestText } from './branch-words';
import { GitHubHelp } from './git-hub-help';

type PullRequestRowProps = {
  readonly pullRequest: AgentPullRequest;
  readonly branch: AgentSessionBranch;
};

function PullRequestRow({ pullRequest, branch }: PullRequestRowProps) {
  const { number, title, url, state } = pullRequest;
  return (
    <Row
      icon={state === 'merged' ? GitMerge : GitPullRequest}
      title={`#${number} ${revealHidden(title)}`}
      titleLines={2}
      problem={pullRequestProblem(pullRequest)}
      detail={pullRequestText(pullRequest, branch)}
      trailing={<ExternalLink size="$icon.standard" color="$textFaint" />}
      onPress={() => void askToOpen(url)}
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
    <XStack gap="$3" px="$4" py="$2.5" borderTopWidth="$line.hairline" borderColor="$borderColor">
      <View shrink={0}>
        <GitBranch size="$icon.large" color="$textMuted" />
      </View>
      <YStack flex={1} minW={0} gap="$0.5">
        {branch.name ? (
          <PlainText code fontSize="$2" numberOfLines={2}>
            {branch.name}
          </PlainText>
        ) : (
          <Text fontSize="$3">On no branch</Text>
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

type BranchLineProps = Omit<BranchRowProps, 'branch'> & {
  readonly branch: AgentSessionBranch | undefined;
};

export function BranchLine({ branch, computer, nodeId }: BranchLineProps) {
  const isKnown = branch !== undefined && !branch.obstacle;
  return (
    <Reveal open={isKnown} follows inGap="$1">
      {isKnown ? (
        <YStack pt="$2">
          <Group>
            {branch.pullRequest ? (
              <PullRequestRow pullRequest={branch.pullRequest} branch={branch} />
            ) : (
              <BranchRow branch={branch} computer={computer} nodeId={nodeId} />
            )}
          </Group>
        </YStack>
      ) : null}
    </Reveal>
  );
}

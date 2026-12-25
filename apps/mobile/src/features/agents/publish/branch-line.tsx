import type { AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';
import { ExternalLink, GitBranch, GitMerge, GitPullRequest } from '@tamagui/lucide-icons';
import { Button, Group, Reveal, Row } from '@tsynapse/ui';
import { Text, View, XStack, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

import { askToOpen } from '../text/answer/ask-to-open';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

import {
  branchText,
  helpFor,
  pullRequestProblem,
  pullRequestText,
  type Help as HelpText,
} from './branch-words';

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
      trailing={<ExternalLink size={18} color="$textFaint" />}
      onPress={() => void askToOpen(url)}
    />
  );
}

function TerminalButton({ nodeId }: { readonly nodeId: string }) {
  const { data: nodes = [] } = useNodes();
  const { openOn, openingOn } = useNewTerminal();
  const host = hostsOf(nodes).find(({ node }) => node.id === nodeId);
  if (!host || host.obstacle) return null;
  return (
    <Button look="outline" busy={openingOn === nodeId} onPress={() => void openOn(host.node)}>
      Open a terminal
    </Button>
  );
}

type HelpProps = { readonly help: HelpText; readonly nodeId: string };

function Help({ help: { text, command, link }, nodeId }: HelpProps) {
  return (
    <YStack gap="$2" pt="$1">
      <Text fontSize="$2" color="$textMuted">
        {text}
      </Text>
      {command ? (
        <PlainText code fontSize="$2">
          {command}
        </PlainText>
      ) : null}
      {command || link ? (
        <XStack gap="$2" flexWrap="wrap">
          {command ? (
            <Button look="outline" onPress={() => void copyText(command, 'Command')}>
              Copy the command
            </Button>
          ) : null}
          {link ? (
            <Button look="outline" onPress={() => void askToOpen(link)}>
              How to install it
            </Button>
          ) : null}
          <TerminalButton nodeId={nodeId} />
        </XStack>
      ) : null}
    </YStack>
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
    <XStack gap="$3" px="$4" py="$2.5" borderTopWidth={1} borderColor="$borderColor">
      <View shrink={0}>
        <GitBranch size={20} color="$textMuted" />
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
          {help ? <Help help={help} nodeId={nodeId} /> : null}
        </Reveal>
      </YStack>
    </XStack>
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

import { t } from '@lingui/core/macro';
import type { AgentWholePullRequest } from '@tsynapse/api';
import { GitMerge } from '@tamagui/lucide-icons';
import { Button, confirm } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { revealHidden } from '@/components/plain-text';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';
import { useItemsOf } from '@/queries/items-of';

import { useComputers } from '../use-computers';

import { isMergeOffered, whatHoldsBack } from './merge-words';
import { useGitHubRefusal, useMerge, type LoadedPullRequest, type PullPlace } from './pull-changes';

type OwnCommand = NonNullable<AgentWholePullRequest['merge']['command']>;

type MergeProps = {
  readonly place: PullPlace;
  readonly pull: LoadedPullRequest;
  readonly old: boolean;
};

type ByCommandProps = Omit<MergeProps, 'pull'> & { readonly command: OwnCommand };

function MergeByCommand({ place, command, old }: ByCommandProps) {
  const { number, nodeId } = place;
  const { line, script, directory } = command;
  const { nameOf, loading } = useComputers();
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { openOn, openingOn } = useNewTerminal();
  const host = hostsOf(nodes).find(({ node, obstacle }) => node.id === nodeId && !obstacle);
  const ask = async () => {
    const where = host
      ? t`It is typed into a terminal on ${nameOf(nodeId)}, and starts when you press Enter there.`
      : t`${nameOf(nodeId)} offers no terminal now, so run it there yourself.`;
    const sure = await confirm({
      title: t`Merge #${number} with the command of this project?`,
      message: [line, t`It runs: ${revealHidden(script)}`, where].join('\n\n'),
      confirmLabel: host ? t`Open the terminal` : t`Copy the command`,
      icon: host ? 'shell' : 'copy',
      because: 'outside',
    });
    if (!sure) return;
    if (host) await openOn(host.node, { directory, typed: line });
    else await copyText(line, t`Command`);
  };
  return (
    <Button
      look="outline"
      icon={GitMerge}
      busy={openingOn === nodeId}
      disabled={loading || old}
      aria-haspopup="dialog"
      onPress={() => void ask()}
    >
      {t`Merge…`}
    </Button>
  );
}

function MergeOnGitHub({ place, pull, old }: MergeProps) {
  const { loading } = useComputers();
  const { askAndMerge, isPending } = useMerge(place, pull);
  const refusal = useGitHubRefusal(pull.mayChange);
  return (
    <Button
      look="outline"
      icon={GitMerge}
      busy={isPending}
      disabled={loading || old || (whatHoldsBack(pull) ?? refusal) !== undefined}
      aria-haspopup="dialog"
      onPress={() => void askAndMerge()}
    >
      {t`Merge…`}
    </Button>
  );
}

export function MergeButton({ place, pull, old }: MergeProps) {
  if (!isMergeOffered(pull)) return null;
  const { command } = pull.merge;
  return command ? (
    <MergeByCommand place={place} command={command} old={old} />
  ) : (
    <MergeOnGitHub place={place} pull={pull} old={old} />
  );
}

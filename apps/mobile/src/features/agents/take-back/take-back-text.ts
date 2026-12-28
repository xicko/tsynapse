import { plural, t } from '@lingui/core/macro';
import type { AgentSession, AgentTakeBack, AgentTurn } from '@tsynapse/api';

import { obstacleText } from '../changes/obstacles';
import type { Range } from '../changes/ranges';
import { isRunning } from '../overview/arrange-sessions';

import { rootOf, type Root } from './what-was-taken-back';

type Told = { readonly title: string; readonly message: string };
export type NextStep = Root & { readonly turn: number };

export function nextStep(
  session: AgentSession,
  turns: readonly AgentTurn[],
  range: Range,
): NextStep | undefined {
  const last = turns.at(-1);
  if (!last?.endedAt || isRunning(session)) return undefined;
  const isShown =
    range.name === 'everything' || (range.name === 'turn' && range.turn === last.number);
  return isShown ? { turn: last.number, ...rootOf(last, turns) } : undefined;
}

export function worksApart({ worktree }: AgentSession, inWorktree: boolean): boolean {
  return worktree ? worktree.directory !== undefined && !worktree.removed : inWorktree;
}

export const whyNot = t`A turn can only be undone in a Git worktree, not in the main folder of a repository.`;

export function wordsFor({ name, isGone }: NextStep) {
  return isGone
    ? {
        title: t`Bring ${name} back`,
        wayBack: t`You can undo it again the same way.`,
        submit: t`Bring back`,
        done: t`The changes of ${name} are back`,
      }
    : {
        title: t`Undo ${name}`,
        wayBack: t`You can bring it back the same way.`,
        submit: t`Undo`,
        done: t`The changes of ${name} were undone`,
      };
}

type OwnObstacle =
  'no_worktree' | 'at_work' | 'shared' | 'not_alone' | 'no_turn' | 'nothing' | 'state_gone';

const told: Readonly<Record<OwnObstacle, Told>> = {
  no_worktree: { title: t`This is the main folder`, message: whyNot },
  at_work: { title: t`The agent works`, message: t`Wait until its turn has ended, or stop it.` },
  shared: {
    title: t`Another agent works there`,
    message: t`It uses the same worktree. Wait until its turn has ended, or stop it.`,
  },
  not_alone: {
    title: t`Another session is open here`,
    message: t`It belongs to the same worktree. Archive it, then look again.`,
  },
  no_turn: { title: t`There is no turn yet`, message: t`The agent has changed nothing here.` },
  nothing: {
    title: t`There is nothing to undo`,
    message: t`The files are as they were before this turn, apart from those that stay.`,
  },
  state_gone: {
    title: t`The old files are missing`,
    message: t`The computer no longer has everything that this turn replaced.`,
  },
};

const isOwn = (obstacle: string): obstacle is OwnObstacle => obstacle in told;

export function whyItStays(obstacle: NonNullable<AgentTakeBack['obstacle']>): Told {
  return isOwn(obstacle) ? told[obstacle] : obstacleText(obstacle);
}

export const reasons: Readonly<Record<AgentTakeBack['stays'][number]['reason'], string>> = {
  large: t`Too large to be kept`,
  nested: t`In a repository of its own`,
  changed_later: t`Changed again after the turn`,
  in_the_way: t`Something else is at its place`,
};

export const whatHappens: Readonly<Record<AgentTakeBack['files'][number]['kind'], string>> = {
  create: t`Is restored`,
  change: t`Is as before`,
  delete: t`Is deleted`,
  move: t`Is moved back`,
};

export function filesChange({ files, unlisted }: AgentTakeBack): string {
  const count = files.length + unlisted;
  return plural(count, { one: '# file changes', other: '# files change' });
}

export function othersStay({ arrived = 0 }: AgentTakeBack): string | undefined {
  if (arrived === 0) return undefined;
  return plural(arrived, {
    one: '# file from commits made elsewhere stays.',
    other: '# files from commits made elsewhere stay.',
  });
}

function stayingCommits(commits: number, pushed: number): string {
  if (pushed === 0) return plural(commits, { one: '# commit stays.', other: '# commits stay.' });
  if (pushed === commits) {
    return plural(commits, {
      one: '# commit stays, and is pushed.',
      other: '# commits stay, and are pushed.',
    });
  }
  return plural(commits, {
    one: `# commit stays, ${pushed} pushed.`,
    other: `# commits stay, ${pushed} pushed.`,
  });
}

export function commitsStay({ commits, pushed }: AgentTakeBack): string | undefined {
  if (commits === 0) return undefined;
  return `${stayingCommits(commits, pushed)} ${t`The next commit takes the changes out again.`}`;
}

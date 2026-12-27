import { plural, t } from '@lingui/core/macro';
import type { TmuxSession, TmuxWindow } from '@tsynapse/api';

import { providerName } from '@/features/agents/names';
import { revealHidden } from '@/features/agents/text/plain-text';
import { firstInAList } from '@/sentences/in-a-list';
import { timeAgo } from '@/time/format-time';

const shells = new Set([
  'ash',
  'bash',
  'csh',
  'dash',
  'elvish',
  'fish',
  'ksh',
  'nu',
  'sh',
  'tcsh',
  'xonsh',
  'zsh',
]);
const mostNamed = 3;
export const notAnswering = t`not answering`;
const decoration = /^[^\p{L}\p{N}\s]{1,3}\s+(?=\S)/u;

export function sessionTitle(session: Pick<TmuxSession, 'name'>): string {
  return revealHidden(session.name) || 'tmux';
}

export function agentTitle(title: string | undefined): string {
  return revealHidden((title ?? '').replace(decoration, '')).trim();
}

function programsIn(windows: readonly TmuxWindow[]): readonly string[] {
  const running = windows.flatMap(({ running, agents }) => [
    ...agents.map(({ name }) => providerName(name)),
    ...(running && !shells.has(running) ? [providerName(running)] : []),
  ]);
  return [...new Set(running)].map(revealHidden);
}

export function sessionDetails(session: TmuxSession, now: number): string {
  const { windows, activeAt, attached, terminalIds } = session;
  return [
    firstInAList(programsIn(windows), mostNamed),
    plural({ count: windows.length }, { one: '# window', other: '# windows' }),
    timeAgo(activeAt, now),
    terminalIds.length > 0 ? t`open in a terminal` : '',
    attached > 0 ? t`open on another screen` : '',
  ]
    .filter(Boolean)
    .join(' · ');
}

export function whatEnds(session: TmuxSession | undefined, computer: string): string {
  const programs = programsIn(session?.windows ?? []);
  if (programs.length === 0) return t`Everything that still runs in it on ${computer} is ended.`;
  const names = firstInAList(programs, mostNamed);
  return plural(
    { count: programs.length },
    {
      one: `${names} runs in it on ${computer} and is ended.`,
      other: `${names} run in it on ${computer} and are ended.`,
    },
  );
}

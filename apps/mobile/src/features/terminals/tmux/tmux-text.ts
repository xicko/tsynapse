import type { TmuxSession, TmuxWindow } from '@tsynapse/api';

import { providerName } from '@/features/agents/names';
import { revealHidden } from '@/features/agents/text/plain-text';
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
export const notAnswering = 'not answering';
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

function inWords(names: readonly string[]): string {
  const named = names.slice(0, mostNamed);
  const more = names.length - named.length;
  const all = more > 0 ? [...named, `${more} more`] : named;
  const last = all.at(-1) ?? '';
  return all.length > 1 ? `${all.slice(0, -1).join(', ')} and ${last}` : last;
}

const countOf = (windows: readonly TmuxWindow[]) =>
  windows.length === 1 ? '1 window' : `${windows.length} windows`;

export function sessionDetails(session: TmuxSession, now: number): string {
  const { windows, activeAt, attached, terminalIds } = session;
  return [
    inWords(programsIn(windows)),
    countOf(windows),
    timeAgo(activeAt, now),
    terminalIds.length > 0 ? 'open in a terminal' : '',
    attached > 0 ? 'open on another screen' : '',
  ]
    .filter(Boolean)
    .join(' · ');
}

export function whatEnds(session: TmuxSession | undefined, computer: string): string {
  const programs = programsIn(session?.windows ?? []);
  if (programs.length === 0) return `Everything that still runs in it on ${computer} is ended.`;
  return `${inWords(programs)} ${programs.length === 1 ? 'runs' : 'run'} in it on ${computer} and ${programs.length === 1 ? 'is' : 'are'} ended.`;
}

import { plural, t } from '@lingui/core/macro';
import type { AgentFolderChanges, AgentTurn } from '@tsynapse/api';

import { clockOf, fullTime } from '@/time/format-time';

import { filesText } from './counts';
import { nameOfTurn, turnIn, type Range } from './ranges';

const unchanged = t`The folder is as it was when the session began.`;

export function nameOfRange(
  range: Range,
  turns: readonly AgentTurn[],
  lastLook: number | undefined,
): string {
  switch (range.name) {
    case 'everything':
      return t`Everything`;
    case 'after':
      return range.turn === lastLook ? t`Since you last looked` : t`After turn ${range.turn}`;
    case 'turn': {
      const turn = turnIn(range, turns);
      return turn ? nameOfTurn(turn) : t`Turn ${range.turn}`;
    }
  }
}

function timesOf({ beganAt, endedAt }: AgentTurn, now: number): string {
  const began = fullTime(beganAt, now);
  if (!endedAt) return t`since ${began}`;
  const ended = clockOf(new Date(endedAt));
  return t`${began} to ${ended}`;
}

export function aboutRange(
  range: Range,
  turns: readonly AgentTurn[],
  { since }: AgentFolderChanges,
  now: number,
): string {
  const from = since ? fullTime(since, now) : t`the start`;
  const turn = turnIn(range, turns);
  if (range.name === 'after') {
    const { turn: number } = range;
    return t`What is different since turn ${number} ended, ${from}, also what you or another program changed there. Press a line to comment on it.`;
  }
  if (!turn) {
    return t`Everything that is different since ${from}, also what you or another program changed there. Press a line to comment on it.`;
  }
  const during = nameOfTurn(turn).toLowerCase();
  const times = timesOf(turn, now);
  return t`What changed during ${during}, ${times}, also what you or another program changed there. Press a line to comment on it.`;
}

export function leftOutText({ leftOut = 0 }: AgentFolderChanges): string | undefined {
  if (leftOut === 0) return undefined;
  return plural(leftOut, {
    one: '# file from commits made elsewhere is left out.',
    other: '# files from commits made elsewhere are left out.',
  });
}

type Nothing = { readonly title: string; readonly message: string };

export function nothingIn(range: Range, changes: AgentFolderChanges): Nothing {
  const leftOut = leftOutText(changes);
  if (leftOut) return { title: t`Nothing else is different`, message: leftOut };
  switch (range.name) {
    case 'everything':
      return { title: t`Nothing is different`, message: unchanged };
    case 'after':
      return {
        title: t`Nothing is different`,
        message: t`The folder is as it was after turn ${range.turn}.`,
      };
    case 'turn':
      return {
        title: t`This turn changed nothing`,
        message: t`The files of the folder are the same after it.`,
      };
  }
}

export function detailOfTurn(turn: AgentTurn, now: number): string {
  const { files, added, removed, endedAt } = turn;
  if (!endedAt) return t`Goes on now`;
  const time = fullTime(endedAt, now);
  if (files === 0) return t`Changed nothing · ${time}`;
  const lines = `+${added.toLocaleString('en')} −${removed.toLocaleString('en')}`;
  return `${filesText(files)}, ${lines} · ${time}`;
}

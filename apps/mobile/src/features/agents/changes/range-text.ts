import { plural } from '@lingui/core/macro';
import type { AgentFolderChanges, AgentTurn } from '@tsynapse/api';

import { clockOf, fullTime } from '@/time/format-time';

import { filesText } from './counts';
import { nameOfTurn, turnIn, type Range } from './ranges';

const unchanged = 'The folder is as it was when the session began.';

export function nameOfRange(
  range: Range,
  turns: readonly AgentTurn[],
  lastLook: number | undefined,
): string {
  switch (range.name) {
    case 'everything':
      return 'Everything';
    case 'after':
      return range.turn === lastLook ? 'Since you last looked' : `After turn ${range.turn}`;
    case 'turn': {
      const turn = turnIn(range, turns);
      return turn ? nameOfTurn(turn) : `Turn ${range.turn}`;
    }
  }
}

function timesOf({ beganAt, endedAt }: AgentTurn, now: number): string {
  const began = fullTime(beganAt, now);
  return endedAt ? `${began} to ${clockOf(new Date(endedAt))}` : `since ${began}`;
}

export function aboutRange(
  range: Range,
  turns: readonly AgentTurn[],
  { since }: AgentFolderChanges,
  now: number,
): string {
  const others = 'also what you or another program changed there';
  const hint = 'Press a line to comment on it.';
  const from = since ? fullTime(since, now) : 'the start';
  const turn = turnIn(range, turns);
  if (range.name === 'after') {
    return `What is different since turn ${range.turn} ended, ${from}, ${others}. ${hint}`;
  }
  return turn
    ? `What changed during ${nameOfTurn(turn).toLowerCase()}, ${timesOf(turn, now)}, ${others}. ${hint}`
    : `Everything that is different since ${from}, ${others}. ${hint}`;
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
  if (leftOut) return { title: 'Nothing else is different', message: leftOut };
  switch (range.name) {
    case 'everything':
      return { title: 'Nothing is different', message: unchanged };
    case 'after':
      return {
        title: 'Nothing is different',
        message: `The folder is as it was after turn ${range.turn}.`,
      };
    case 'turn':
      return {
        title: 'This turn changed nothing',
        message: 'The files of the folder are the same after it.',
      };
  }
}

export function detailOfTurn(turn: AgentTurn, now: number): string {
  const { files, added, removed, endedAt } = turn;
  if (!endedAt) return 'Goes on now';
  const time = fullTime(endedAt, now);
  if (files === 0) return `Changed nothing · ${time}`;
  const lines = `+${added.toLocaleString('en')} −${removed.toLocaleString('en')}`;
  return `${filesText(files)}, ${lines} · ${time}`;
}

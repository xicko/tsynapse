import { plural, t } from '@lingui/core/macro';
import type { BackupKeeper, BackupState } from '@tsynapse/api';

import {
  clockInZone,
  clockOf,
  clockTime,
  dayName,
  daysBetween,
  deviceTimeZone,
  timeUntil,
} from '@/time/format-time';

const day = 24 * 60 * 60 * 1_000;
const late = 1.5 * day;

export type Fact = { readonly detail: string; readonly problem?: string | undefined };

export function whenOf(at: string, now: number): string {
  const time = new Date(at);
  if (daysBetween(time, now) > 1) return clockTime(at, now);
  return [dayName(at, now), clockOf(time)].join(', ');
}

function problemOf(state: BackupState, now: number): string | undefined {
  const { enabled, last, problem, lostFiles, damagedFiles } = state;
  if (problem) return problem.reason;
  if (enabled && last && now - Date.parse(last.createdAt) > late) {
    return t`There was no good backup for more than 36 hours.`;
  }
  if (lostFiles > 0) {
    return plural(lostFiles, {
      one: '# file on the hub is missing or damaged, so no new backup has it.',
      other: '# files on the hub are missing or damaged, so no new backup has them.',
    });
  }
  return damagedFiles > 0
    ? plural(damagedFiles, {
        one: '# saved file was damaged. The next backup saves it again.',
        other: '# saved files were damaged. The next backup saves them again.',
      })
    : undefined;
}

export function lastBackup(state: BackupState, now: number): Fact {
  const { enabled, last, running, nextAt } = state;
  const made = last && whenOf(last.createdAt, now);
  const parts = [made ? t`${made}, checked` : t`None yet`];
  if (running) parts.push(t`Making one now`);
  else if (!enabled) parts.push(t`Automatic backups are off`);
  else if (nextAt && !last) {
    const soon = timeUntil(nextAt, now);
    parts.push(t`The first one is made ${soon}`);
  }
  return { detail: parts.join('. '), problem: problemOf(state, now) };
}

function keeperProblem({ copies }: BackupState): string | undefined {
  const [latest] = copies.keepers;
  if (!latest) return undefined;
  const { name, problem } = latest;
  const reason = problem && `${name}: ${problem}`;
  if (!copies.late) return reason;
  return [t`There was no copy for more than 7 days.`, reason ?? t`Turn on ${name}.`].join(' ');
}

function copyOf({ copiedAt, connected, name }: BackupKeeper, now: number): string {
  const made = copiedAt && whenOf(copiedAt, now);
  if (made) return t`${made} on ${name}`;
  return connected
    ? t`None yet. ${name} makes the first one`
    : t`None yet. ${name} makes the first one when it is on`;
}

export function lastCopy(state: BackupState, now: number): Fact {
  const [latest] = state.copies.keepers;
  if (!latest) return { detail: t`None. One broken disk loses everything.` };
  return { detail: copyOf(latest, now), problem: keeperProblem(state) };
}

export const hourOf = (time: string): number => Number(time.slice(0, 2));

export function hourName(hour: number): string {
  return `${String(hour).padStart(2, '0')}:00`;
}

export function isInThisZone({ timeZone }: Pick<BackupState, 'timeZone'>, now: number): boolean {
  const at = new Date(now).toISOString();
  return clockInZone(at, timeZone) === clockInZone(at, deviceTimeZone());
}

export function choicesOf({ enabled, hour, timeZone, kept }: BackupState, now: number): string {
  if (!enabled) return t`Off`;
  const time = hourName(hour);
  return isInThisZone({ timeZone }, now)
    ? t`Every day at ${time}, keeps ${kept}`
    : t`Every day at ${time} in ${timeZone}, keeps ${kept}`;
}

export function withCurrent(choices: readonly number[], current: number): readonly number[] {
  return choices.includes(current) ? choices : [...choices, current].sort((a, b) => a - b);
}

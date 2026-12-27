import type { BackupKeeper, BackupState } from '@tsynapse/api';

import { clockInZone, clockTime, dayName, deviceTimeZone, timeUntil } from '@/time/format-time';

const day = 24 * 60 * 60 * 1_000;
const late = 1.5 * day;

export type Fact = { readonly detail: string; readonly problem?: string | undefined };

const counted = (count: number, one: string, many: string) =>
  count === 1 ? `1 ${one}` : `${count} ${many}`;

export function whenOf(at: string, now: number): string {
  const name = dayName(at, now);
  return name === 'Today' || name === 'Yesterday'
    ? `${name}, ${clockTime(at, Date.parse(at))}`
    : clockTime(at, now);
}

function problemOf(state: BackupState, now: number): string | undefined {
  const { enabled, last, problem, lostFiles, damagedFiles } = state;
  if (problem) return problem.reason;
  if (enabled && last && now - Date.parse(last.createdAt) > late) {
    return 'There was no good backup for more than 36 hours.';
  }
  if (lostFiles > 0) {
    return `${counted(lostFiles, 'file on the hub is', 'files on the hub are')} missing or damaged, so no new backup has them.`;
  }
  return damagedFiles > 0
    ? `${counted(damagedFiles, 'saved file was', 'saved files were')} damaged. The next backup saves them again.`
    : undefined;
}

export function lastBackup(state: BackupState, now: number): Fact {
  const { enabled, last, running, nextAt } = state;
  const parts = [last ? `${whenOf(last.createdAt, now)}, checked` : 'None yet'];
  if (running) parts.push('Making one now');
  else if (!enabled) parts.push('Automatic backups are off');
  else if (nextAt && !last) parts.push(`The first one is made ${timeUntil(nextAt, now)}`);
  return { detail: parts.join('. '), problem: problemOf(state, now) };
}

function keeperProblem({ copies }: BackupState): string | undefined {
  const [latest] = copies.keepers;
  if (!latest) return undefined;
  const reason = latest.problem && `${latest.name}: ${latest.problem}`;
  if (!copies.late) return reason;
  return `There was no copy for more than 7 days. ${reason ?? `Turn on ${latest.name}.`}`;
}

function firstCopy({ connected, name }: BackupKeeper): string {
  return connected ? `${name} makes the first one` : `${name} makes the first one when it is on`;
}

export function lastCopy(state: BackupState, now: number): Fact {
  const [latest] = state.copies.keepers;
  if (!latest) return { detail: 'None. The backups are lost when the disk of the hub breaks.' };
  const { copiedAt, name } = latest;
  return {
    detail: copiedAt ? `${whenOf(copiedAt, now)} on ${name}` : `None yet. ${firstCopy(latest)}`,
    problem: keeperProblem(state),
  };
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
  if (!enabled) return 'Off';
  const zone = isInThisZone({ timeZone }, now) ? '' : ` in ${timeZone}`;
  return `Every night at ${hourName(hour)}${zone}, keeps ${kept}`;
}

export function withCurrent(choices: readonly number[], current: number): readonly number[] {
  return choices.includes(current) ? choices : [...choices, current].sort((a, b) => a - b);
}

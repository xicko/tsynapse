import type { Note } from '@tsynapse/api';

import { dayName } from '@/time/format-time';

import type { WaitingNote } from './waiting/waiting-store';

const longestPause = 30 * 60 * 1_000;

type DayRow = { readonly key: string; readonly day: string };
export type WaitingNoteRow = {
  readonly key: string;
  readonly waiting: WaitingNote;
  readonly endsRun: boolean;
};
type StoredNoteRow = {
  readonly key: string;
  readonly note: Note;
  readonly startsRun: boolean;
  readonly endsRun: boolean;
};

export type NoteListRow = DayRow | WaitingNoteRow | StoredNoteRow;

export function waitingRows(waiting: readonly WaitingNote[]): readonly WaitingNoteRow[] {
  return waiting
    .map((note, index) => {
      const newer = waiting[index + 1];
      return { key: note.id, waiting: note, endsRun: !newer || newer.problem !== undefined };
    })
    .reverse();
}

const onlyNewerArrived = (newer: Note, older: Note) =>
  older.recipientId !== undefined && !older.deliveredAt && newer.deliveredAt !== undefined;

const nothingSent: ReadonlyMap<string, string> = new Map();

export function noteRows(
  notes: readonly Note[],
  now: number,
  sentAs = nothingSent,
): readonly NoteListRow[] {
  const dayOf = ({ createdAt }: Note) => dayName(createdAt, now);
  const together = (newer: Note | undefined, older: Note | undefined) =>
    newer !== undefined &&
    older !== undefined &&
    newer.deviceId === older.deviceId &&
    dayOf(newer) === dayOf(older) &&
    !onlyNewerArrived(newer, older) &&
    Date.parse(newer.createdAt) - Date.parse(older.createdAt) <= longestPause;

  return notes.flatMap((note, index): NoteListRow[] => {
    const older = notes[index + 1];
    const day = dayOf(note);
    const row = {
      key: sentAs.get(note.id) ?? note.id,
      note,
      startsRun: !together(note, older),
      endsRun: !together(notes[index - 1], note),
    };
    const startsDay = older === undefined || dayOf(older) !== day;
    return startsDay ? [row, { key: `day:${day}`, day }] : [row];
  });
}

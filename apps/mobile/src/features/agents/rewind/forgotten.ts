import type { AgentSession } from '@tsynapse/api';

import type { TimelineRow } from '../sessions/timeline-rows';

type Parts = NonNullable<AgentSession['rewound']>;
export type Part = Parts[number];

export type ForgottenHead = {
  readonly kind: 'forgotten';
  readonly key: string;
  readonly part: Part;
  readonly isOpen: boolean;
  readonly events: TimelineRow['events'];
};

type ForgottenEnd = {
  readonly kind: 'forgottenEnd';
  readonly key: string;
  readonly events: readonly [];
};

export type FoldedRow = TimelineRow | ForgottenHead | ForgottenEnd;

export const partOf = (parts: Parts, sequence: number): Part | undefined =>
  parts.find(({ from, through }) => from <= sequence && sequence <= through);

const keyOf = ({ from }: Part) => `rewound:${from.toString()}`;

export const foldId = (sessionId: string, part: Part) => `${sessionId}:${keyOf(part)}`;

function partsOfRows(rows: readonly TimelineRow[], parts: Parts): readonly (Part | undefined)[] {
  const found: (Part | undefined)[] = [];
  for (const row of rows) {
    const [first] = row.events;
    const belongsToTheLast = row.kind === 'answer' && !first;
    found.push(first ? partOf(parts, first.sequence) : belongsToTheLast ? found.at(-1) : undefined);
  }
  return found.map((part, index) => {
    const isBetween = rows[index]?.kind === 'news' && found[index - 1] === found[index + 1];
    return isBetween ? found[index - 1] : part;
  });
}

export function foldForgotten(
  rows: readonly TimelineRow[],
  parts: Parts,
  isOpen: (part: Part) => boolean,
): readonly FoldedRow[] {
  if (parts.length === 0) return rows;
  const partOfRow = partsOfRows(rows, parts);
  const headOf = (part: Part): ForgottenHead => {
    const open = isOpen(part);
    const folded = open ? [] : rows.filter((_, index) => partOfRow[index] === part);
    return {
      kind: 'forgotten',
      key: keyOf(part),
      part,
      isOpen: open,
      events: folded.flatMap(({ events }) => events),
    };
  };
  return rows.flatMap<FoldedRow>((row, index) => {
    const part = partOfRow[index];
    if (!part) return [row];
    const head = partOfRow[index - 1] === part ? [] : [headOf(part)];
    if (!isOpen(part)) return head;
    const isLast = partOfRow[index + 1] !== part;
    const end = { kind: 'forgottenEnd', key: `${keyOf(part)}:end`, events: [] } as const;
    return [...head, row, ...(isLast ? [end] : [])];
  });
}

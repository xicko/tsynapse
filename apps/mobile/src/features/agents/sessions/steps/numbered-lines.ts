import { t } from '@lingui/core/macro';

import { kindOf, shownLine, type DiffRun } from './diff-runs';

export type Side = 'new' | 'old';

export type LinePlace = { readonly side: Side; readonly line: number };

export type NumberedLine = DiffRun & {
  readonly place?: LinePlace;
  readonly content: string;
};

const start = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

export function numberedLines(diff: string): readonly NumberedLine[] {
  const lines: NumberedLine[] = [];
  let older = 0;
  let newer = 0;
  for (const line of diff.split('\n')) {
    const kind = kindOf(line);
    const drawn = { kind, text: shownLine(kind, line), lines: 1, content: line.slice(1) };
    if (kind === 'place') {
      const found = start.exec(line);
      older = Number(found?.[1] ?? 0);
      newer = Number(found?.[2] ?? 0);
      lines.push(drawn);
      continue;
    }
    if (kind === 'note' || (older === 0 && newer === 0)) {
      lines.push(drawn);
      continue;
    }
    const place: LinePlace =
      kind === 'removed' ? { side: 'old', line: older } : { side: 'new', line: newer };
    if (kind !== 'added') older += 1;
    if (kind !== 'removed') newer += 1;
    lines.push({ ...drawn, place });
  }
  return lines;
}

export function isSamePlace(one: LinePlace | undefined, other: LinePlace | undefined): boolean {
  return one !== undefined && one.side === other?.side && one.line === other.line;
}

export function lineName({ side, line }: LinePlace): string {
  return side === 'old' ? t`line ${line}, removed` : t`line ${line}`;
}

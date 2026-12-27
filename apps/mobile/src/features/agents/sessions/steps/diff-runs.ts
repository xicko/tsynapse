import { t } from '@lingui/core/macro';
export type DiffRunKind = 'added' | 'removed' | 'same' | 'note' | 'place';

export type DiffRun = {
  readonly kind: DiffRunKind;
  readonly text: string;
  readonly lines: number;
};

const mostLinesInARun = 40;
const place = /^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

export function kindOf(line: string): DiffRunKind {
  if (line.startsWith('@@')) return 'place';
  if (line.startsWith('+')) return 'added';
  if (line.startsWith('-')) return 'removed';
  return line.startsWith('\\') ? 'note' : 'same';
}

export function shownLine(kind: DiffRunKind, line: string): string {
  switch (kind) {
    case 'place': {
      const from = place.exec(line)?.[1];
      return from === undefined
        ? t`Somewhere in the file`
        : t`Line ${{ line: Number(from).toString() }}`;
    }
    case 'added':
      return `+ ${line.slice(1)}`;
    case 'removed':
      return `− ${line.slice(1)}`;
    case 'note':
      return line.slice(1).trim();
    case 'same':
      return `  ${line.slice(1)}`;
  }
}

export function diffRuns(diff: string): readonly DiffRun[] {
  const runs: { kind: DiffRunKind; lines: string[] }[] = [];
  for (const line of diff.split('\n')) {
    const kind = kindOf(line);
    const last = runs.at(-1);
    const goesOn = last?.kind === kind && kind !== 'place' && last.lines.length < mostLinesInARun;
    if (goesOn) last.lines.push(shownLine(kind, line));
    else runs.push({ kind, lines: [shownLine(kind, line)] });
  }
  return runs.map(({ kind, lines }) => ({ kind, text: lines.join('\n'), lines: lines.length }));
}

export function firstRuns<Run extends DiffRun>(runs: readonly Run[], lines: number) {
  let count = 0;
  const end = runs.findIndex((run) => {
    count += run.lines;
    return count > lines;
  });
  const shown = end === -1 ? runs : runs.slice(0, Math.max(end, 1));
  const left = runs.slice(shown.length).reduce((sum, run) => sum + run.lines, 0);
  return { shown, left };
}

export type MovingRow<Row> = {
  readonly key: string;
  readonly row: Row;
  readonly moves?: 'in' | 'here' | 'out';
};

const mostAtOnce = 12;

function firstPlace(count: number, isEnough: (place: number) => boolean): number {
  let low = 0;
  let high = count;
  while (low < high) {
    const middle = Math.floor((low + high) / 2);
    if (isEnough(middle)) high = middle;
    else low = middle + 1;
  }
  return low;
}

function longestOrdered(places: readonly number[]): ReadonlySet<number> {
  const ends: number[] = [];
  const before: number[] = [];
  places.forEach((place, index) => {
    const at = firstPlace(ends.length, (end) => (places[ends[end] ?? 0] ?? 0) >= place);
    before.push(at === 0 ? -1 : (ends[at - 1] ?? -1));
    ends[at] = index;
  });
  const kept = new Set<number>();
  for (let index = ends.at(-1) ?? -1; index >= 0; index = before[index] ?? -1) kept.add(index);
  return kept;
}

function keptKeys(before: readonly string[], after: readonly string[]): ReadonlySet<string> {
  const places = new Map(before.map((key, place) => [key, place]));
  const common = after.filter((key) => places.has(key));
  const ordered = longestOrdered(common.map((key) => places.get(key) ?? 0));
  return new Set(common.filter((_, index) => ordered.has(index)));
}

export function settledRows<Row>(rows: readonly MovingRow<Row>[]): readonly MovingRow<Row>[] {
  return rows
    .filter(({ moves }) => moves !== 'out')
    .map((row) => (row.moves === 'in' ? { ...row, moves: 'here' } : row));
}

export function movedRows<Row>(
  before: readonly MovingRow<Row>[],
  after: readonly MovingRow<Row>[],
  isClosed: (key: string) => boolean = () => false,
): readonly MovingRow<Row>[] {
  const there = before.filter(({ moves }) => moves !== 'out');
  const kept = keptKeys(
    there.map(({ key }) => key),
    after.map(({ key }) => key),
  );
  const leaving = there.filter(({ key }) => !kept.has(key) && !isClosed(key));
  const lastKept = after.findLastIndex(({ key }) => kept.has(key));
  const coming = after.filter(({ key }, index) => !kept.has(key) && index < lastKept);
  if (kept.size === 0 || leaving.length + coming.length > mostAtOnce) return after;

  const rows: MovingRow<Row>[] = [];
  let next = 0;
  const comes = new Set(coming.map(({ key }) => key));
  const addUntil = (key: string | undefined) => {
    for (let row = after[next]; row && row.key !== key; row = after[next]) {
      rows.push(comes.has(row.key) ? { ...row, moves: 'in' } : row);
      next += 1;
    }
  };
  for (const row of there) {
    if (kept.has(row.key)) {
      addUntil(row.key);
      const now = after[next];
      if (now) rows.push(row.moves ? { ...now, moves: row.moves } : now);
      next += 1;
    } else if (!isClosed(row.key)) {
      rows.push({ ...row, key: `${row.key} leaves`, moves: 'out' });
    }
  }
  addUntil(undefined);
  return rows;
}

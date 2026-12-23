export type RowIds = readonly string[];

export type Chosen = {
  readonly ids: ReadonlySet<string>;
  readonly anchor: string | undefined;
  readonly beforeReach: ReadonlySet<string>;
};

const noIds: ReadonlySet<string> = new Set();

export const noneChosen: Chosen = { ids: noIds, anchor: undefined, beforeReach: noIds };

export const isChosen = ({ ids }: Chosen, row: RowIds) => row.every((id) => ids.has(id));

export const chosenIn = ({ ids }: Chosen, rows: readonly RowIds[]) =>
  rows.flat().filter((id) => ids.has(id));

export function turn(chosen: Chosen, row: RowIds): Chosen {
  const ids = isChosen(chosen, row)
    ? new Set([...chosen.ids].filter((id) => !row.includes(id)))
    : new Set([...chosen.ids, ...row]);
  return { ids, anchor: row[0], beforeReach: ids };
}

export function reach(chosen: Chosen, rows: readonly RowIds[], row: RowIds): Chosen {
  const { anchor, beforeReach } = chosen;
  const from = rows.findIndex((ids) => anchor !== undefined && ids.includes(anchor));
  const to = rows.findIndex(([first]) => first === row[0]);
  if (from === -1 || to === -1) return turn(chosen, row);
  const between = rows.slice(Math.min(from, to), Math.max(from, to) + 1).flat();
  return { anchor, beforeReach, ids: new Set([...beforeReach, ...between]) };
}

export function chooseAll(rows: readonly RowIds[]): Chosen {
  const ids = new Set(rows.flat());
  return { ids, anchor: rows[0]?.[0], beforeReach: noIds };
}

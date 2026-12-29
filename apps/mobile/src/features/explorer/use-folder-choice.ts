import { useState } from 'react';

import { useSelection, type Selection } from '@/selection/use-selection';

import type { ChosenEntries, Entry, FolderWish } from './provider';
import { joined, keyOf } from './spot';

export const mostChosen = 1_000;

type FolderShown = {
  readonly wish: FolderWish;
  readonly entries: readonly Entry[];
  readonly total: number;
  readonly mark: string | undefined;
  readonly hasMore: boolean;
};

type Whole = { readonly shown: string; readonly except: ReadonlySet<string> };

export type FolderChoice = {
  readonly selection: Selection;
  readonly wanted: () => ChosenEntries | undefined;
};

const none: ReadonlySet<string> = new Set();
const shownBy = ({ spot, hidden, search }: FolderWish) => [keyOf(spot), hidden, search].join(' ');

function turned(except: ReadonlySet<string>, name: string): ReadonlySet<string> {
  const without = new Set(except);
  if (!without.delete(name)) without.add(name);
  return without;
}

export function useFolderChoice(folder: FolderShown): FolderChoice {
  const { wish, entries, total, mark, hasMore } = folder;
  const { spot, hidden, search } = wish;
  const names = entries.map(({ name }) => name);
  const some = useSelection(names.map((name) => [name]));
  const shown = shownBy(wish);
  const [whole, setWhole] = useState<Whole>();
  const except = whole?.shown === shown && mark !== undefined ? whole.except : undefined;

  const allOf = (left: ReadonlySet<string>): ChosenEntries | undefined => {
    if (mark === undefined || left.size > mostChosen) return undefined;
    const asked = { hidden, ...(search ? { search } : {}) };
    const { placeId, path } = spot;
    return { allIn: { placeId, path, ...asked, except: [...left], mark } };
  };
  const chooseWhole = (left: ReadonlySet<string>) =>
    setWhole(left.size < total ? { shown, except: left } : undefined);

  if (except === undefined) {
    const { ids } = some;
    const isTooMany = ids.length > mostChosen;
    return {
      selection: {
        ...some,
        hasAll: some.hasAll && !hasMore,
        chooseAll: hasMore && mark !== undefined ? () => chooseWhole(none) : some.chooseAll,
      },
      wanted: () => {
        if (isTooMany && hasMore) return undefined;
        if (isTooMany) return allOf(new Set(names.filter((name) => !ids.includes(name))));
        return {
          items: ids.map((name) => ({ placeId: spot.placeId, path: joined(spot.path, name) })),
        };
      },
    };
  }

  const turnRow = ([name]: readonly string[]) => {
    if (name !== undefined) chooseWhole(turned(except, name));
  };
  return {
    selection: {
      ids: names.filter((name) => !except.has(name)),
      count: total - except.size,
      choosing: true,
      hasAll: except.size === 0,
      isChosen: ([name]) => name !== undefined && !except.has(name),
      choose: turnRow,
      takesPress: (_, row) => {
        turnRow(row);
        return true;
      },
      chooseAll: () => chooseWhole(none),
      clear: () => {
        some.clear();
        setWhole(undefined);
      },
    },
    wanted: () => allOf(except),
  };
}

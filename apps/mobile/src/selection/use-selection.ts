import { useState } from 'react';

import {
  chooseAll,
  chosenIn,
  isChosen,
  noneChosen,
  reach,
  turn,
  type Chosen,
  type RowIds,
} from './chosen';
import { heldKeys } from './held-keys';

export type Selection = {
  readonly ids: RowIds;
  readonly count: number;
  readonly choosing: boolean;
  readonly hasAll: boolean;
  readonly isChosen: (row: RowIds) => boolean | undefined;
  readonly choose: (row: RowIds) => void;
  readonly takesPress: (event: unknown, row: RowIds) => boolean;
  readonly chooseAll: () => void;
  readonly clear: () => void;
};

function startingFrom(shownRow: RowIds | undefined, pressed: RowIds): Chosen {
  if (!shownRow || shownRow[0] === pressed[0]) return noneChosen;
  return turn(noneChosen, shownRow);
}

export function useSelection(rows: readonly RowIds[], shown?: string): Selection {
  const [chosen, setChosen] = useState(noneChosen);
  const ids = chosenIn(chosen, rows);
  const choosing = ids.length > 0;

  const takesPress = (event: unknown, row: RowIds) => {
    const { adds, reaches } = heldKeys(event);
    if (!choosing && !adds && !reaches) return false;
    const shownRow = rows.find((of) => shown !== undefined && of.includes(shown));
    const before = choosing ? chosen : startingFrom(shownRow, row);
    setChosen(reaches ? reach(before, rows, row) : turn(before, row));
    return true;
  };

  return {
    ids,
    count: ids.length,
    choosing,
    hasAll: ids.length === rows.flat().length,
    isChosen: (row) => (choosing ? isChosen(chosen, row) : undefined),
    choose: (row) => setChosen(turn(choosing ? chosen : noneChosen, row)),
    takesPress,
    chooseAll: () => setChosen(chooseAll(rows)),
    clear: () => setChosen(noneChosen),
  };
}

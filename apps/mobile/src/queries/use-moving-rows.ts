import { motion } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { useReducedMotion } from 'react-native-reanimated';

import { movedRows, settledRows, type MovingRow } from './moving-rows';

const untilSettled = motion.standard + 60;
const none: ReadonlySet<string> = new Set();

type RowsOptions<Row> = {
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly listId?: string;
  readonly still?: boolean;
};

type Drawn<Row> = {
  readonly listId: string;
  readonly keys: string;
  readonly rows: readonly MovingRow<Row>[];
};

type MovingRows<Row> = {
  readonly rows: readonly MovingRow<Row>[];
  readonly markClosed: (key: string) => void;
};

export function useMovingRows<Row>({
  rows,
  keyOf,
  listId = '',
  still = false,
}: RowsOptions<Row>): MovingRows<Row> {
  const isCalm = useReducedMotion();
  const now = rows.map((row): MovingRow<Row> => ({ key: keyOf(row), row }));
  const keys = now.map(({ key }) => key).join('\n');
  const [drawn, setDrawn] = useState<Drawn<Row>>({ listId, keys, rows: now });
  const [closed, setClosed] = useState(none);

  if (drawn.keys !== keys || drawn.listId !== listId) {
    const moves = drawn.listId === listId && !isCalm && !still;
    const next = moves ? movedRows(drawn.rows, now, (key) => closed.has(key)) : now;
    setDrawn({ listId, keys, rows: next });
    if (closed.size > 0) setClosed(none);
  }

  const isMoving = drawn.rows.some(({ moves }) => moves === 'in' || moves === 'out');
  useEffect(() => {
    if (!isMoving) return undefined;
    const settle = () => setDrawn((before) => ({ ...before, rows: settledRows(before.rows) }));
    const timer = setTimeout(settle, untilSettled);
    return () => clearTimeout(timer);
  }, [isMoving, keys]);

  const fresh = new Map(now.map(({ key, row }) => [key, row]));
  return {
    rows: drawn.rows.map((entry) => ({ ...entry, row: fresh.get(entry.key) ?? entry.row })),
    markClosed: (key) => setClosed((before) => new Set([...before, key])),
  };
}

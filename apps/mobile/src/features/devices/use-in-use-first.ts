import type { Device } from '@tsynapse/api';
import { useEffect, useState } from 'react';

import { useDevices } from './devices-queries';

type Known = { readonly id: string };
type AtFirst = { readonly order: readonly string[]; readonly inUse: readonly string[] };

const longestWait = 400;
const nobody: readonly string[] = [];

const isUsed = ({ inUseSince }: Device) => inUseSince !== undefined;

export function useInUseFirst<Item extends Known>(items: readonly Item[], areAllThere = true) {
  const { data: devices, isStale } = useDevices();
  const [atFirst, setAtFirst] = useState<AtFirst>();
  const [isLate, setIsLate] = useState(false);
  const isSettled = atFirst !== undefined;

  useEffect(() => {
    if (isSettled) return undefined;
    const timer = setTimeout(() => setIsLate(true), longestWait);
    return () => clearTimeout(timer);
  }, [isSettled]);

  if (!isSettled && (isLate || (areAllThere && devices && !isStale))) {
    const shown = items.map(({ id }) => id);
    const used = new Set(isLate ? [] : devices?.filter(isUsed).map(({ id }) => id));
    const inUse = shown.filter((id) => used.has(id));
    setAtFirst({ inUse, order: [...inUse, ...shown.filter((id) => !used.has(id))] });
  }
  const { order, inUse } = atFirst ?? { order: nobody, inUse: nobody };
  return {
    inUse,
    inOrder: [
      ...order.flatMap((id) => items.find((item) => item.id === id) ?? []),
      ...items.filter(({ id }) => !order.includes(id)),
    ],
  };
}

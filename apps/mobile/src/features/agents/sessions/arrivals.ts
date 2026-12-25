const few = 3;
const mayStillEnter = 600;

export type Arrivals = {
  readonly newIn: (keys: readonly string[]) => readonly string[];
  readonly saw: (keys: readonly string[]) => void;
  readonly isEntering: (key: string) => boolean;
  readonly entered: (key: string) => void;
};

export function createArrivals(): Arrivals {
  const known = new Set<string>();
  const entering = new Map<string, number>();

  function newIn(keys: readonly string[]): readonly string[] {
    if (known.size === 0) return [];
    const last = keys.findLastIndex((key) => known.has(key));
    const added = keys.slice(last + 1);
    return added.length > few ? [] : added;
  }

  return {
    newIn,
    saw: (keys) => {
      for (const key of newIn(keys)) entering.set(key, Date.now());
      for (const key of keys) known.add(key);
    },
    isEntering: (key) => {
      const since = entering.get(key);
      return since !== undefined && Date.now() - since < mayStillEnter;
    },
    entered: (key) => void entering.delete(key),
  };
}

import { useEffect, useState } from 'react';

export type Listed<Value extends string = string> = {
  readonly value: Value;
  readonly label: string;
  readonly detail?: string | undefined;
  readonly foundBy?: string | undefined;
};

export type ListedSource<Value extends string = string> =
  readonly Listed<Value>[] | (() => Promise<readonly Listed<Value>[]>);

export function nameOfListed<Value extends string>(source: ListedSource<Value>, value: Value) {
  if (typeof source === 'function') return value;
  return source.find((one) => one.value === value)?.label ?? value;
}

type Loaded = readonly Listed[] | 'failed' | undefined;

export function useListed(source: ListedSource) {
  const [loaded, setLoaded] = useState<Loaded>(typeof source === 'function' ? undefined : source);
  const [tries, setTries] = useState(0);
  useEffect(() => {
    if (typeof source !== 'function') return undefined;
    let isHere = true;
    const keep = (found: Loaded) => {
      if (isHere) setLoaded(found);
    };
    source().then(keep, () => keep('failed'));
    return () => {
      isHere = false;
    };
  }, [source, tries]);
  return {
    loaded,
    retry: () => {
      setLoaded(undefined);
      setTries((before) => before + 1);
    },
  };
}

export function chosenFirst(all: readonly Listed[], chosen: readonly string[]): readonly Listed[] {
  if (chosen.length === 0) return all;
  const first = chosen.map(
    (value) => all.find((one) => one.value === value) ?? { value, label: value },
  );
  return [...first, ...all.filter(({ value }) => !chosen.includes(value))];
}

import { useEffect, useId, useSyncExternalStore } from 'react';

export function shownOnTop<Shown>(whenMoved: (shown: Shown) => Shown | undefined) {
  const listeners = new Set<() => void>();
  let hosts: readonly string[] = [];
  let current: Shown | undefined;

  const show = (next: Shown | undefined): void => {
    current = next;
    for (const listener of listeners) listener();
  };
  const subscribe = (listener: () => void) => {
    listeners.add(listener);
    return () => listeners.delete(listener);
  };
  const moveTo = (next: readonly string[]): void => {
    hosts = next;
    show(current === undefined || hosts.length === 0 ? undefined : whenMoved(current));
  };

  function useOnTop(): Shown | undefined {
    const host = useId();
    useEffect(() => {
      moveTo([...hosts, host]);
      return () => moveTo(hosts.filter((other) => other !== host));
    }, [host]);
    return useSyncExternalStore(
      subscribe,
      () => (hosts.at(-1) === host ? current : undefined),
      () => undefined,
    );
  }

  return { show, shown: () => current, useOnTop };
}

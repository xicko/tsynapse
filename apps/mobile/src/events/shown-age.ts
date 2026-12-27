import { createContext, use, useEffect, useId } from 'react';
import { create } from 'zustand';

const useAgesStore = create<Readonly<Record<string, number>>>(() => ({}));

export const PageIsShown = createContext(true);

export function useTellAge(updatedAt: number | undefined): void {
  const id = useId();
  const isShown = use(PageIsShown);

  useEffect(() => {
    if (!isShown || !updatedAt) return undefined;
    useAgesStore.setState({ [id]: updatedAt });
    return () => useAgesStore.setState(({ [id]: _, ...others }) => others, true);
  }, [id, isShown, updatedAt]);
}

export function useShownAge(): number | undefined {
  return useAgesStore((ages) => {
    const all = Object.values(ages);
    return all.length > 0 ? Math.min(...all) : undefined;
  });
}

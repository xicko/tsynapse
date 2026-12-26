import { createContext, use, useEffect, useId } from 'react';
import { create } from 'zustand';

const useAges = create<Readonly<Record<string, number>>>(() => ({}));

export const PageIsShown = createContext(true);

export function useTellAge(updatedAt: number | undefined): void {
  const id = useId();
  const isShown = use(PageIsShown);

  useEffect(() => {
    if (!isShown || !updatedAt) return undefined;
    useAges.setState({ [id]: updatedAt });
    return () => useAges.setState(({ [id]: _, ...others }) => others, true);
  }, [id, isShown, updatedAt]);
}

export function useShownAge(): number | undefined {
  return useAges((ages) => {
    const all = Object.values(ages);
    return all.length > 0 ? Math.min(...all) : undefined;
  });
}

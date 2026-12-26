import { usePathname } from 'expo-router';
import { useEffect } from 'react';
import { create } from 'zustand';

export const overviewPage = '/agents';
const notYetKnown = `${overviewPage}/`;

const usePartStore = create(() => ({ page: notYetKnown }));

export function useTellPart(page: string): void {
  useEffect(() => {
    usePartStore.setState({ page });
    return () => usePartStore.setState({ page: notYetKnown });
  }, [page]);
}

export function usePageOnScreen(): string {
  const pathname = usePathname();
  const page = usePartStore((state) => state.page);
  return pathname === overviewPage ? page : pathname;
}

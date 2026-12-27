import { useGlobalSearchParams, usePathname } from 'expo-router';
import { useEffect } from 'react';
import { create } from 'zustand';

export const overviewPage = '/agents';
const anotherPart = `${overviewPage}/`;

const usePartStore = create<Readonly<Record<string, string | undefined>>>(() => ({}));

export function useTellPart(page: string, pathname = overviewPage): void {
  useEffect(() => {
    usePartStore.setState({ [pathname]: page });
    return () => usePartStore.setState({ [pathname]: undefined });
  }, [page, pathname]);
}

export function usePageOnScreen(): string {
  const pathname = usePathname();
  const page = usePartStore((state) => state[pathname]);
  return page ?? (pathname === overviewPage ? notYetKnown : pathname);
}

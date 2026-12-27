import { useGlobalSearchParams, usePathname } from 'expo-router';
import { useEffect } from 'react';
import { create } from 'zustand';

export const overviewPage = '/agents';
const anotherPart = `${overviewPage}/`;

type Parts = Readonly<Record<string, string | undefined>>;

const usePartStore = create<Parts>(() => ({}));

export function useTellPart(page: string, pathname = overviewPage): void {
  useEffect(() => {
    usePartStore.setState({ [pathname]: page });
    return () => usePartStore.setState({ [pathname]: undefined });
  }, [page, pathname]);
}

export function usePageOnScreen(): string {
  const pathname = usePathname();
  const { tab } = useGlobalSearchParams();
  const page = usePartStore((state) => state[pathname]);
  if (page !== undefined || pathname !== overviewPage) return page ?? pathname;
  return tab === undefined ? overviewPage : anotherPart;
}

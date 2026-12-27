import { useGlobalSearchParams, usePathname } from 'expo-router';
import { useEffect } from 'react';
import { create } from 'zustand';

export const overviewPage = '/agents';
const anotherPart = `${overviewPage}/`;

type PartState = { readonly page: string | undefined };

const usePartStore = create<PartState>(() => ({ page: undefined }));

export function useTellPart(page: string): void {
  useEffect(() => {
    usePartStore.setState({ page });
    return () => usePartStore.setState({ page: undefined });
  }, [page]);
}

export function usePageOnScreen(): string {
  const pathname = usePathname();
  const { tab } = useGlobalSearchParams();
  const page = usePartStore((state) => state.page);
  if (pathname !== overviewPage) return pathname;
  return page ?? (tab === undefined ? overviewPage : anotherPart);
}

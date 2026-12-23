import { useRouter } from 'expo-router';
import { useEffect, type ReactElement } from 'react';

import { useHasDetails } from '../layout-store';

type BesideListProps = {
  readonly list: '/devices' | '/crons';
  readonly itemId: string;
  readonly children: ReactElement;
};

function MoveBesideList({ list, itemId }: Omit<BesideListProps, 'children'>) {
  const router = useRouter();
  useEffect(
    () => router.dismissTo({ pathname: list, params: { show: itemId } }),
    [router, list, itemId],
  );
  return null;
}

export function BesideList({ list, itemId, children }: BesideListProps) {
  return useHasDetails() ? <MoveBesideList list={list} itemId={itemId} /> : children;
}

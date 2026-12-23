import { useRouter } from 'expo-router';
import { useEffect, type ReactElement } from 'react';

import { useHasDetails } from '../layout-store';
import type { ShownAs } from './shown-item';

type BesideListProps = {
  readonly list: '/devices' | '/crons' | '/agents';
  readonly itemId: string;
  readonly as?: ShownAs;
  readonly children: ReactElement;
};

function MoveBesideList({ list, itemId, as = 'show' }: Omit<BesideListProps, 'children'>) {
  const router = useRouter();
  useEffect(
    () => router.dismissTo({ pathname: list, params: { [as]: itemId } }),
    [router, list, itemId, as],
  );
  return null;
}

export function BesideList({ children, ...place }: BesideListProps) {
  return useHasDetails() ? <MoveBesideList {...place} /> : children;
}

import { useRouter } from 'expo-router';
import { useEffect, type ReactElement } from 'react';

import { useHasDetails } from '../layout-store';
import type { ShownAs } from './shown-item';

type BesideListProps = {
  readonly list: '/devices' | '/crons' | '/agents' | '/storage';
  readonly itemId: string;
  readonly as?: ShownAs;
  readonly within?: string;
  readonly tab?: string | undefined;
  readonly children: ReactElement;
};

function MoveBesideList({
  list,
  itemId,
  as = 'show',
  within,
  tab,
}: Omit<BesideListProps, 'children'>) {
  const router = useRouter();
  useEffect(
    () =>
      router.dismissTo({
        pathname: list,
        params: {
          ...(within ? { show: within } : {}),
          ...(tab ? { tab } : {}),
          [as]: itemId,
        },
      }),
    [router, list, itemId, as, within, tab],
  );
  return null;
}

export function BesideList({ children, ...place }: BesideListProps) {
  return useHasDetails() ? <MoveBesideList {...place} /> : children;
}

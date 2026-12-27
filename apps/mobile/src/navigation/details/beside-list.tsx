import { useRouter } from 'expo-router';
import { useEffect, type ReactElement } from 'react';

import { useHasDetails } from '../layout-store';
import type { ShownAs } from './shown-item';

type BesideListProps = {
  readonly list:
    '/devices' | '/crons' | '/agents' | '/storage' | '/message' | '/settings/components';
  readonly itemId: string;
  readonly as?: ShownAs;
  readonly within?: string;
  readonly tab?: string | undefined;
  readonly view?: string | undefined;
  readonly alsoShown?: (itemId: string) => Readonly<Record<string, string>>;
  readonly children: ReactElement;
};

export function MoveBesideList({
  list,
  itemId,
  as = 'show',
  within,
  tab,
  view,
  alsoShown,
}: Omit<BesideListProps, 'children'>) {
  const router = useRouter();
  useEffect(
    () =>
      router.dismissTo({
        pathname: list,
        params: {
          ...(within ? { show: within } : {}),
          ...(tab ? { tab } : {}),
          ...(view ? { view } : {}),
          [as]: itemId,
          ...alsoShown?.(itemId),
        },
      }),
    [router, list, itemId, as, within, tab, view, alsoShown],
  );
  return null;
}

export function BesideList({ children, ...place }: BesideListProps) {
  return useHasDetails() ? <MoveBesideList {...place} /> : children;
}

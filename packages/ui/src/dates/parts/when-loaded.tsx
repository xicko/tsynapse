import { lazy, Suspense, type ComponentType } from 'react';

import { LoadingState } from '../../components/states';

export function whenLoaded<Props extends object>(load: () => Promise<ComponentType<Props>>) {
  const Loaded = lazy(async () => ({ default: await load() }));
  return function WhenLoaded(props: Props) {
    return (
      <Suspense fallback={<LoadingState message="Loading…" />}>
        <Loaded {...props} />
      </Suspense>
    );
  };
}

import { t } from '@lingui/core/macro';
import { lazy, Suspense, type ComponentType, type ReactNode } from 'react';

import { LoadingState } from './states';

export function whenLoaded<Props extends object>(
  load: () => Promise<ComponentType<Props>>,
  insteadOf: (props: Props) => ReactNode = () => <LoadingState message={t`Loading…`} />,
) {
  const Loaded = lazy(async () => ({ default: await load() }));
  return function WhenLoaded(props: Props) {
    return (
      <Suspense fallback={insteadOf(props)}>
        <Loaded {...props} />
      </Suspense>
    );
  };
}

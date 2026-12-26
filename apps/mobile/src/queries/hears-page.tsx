import { HearsFailures } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';

import { abovePages, hearFailure, type PageParts } from './missing-parts';

type HearsPageProps = { readonly parts?: PageParts; readonly children: ReactNode };

export function HearsPage({ parts = abovePages, children }: HearsPageProps) {
  const [hear] = useState(() => (id: string) => hearFailure(parts, id));
  return <HearsFailures onSaid={hear}>{children}</HearsFailures>;
}

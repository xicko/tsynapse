import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';

const least = oneOff(480, 'in less, the parts that stay in place leave nothing to read');

const page = { display: 'flex', flexDirection: 'column', minHeight: 0 } as const;
const windowOfPage = { ...page, flex: 1, overflowX: 'hidden', overflowY: 'auto' } as const;
const wholePage = { ...page, flex: `1 0 ${least}px`, overflow: 'hidden' } as const;

export function LeastHeight({ children }: { readonly children: ReactNode }) {
  return (
    <div style={windowOfPage}>
      <div style={wholePage}>{children}</div>
    </div>
  );
}

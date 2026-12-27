import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';

const lowestThatFits = oneOff(400, 'pnpm check:scrolling keeps the pages whole down to this');
const roomToRead = oneOff(480, 'in less, the parts that stay in place leave nothing to read');

const page = { display: 'flex', flexDirection: 'column', minHeight: 0 } as const;
const windowOfPage = { ...page, flex: 1, overflowX: 'hidden', overflowY: 'auto' } as const;
const wholePage = { ...page, overflow: 'hidden' } as const;

export function LeastHeight({ children }: { readonly children: ReactNode }) {
  const { height } = useWindowDimensions();
  const least = height < lowestThatFits ? roomToRead : 0;
  return (
    <div style={windowOfPage}>
      <div style={{ ...wholePage, flex: `1 0 ${least}px` }}>{children}</div>
    </div>
  );
}

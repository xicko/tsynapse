import { oneOff } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';

const lowestThatFits = oneOff(400, 'pnpm check:scrolling keeps the pages whole down to this');
const roomToRead = oneOff(640, 'in less, the parts that stay in place leave nothing to read');
const roomForAPrompt = oneOff(280, 'a head, two rows of keys and some lines of a terminal');

const page = { display: 'flex', flexDirection: 'column', minHeight: 0 } as const;
const windowOfPage = { ...page, flex: 1, overflowX: 'hidden', overflowY: 'auto' } as const;
const wholePage = { ...page, overflow: 'hidden' } as const;

export function LeastHeight({ children }: { readonly children: ReactNode }) {
  const { height } = useWindowDimensions();
  const room = usePathname().startsWith('/terminal') ? roomForAPrompt : roomToRead;
  const least = height < lowestThatFits ? room : 0;
  return (
    <div style={windowOfPage}>
      <div style={{ ...wholePage, flex: `1 0 ${least}px` }}>{children}</div>
    </div>
  );
}

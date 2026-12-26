import { Reveal } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { useHasSidebar } from './layout-store';
import { TabBar } from './tab-bar';

export function BottomBar(props: ComponentProps<typeof TabBar>) {
  return (
    <Reveal open={!useHasSidebar()}>
      <TabBar {...props} />
    </Reveal>
  );
}

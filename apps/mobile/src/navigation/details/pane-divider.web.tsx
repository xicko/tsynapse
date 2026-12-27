import { t } from '@lingui/core/macro';
import { useLayoutStore } from '../layout-store';

import type { DividedWidth } from './divided-width';
import { DividerLine } from './divider-line';

const looks = {
  listWidth: { label: t`Width of the list`, towardsEnd: 1 },
  panelWidth: { label: t`Width of the panel`, towardsEnd: -1 },
} as const;

export function PaneDivider({ of, width, least, most }: DividedWidth) {
  const setWidth = useLayoutStore((state) => state.setWidth);
  const keepWidth = useLayoutStore((state) => state.keepWidth);
  return (
    <DividerLine
      {...looks[of]}
      orientation="vertical"
      value={width}
      least={least}
      most={most}
      onMove={(wanted) => setWidth(of, wanted)}
      onDone={() => keepWidth(of)}
      onReset={() => {
        setWidth(of, undefined);
        keepWidth(of);
      }}
    />
  );
}

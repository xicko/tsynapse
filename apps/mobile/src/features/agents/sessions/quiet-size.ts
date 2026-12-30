import { scale } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { useHasSidebar } from '@/navigation/layout-store';

export type QuietSize = {
  readonly isDesk: boolean;
  readonly side: number;
  readonly reach: { readonly hitSlop?: number };
};

const sizeOf = (isDesk: boolean): QuietSize => {
  const side = isDesk ? scale.size[6] : scale.size[7];
  const reach = Platform.OS === 'web' ? {} : { hitSlop: (scale.size.true - side) / 2 };
  return { isDesk, side, reach };
};

const onDesk = sizeOf(true);
const onPhone = sizeOf(false);

export const useQuietSize = () => (useHasSidebar() ? onDesk : onPhone);

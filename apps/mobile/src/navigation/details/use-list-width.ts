import { useWindowDimensions } from 'react-native';

import { pageWidth, useContentSize, useLayoutStore, usePageWidth } from '../layout-store';
import type { DividedWidth } from './divided-width';

const roomyFrom = 1600;
const usual = 380;
const roomy = 440;
const least = 300;
const widest = 640;
export const leastForDetails = 400;

const hasRoomForTwo = (page: number) => page - least >= 2 * leastForDetails;

export const fitsTwo = () => hasRoomForTwo(pageWidth());
export const useFitsTwo = () => hasRoomForTwo(usePageWidth());

export function useListWidth(sides: 1 | 2 = 1): DividedWidth {
  const window = useWindowDimensions();
  const content = useContentSize();
  const chosen = useLayoutStore((state) => state.listWidth);
  const most = Math.max(least, Math.min(widest, content.width - sides * leastForDetails));
  const wanted = chosen ?? (window.width >= roomyFrom ? roomy : usual);
  return { of: 'listWidth', width: Math.min(most, Math.max(least, wanted)), least, most };
}

import { useWindowDimensions } from 'react-native';

import { pageWidth, useContentSize, useLayoutStore, usePageWidth } from '../layout-store';
import type { DividedWidth } from './divided-width';

const roomyFrom = 1600;
const usual = 380;
const roomy = 440;
const slimUsual = 288;
const slimRoomy = 320;
const least = 260;
const widest = 640;
export const leastForDetails = 400;

const hasRoomForTwo = (page: number) => page - least >= 2 * leastForDetails;

export const fitsTwo = () => hasRoomForTwo(pageWidth());
export const useFitsTwo = () => hasRoomForTwo(usePageWidth());

export function useListWidth(sides: 1 | 2 = 1, isSlim = false): DividedWidth {
  const window = useWindowDimensions();
  const content = useContentSize();
  const chosen = useLayoutStore((state) => state.listWidth);
  const most = Math.max(least, Math.min(widest, content.width - sides * leastForDetails));
  const isRoomy = window.width >= roomyFrom;
  const own = isSlim ? (isRoomy ? slimRoomy : slimUsual) : isRoomy ? roomy : usual;
  const wanted = chosen ?? own;
  return { of: 'listWidth', width: Math.min(most, Math.max(least, wanted)), least, most };
}

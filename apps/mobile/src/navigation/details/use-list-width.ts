import { useWindowDimensions } from 'react-native';

import { useContentSize, useLayoutStore } from '../layout-store';

const roomyFrom = 1600;
const usual = 380;
const roomy = 440;
const least = 300;
const widest = 640;
const leastForDetails = 400;

export type ListWidth = {
  readonly width: number;
  readonly least: number;
  readonly most: number;
};

export function useListWidth(): ListWidth {
  const window = useWindowDimensions();
  const content = useContentSize();
  const chosen = useLayoutStore((state) => state.listWidth);
  const most = Math.max(least, Math.min(widest, content.width - leastForDetails));
  const wanted = chosen ?? (window.width >= roomyFrom ? roomy : usual);
  return { width: Math.min(most, Math.max(least, wanted)), least, most };
}

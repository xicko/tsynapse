import type { DividedWidth } from '../details/divided-width';
import { useContentSize, useLayoutStore } from '../layout-store';

const least = 320;
const leastBeside = 320;

export type PanelWidth = DividedWidth & { readonly covers: boolean };

export function usePanelWidth(): PanelWidth {
  const { width: room } = useContentSize();
  const chosen = useLayoutStore((state) => state.panelWidth);
  const most = room - leastBeside;
  const covers = most < least;
  const wanted = Math.min(most, Math.max(least, chosen ?? Math.round(room / 2)));
  return { of: 'panelWidth', width: covers ? room : wanted, least, most, covers };
}

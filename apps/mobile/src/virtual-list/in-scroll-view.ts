import {
  observeElementRect,
  type VirtualItem,
  type Virtualizer,
  type VirtualizerOptions,
} from '@tanstack/react-virtual';

type List = Virtualizer<HTMLElement, HTMLElement>;
type Options = VirtualizerOptions<HTMLElement, HTMLElement>;

const isShown = ({ scrollElement }: List) => (scrollElement?.clientHeight ?? 0) > 0;
const heightOf = (row: HTMLElement) => row.getBoundingClientRect().height;

export const observeWhileShown: Options['observeElementRect'] = (list, tell) =>
  observeElementRect(list, (rect) => {
    if (rect.height > 0) tell(rect);
  });

export const measureWhileShown: Options['measureElement'] = (row, entry, list) => {
  const index = list.indexFromElement(row);
  const known = list.itemSizeCache.get(list.options.getItemKey(index));
  if (!isShown(list)) return known ?? list.options.estimateSize(index);
  return entry?.borderBoxSize[0]?.blockSize ?? known ?? heightOf(row);
};

export const scrollInScrollView: Options['scrollToFn'] = (offset, { adjustments = 0 }, list) => {
  if (list.scrollElement) list.scrollElement.scrollTop = offset + adjustments;
};

export function pushesWhatIsRead({ key, start, end }: VirtualItem, _: number, list: List): boolean {
  const offset = list.scrollOffset ?? 0;
  return list.itemSizeCache.has(key) ? end <= offset : start < offset;
}

export function measureNewRows(list: List): void {
  if (!isShown(list)) return;
  for (const [key, row] of list.elementsCache) {
    if (row.isConnected && !list.itemSizeCache.has(key)) {
      list.resizeItem(list.indexFromElement(row), heightOf(row));
    }
  }
}

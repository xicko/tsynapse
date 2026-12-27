import { scale } from '@tsynapse/ui';
import { createContext, use } from 'react';
import { Dimensions, useWindowDimensions } from 'react-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

const sidebarFrom = 700;
const namesFrom = 1080;
const detailsFrom = 1080;
export const railWidth = scale.size[9];
export const sidebarWidth = 232;

export type ChosenWidth = 'listWidth' | 'panelWidth';
type Chosen = ChosenWidth | 'leftShare';

type LayoutState = {
  readonly collapsed: boolean;
  readonly toggleSidebar: () => void;
  readonly listWidth: number | undefined;
  readonly panelWidth: number | undefined;
  readonly leftShare: number | undefined;
  readonly setWidth: (of: Chosen, width: number | undefined) => void;
  readonly keepWidth: (of: Chosen) => void;
};

export const useLayoutStore = create<LayoutState>((set, get) => ({
  collapsed: storage.getBoolean(storageKeys.sidebarCollapsed) ?? false,
  toggleSidebar: () => {
    const collapsed = !get().collapsed;
    storage.set(storageKeys.sidebarCollapsed, collapsed);
    set({ collapsed });
  },
  listWidth: storage.getNumber(storageKeys.listWidth),
  panelWidth: storage.getNumber(storageKeys.panelWidth),
  leftShare: storage.getNumber(storageKeys.leftShare),
  setWidth: (of, width) => set({ [of]: width }),
  keepWidth: (of) => {
    const width = get()[of];
    if (width === undefined) storage.delete(storageKeys[of]);
    else storage.set(storageKeys[of], width);
  },
}));

export function useHasSidebar(): boolean {
  return useWindowDimensions().width >= sidebarFrom;
}

export const hasDetails = () => Dimensions.get('window').width >= detailsFrom;

export function useHasDetails(): boolean {
  return useWindowDimensions().width >= detailsFrom;
}

export function useSidebar() {
  const { width } = useWindowDimensions();
  const collapsed = useLayoutStore((state) => state.collapsed);
  const canOpen = width >= namesFrom;
  const open = canOpen && !collapsed;
  return { canOpen, open, width: open ? sidebarWidth : railWidth };
}

export const PaneWidth = createContext<number | undefined>(undefined);

function pageWidthIn(window: number, collapsed: boolean): number {
  if (window < sidebarFrom) return window;
  return window - (window < namesFrom || collapsed ? railWidth : sidebarWidth);
}

export const pageWidth = () =>
  pageWidthIn(Dimensions.get('window').width, useLayoutStore.getState().collapsed);

export function usePageWidth(): number {
  const { width } = useWindowDimensions();
  return pageWidthIn(
    width,
    useLayoutStore((state) => state.collapsed),
  );
}

export function useContentSize(): { readonly width: number; readonly height: number } {
  const page = usePageWidth();
  return { width: use(PaneWidth) ?? page, height: useWindowDimensions().height };
}

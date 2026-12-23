import { createContext, use } from 'react';
import { Dimensions, useWindowDimensions } from 'react-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

export const sidebarFrom = 700;
export const namesFrom = 1080;
export const detailsFrom = 1080;
export const railWidth = 64;
export const sidebarWidth = 232;

type LayoutState = {
  readonly collapsed: boolean;
  readonly toggleSidebar: () => void;
  readonly listWidth: number | undefined;
  readonly setListWidth: (width: number | undefined) => void;
  readonly keepListWidth: () => void;
};

export const useLayoutStore = create<LayoutState>((set, get) => ({
  collapsed: storage.getBoolean(storageKeys.sidebarCollapsed) ?? false,
  toggleSidebar: () => {
    const collapsed = !get().collapsed;
    storage.set(storageKeys.sidebarCollapsed, collapsed);
    set({ collapsed });
  },
  listWidth: storage.getNumber(storageKeys.listWidth),
  setListWidth: (listWidth) => set({ listWidth }),
  keepListWidth: () => {
    const { listWidth } = get();
    if (listWidth === undefined) storage.delete(storageKeys.listWidth);
    else storage.set(storageKeys.listWidth, listWidth);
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

export function useContentSize(): { readonly width: number; readonly height: number } {
  const { width, height } = useWindowDimensions();
  const sidebar = useSidebar();
  const page = useHasSidebar() ? width - sidebar.width : width;
  return { width: use(PaneWidth) ?? page, height };
}

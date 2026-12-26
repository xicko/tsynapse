import { create } from 'zustand';

export type Ids = readonly string[];
export type Hidden = { readonly list: string; readonly ids: Ids };

export const useHiddenStore = create<{ readonly hidden: readonly Hidden[] }>(() => ({
  hidden: [],
}));

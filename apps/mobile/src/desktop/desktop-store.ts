import { create } from 'zustand';

import type { DesktopState } from './desktop-shell';

type DesktopStore = { readonly state: DesktopState | undefined };

export const useDesktopStore = create<DesktopStore>(() => ({ state: undefined }));

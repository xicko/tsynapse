import { create } from 'zustand';

type RemoteState = {
  readonly deviceId: string | null;
  readonly selectDevice: (deviceId: string) => void;
};

export const useRemoteStore = create<RemoteState>((set) => ({
  deviceId: null,
  selectDevice: (deviceId) => set({ deviceId }),
}));

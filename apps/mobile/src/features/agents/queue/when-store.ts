import type { AgentMessageInputBody } from '@tsynapse/api';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

export type When = NonNullable<AgentMessageInputBody['when']>;

type WhenState = { readonly wanted: When; readonly choose: (when: When) => void };

export function savedWhen(): When {
  return storage.getString(storageKeys.agentsWhen) === 'after_turn' ? 'after_turn' : 'now';
}

export const useWhenStore = create<WhenState>((set) => ({
  wanted: savedWhen(),
  choose: (wanted) => {
    storage.set(storageKeys.agentsWhen, wanted);
    set({ wanted });
  },
}));

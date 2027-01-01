import { create } from 'zustand';

const useWaitStore = create(() => ({ waiting: 0, pages: 0 }));

function count(what: 'waiting' | 'pages'): () => void {
  useWaitStore.setState((counts) => ({ [what]: counts[what] + 1 }));
  return () => useWaitStore.setState((counts) => ({ [what]: counts[what] - 1 }));
}

export const beginPhoneWait = () => count('waiting');
export const sayWaitOnPage = () => count('pages');
export const isSaidOnPage = (): boolean => useWaitStore.getState().pages > 0;
export const useWaitsForPhone = (): boolean => useWaitStore(({ waiting }) => waiting > 0);

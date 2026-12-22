import { act } from '@testing-library/react-native';
import { AppState, type AppStateStatus } from 'react-native';

type Listener = (state: AppStateStatus) => void;

export function installFakeAppState() {
  const listeners = new Set<Listener>();

  beforeEach(() => {
    listeners.clear();
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_, listener) => {
      const added = listener;
      listeners.add(added);
      return { remove: () => listeners.delete(added) };
    });
  });
  afterEach(() => jest.restoreAllMocks());

  return {
    change: (state: AppStateStatus) =>
      act(() => {
        for (const listener of listeners) listener(state);
      }),
  };
}

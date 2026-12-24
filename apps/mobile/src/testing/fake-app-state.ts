import { act } from '@testing-library/react-native';
import { AppState, type AppStateStatus } from 'react-native';

type Listener = (state: AppStateStatus) => void;

export function installFakeAppState() {
  const listeners = new Set<Listener>();
  const atFirst = AppState.currentState;

  beforeEach(() => {
    listeners.clear();
    jest.spyOn(AppState, 'addEventListener').mockImplementation((_, listener) => {
      const added = listener;
      listeners.add(added);
      return { remove: () => listeners.delete(added) };
    });
  });
  afterEach(() => {
    AppState.currentState = atFirst;
    jest.restoreAllMocks();
  });

  return {
    change: (state: AppStateStatus) =>
      act(() => {
        AppState.currentState = state;
        for (const listener of listeners) listener(state);
      }),
  };
}

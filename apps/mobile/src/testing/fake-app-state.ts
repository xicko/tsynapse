import { act } from '@testing-library/react-native';
import { AppState, type AppStateStatus } from 'react-native';

type Listener = (state: AppStateStatus) => void;

export function installFakeAppState() {
  const listeners = new Set<Listener>();
  const whenShaded = new Set<Listener>();
  const whenFocused = new Set<Listener>();
  const heardBy = {
    change: listeners,
    blur: whenShaded,
    focus: whenFocused,
    memoryWarning: new Set<Listener>(),
  };
  const atFirst = AppState.currentState;

  beforeEach(() => {
    listeners.clear();
    whenShaded.clear();
    whenFocused.clear();
    jest.spyOn(AppState, 'addEventListener').mockImplementation((event, listener) => {
      const added = listener;
      const heard = heardBy[event];
      heard.add(added);
      return { remove: () => heard.delete(added) };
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
    focus: () =>
      act(() => {
        for (const listener of whenFocused) listener('active');
      }),
    openShade: () =>
      act(() => {
        for (const listener of whenShaded) listener('active');
      }),
  };
}

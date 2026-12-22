import { act, configure } from '@testing-library/react-native';
import { notifyManager, onlineManager } from '@tanstack/react-query';

import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { storage } from '@/storage/storage';

import { resetNetwork } from './fake-network';

jest.mock('expo-network', () => jest.requireActual<object>('./fake-network'));
jest.mock('react-native-keyboard-controller', () =>
  jest.requireActual<object>('react-native-keyboard-controller/jest'),
);
jest.mock('react-native-reanimated/mock', () =>
  jest.requireActual<object>('react-native-reanimated'),
);

configure({ asyncUtilTimeout: 10_000 });
notifyManager.setNotifyFunction((notify) => act(notify));

beforeEach(() => {
  storage.clearAll();
  resetNetwork();
  onlineManager.setOnline(true);
  useHubStore.setState(useHubStore.getInitialState(), true);
  useLockStore.setState(useLockStore.getInitialState(), true);
});

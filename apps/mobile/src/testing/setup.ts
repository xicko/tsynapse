import { act, configure } from '@testing-library/react-native';
import { notifyManager, onlineManager } from '@tanstack/react-query';
import { patience } from '@tsynapse/ui/jest/patience';
import { Dimensions } from 'react-native';

import { resetBattery } from './fake-battery';
import { resetNetwork } from './fake-network';
import { resetTailscaleCheck } from './fake-tailscale-check';
import type * as FreshApp from './fresh-app';

jest.mock('@legendapp/list/react-native', () => jest.requireActual<object>('./fake-legend-list'));
jest.mock('expo-battery', () => jest.requireActual<object>('./fake-battery'));
jest.mock('expo-network', () => jest.requireActual<object>('./fake-network'));
jest.mock('expo-tailscale-check', () => ({
  __esModule: true,
  ...jest.requireActual<object>('./fake-tailscale-check'),
}));
jest.mock('react-native-reanimated/mock', () =>
  jest.requireActual<object>('react-native-reanimated'),
);

jest.mock('react-native-webview', () => jest.requireActual<object>('./fake-web-view'));
jest.mock('@/features/files/view/document/reader-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeReaderView: unknown }>('@/features/files/testing/fake-reader')
    .FakeReaderView,
}));

configure({ asyncUtilTimeout: patience().wait });

notifyManager.setNotifyFunction((notify) => act(notify));

const phone = { width: 390, height: 844, scale: 2, fontScale: 1 };

Dimensions.set({ window: phone, screen: phone });

beforeEach(() => {
  resetNetwork();
  resetBattery();
  resetTailscaleCheck();
  onlineManager.setOnline(true);
  jest.requireActual<typeof FreshApp>('./fresh-app').startFresh();
});

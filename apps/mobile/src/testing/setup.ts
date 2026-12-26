import { act, configure } from '@testing-library/react-native';
import { notifyManager, onlineManager } from '@tanstack/react-query';
import { Dimensions } from 'react-native';

import { useDraftStore } from '@/drafts/draft-store';
import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { forgetSavedQueries } from '@/saved/saved-queries';
import { storage } from '@/storage/storage';

import { resetBattery } from './fake-battery';
import { resetNetwork } from './fake-network';
import { resetTailscaleCheck } from './fake-tailscale-check';

jest.mock('@legendapp/list/react-native', () => jest.requireActual<object>('./fake-legend-list'));
jest.mock('expo-battery', () => jest.requireActual<object>('./fake-battery'));
jest.mock('expo-network', () => jest.requireActual<object>('./fake-network'));
jest.mock('expo-tailscale-check', () => ({
  __esModule: true,
  ...jest.requireActual<object>('./fake-tailscale-check'),
}));
jest.mock('react-native-keyboard-controller', () =>
  jest.requireActual<object>('react-native-keyboard-controller/jest'),
);
jest.mock('react-native-reanimated/mock', () =>
  jest.requireActual<object>('react-native-reanimated'),
);

jest.mock('react-native-webview', () => jest.requireActual<object>('./fake-web-view'));
jest.mock('@/features/files/view/document/reader-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeReaderView: unknown }>('@/features/files/testing/fake-reader')
    .FakeReaderView,
}));

configure({ asyncUtilTimeout: 10_000 });

notifyManager.setNotifyFunction((notify) => act(notify));

const phone = { width: 390, height: 844, scale: 2, fontScale: 1 };

Dimensions.set({ window: phone, screen: phone });

beforeEach(() => {
  storage.clearAll();
  forgetSavedQueries();
  resetNetwork();
  resetBattery();
  resetTailscaleCheck();
  onlineManager.setOnline(true);
  useDraftStore.setState({ texts: {} });
  useAttachmentStore.setState({ byDraft: {}, doing: {} });
  useWaitingStore.setState({ notes: [], away: false });
  useHubStore.setState(useHubStore.getInitialState(), true);
  useLockStore.setState(useLockStore.getInitialState(), true);
});

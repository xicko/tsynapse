import { useQuery } from '@tanstack/react-query';
import { act } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { bringScreens } from './new-page-files';
import { ScreensEarly } from './screens-early';

jest.mock('./new-page-files', () => ({ bringScreens: jest.fn() }));

const hub = installFakeHub();
const bring = jest.mocked(bringScreens);
let gate = createGate();

function FirstPage() {
  useQuery({ queryKey: ['first-page'], queryFn: () => gate.pass().then(() => 'here') });
  return null;
}

const after = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));

beforeEach(() => {
  jest.useFakeTimers();
  gate = createGate();
  bring.mockReset().mockResolvedValue();
  jest.replaceProperty(Platform, 'OS', 'web');
});

afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
});

test('the other screens come once the first page has its answers', async () => {
  renderWithHub(
    hub,
    <>
      <FirstPage />
      <ScreensEarly />
    </>,
  );
  await after(10_000);
  expect(bring).not.toHaveBeenCalled();
  gate.open();
  await after(4_000);
  expect(bring).toHaveBeenCalledTimes(1);
  await after(120_000);
  expect(bring).toHaveBeenCalledTimes(1);
});

test('what did not come is asked for again later', async () => {
  bring.mockRejectedValueOnce(new Error('gone'));
  renderWithHub(hub, <ScreensEarly />);
  await after(4_000);
  expect(bring).toHaveBeenCalledTimes(1);
  await after(30_000);
  expect(bring).toHaveBeenCalledTimes(1);
  await after(40_000);
  expect(bring).toHaveBeenCalledTimes(2);
});

test('an installed app has every screen already', async () => {
  jest.replaceProperty(Platform, 'OS', 'android');
  renderWithHub(hub, <ScreensEarly />);
  await after(120_000);
  expect(bring).not.toHaveBeenCalled();
});

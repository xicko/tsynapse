import type { Settings } from '@tsynapse/api';
import { act, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';
import { deviceTimeZone } from '@/time/format-time';

import { TellTimeZone } from './tell-time-zone';

const hub = installFakeHub();
const here = deviceTimeZone();
const isPhone = Platform.OS !== 'web';

async function told(timeZone: string | undefined): Promise<readonly unknown[]> {
  let saved: Settings = {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
    ...(timeZone === undefined ? {} : { timeZone }),
  };
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => {
    saved = { ...saved, ...(body as Partial<Settings>) };
    return saved;
  });
  renderWithHub(hub, <TellTimeZone />);
  await waitFor(() => expect(hub.countOf('get', '/settings')).toBeGreaterThan(0));
  await act(() => new Promise((resolve) => setTimeout(resolve, 50)));
  return hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);
}

test('the first app tells the hub its time zone once', async () => {
  expect(await told('')).toEqual([{ timeZone: here }]);
});

test('a phone that moved corrects it, a computer leaves it to the phone', async () => {
  expect(await told('Pacific/Chatham')).toEqual(isPhone ? [{ timeZone: here }] : []);
});

test('nothing is told when it is right, or when the hub does not ask', async () => {
  expect(await told(here)).toEqual([]);
  expect(await told(undefined)).toEqual([]);
});

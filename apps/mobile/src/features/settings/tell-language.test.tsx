import type { DeviceConfig } from '@tsynapse/api';
import { act, waitFor } from '@testing-library/react-native';

import { saveLanguage, type Language } from '@/language/language';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { TellLanguage } from './tell-language';

const hub = installFakeHub();
const path = '/devices/{deviceId}/config';

async function told(shown: Language, known: string | undefined, takesIt = true) {
  saveLanguage(shown);
  const config: Partial<DeviceConfig> = known === undefined ? {} : { language: known };
  const items = [
    createDevice({ id: 'other', config: { language: 'mn' } }),
    createDevice({ id: 'here', current: true, config }),
  ];
  hub.answer('get', '/devices', () => ({ items }));
  hub.respond('patch', path, ({ body }) =>
    takesIt
      ? json(200, { ...items[1]?.config, ...(body as object) })
      : problem(422, { detail: 'unexpected property' }),
  );
  renderWithHub(hub, <TellLanguage />);
  await waitFor(() => expect(hub.countOf('get', '/devices')).toBeGreaterThan(0));
  await act(() => new Promise((resolve) => setTimeout(resolve, 50)));
  return hub.requests.filter(({ method }) => method === 'PATCH');
}

test('the hub hears which language this device shows, alone and once', async () => {
  const requests = await told('mn', undefined);
  expect(requests).toEqual([expect.objectContaining({ body: { language: 'mn' } })]);
});

test('a device that is English again says so', async () => {
  expect(await told('en', 'mn')).toHaveLength(1);
});

test('a page that is open does not undo what another page chose', async () => {
  expect(await told('en', 'en')).toEqual([]);
  saveLanguage('mn');
  hub.answer('get', '/devices', () => ({
    items: [createDevice({ id: 'here', current: true, config: { language: 'mn' } })],
  }));
  await hub.connect();
  const asked = hub.countOf('get', '/devices');
  hub.publish({ type: 'device.updated', data: { deviceId: 'here' } });
  await waitFor(() => expect(hub.countOf('get', '/devices')).toBeGreaterThan(asked));
  await act(() => new Promise((resolve) => setTimeout(resolve, 50)));
  expect(hub.countOf('patch', path)).toBe(0);
});

test('nothing is told when the hub knows it', async () => {
  expect(await told('mn', 'mn')).toEqual([]);
  expect(await told('en', undefined)).toEqual([]);
});

test('an older hub that refuses it is asked once', async () => {
  expect(await told('mn', undefined, false)).toHaveLength(1);
});

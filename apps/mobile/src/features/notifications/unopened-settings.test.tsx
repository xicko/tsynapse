import type { UnopenedKind } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { answerConnect } from '@/testing/answer-connect';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { UnopenedScreen } from './unopened-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const daily: UnopenedKind = {
  platform: 'android',
  appId: 'com.example.weather',
  channelId: 'daily',
  channelName: 'Every morning',
  deviceIds: ['phone', 'tablet'],
  came: 9,
  rang: 9,
  swiped: 9,
  taken: 0,
};
const settings = 'Silence it on this phone';

beforeEach(resetPhone);

async function openMenu(kind: UnopenedKind, name: string) {
  answerConnect(hub);
  hub.answer('get', '/devices', { items: [createDevice({ id: 'phone' })] });
  hub.answer('get', '/unopened-notification-kinds', { days: 30, items: [kind] });
  renderWithHub(hub, <UnopenedScreen />);
  const more = await screen.findByRole('button', { name: `More for ${name}` });
  await waitFor(() => expect(hub.countOf('get', '/me')).toBe(1));
  fireEvent.press(more);
  await screen.findByRole('button', { name: /^I want these/ });
}

test('the phone that showed it leads to the page of that kind in Android', async () => {
  await openMenu(daily, 'Every morning');
  fireEvent.press(await screen.findByRole('button', { name: new RegExp(settings) }));
  await waitFor(() => expect(phone.calls).toEqual(['settings of com.example.weather daily']));
});

test.each([
  ['another phone showed it', { ...daily, deviceIds: ['tablet'] }, 'Every morning'],
  ['only one word is meant', { ...daily, withText: 'Sampletown' }, '“Sampletown” in Every morning'],
])('offers no page of Android when %s', async (_, kind, name) => {
  await openMenu(kind, name);
  expect(screen.queryByRole('button', { name: new RegExp(settings) })).toBeNull();
});

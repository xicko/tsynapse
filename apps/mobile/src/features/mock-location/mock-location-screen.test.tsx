import type { MockLocation } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { aLocation } from '@/testing/mock-location-fixture';
import { renderWithHub } from '@/testing/render-with-hub';

import { drawOn } from './draft-store';
import { MockLocationScreen } from './mock-location-screen';

jest.mock('./location-map', () => ({ LocationMap: () => null }));
jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useLocalSearchParams: () => ({ deviceId: 'phone' }),
}));

const hub = installFakeHub();
const path = '/devices/{deviceId}/mock-location';
const draw = drawOn('phone');
const place = { latitude: 52.52, longitude: 13.4 };
const stopped: MockLocation = {
  ...aLocation,
  revision: 2,
  state: 'stopped',
  points: [],
  endsAt: aLocation.now,
};

function show(location: MockLocation) {
  hub.answer('get', '/devices', { items: [createDevice({ id: 'phone', displayName: 'Phone' })] });
  hub.answer('get', '/mock-locations', { items: [] });
  hub.answer('get', path, location);
  renderWithHub(hub, <MockLocationScreen />);
}

const button = (name: string | RegExp) => screen.findByRole('button', { name });

beforeEach(draw.clear);

test('what runs on the phone can be stopped while somebody draws', async () => {
  draw.add(place);
  show({ ...aLocation, startedBy: { kind: 'agent', name: 'Claude' } });
  hub.answer('delete', path, { ...stopped, phoneRevision: 2 });
  expect(await screen.findByText(/Started by Claude/)).toBeOnTheScreen();
  expect(await button('Start')).toBeOnTheScreen();
  fireEvent.press(await button('Stop'));
  await waitFor(() => expect(hub.countOf('delete', path)).toBe(1));
  await waitFor(() => expect(screen.queryByText(/Started by Claude/)).not.toBeOnTheScreen());
  expect(await button('Start')).toBeOnTheScreen();
});

test('a start that was answered leaves the points that were drawn meanwhile', async () => {
  draw.add(place);
  show({ ...stopped, phoneRevision: 2 });
  const answer = createGate();
  hub.answer('put', path, async () => {
    await answer.pass();
    return { ...aLocation, revision: 3, phoneRevision: 3 };
  });
  fireEvent.press(await button('Start'));
  await waitFor(() => expect(answer.wasReached()).toBe(true));
  draw.add({ latitude: 52.53, longitude: 13.41 });
  answer.open();
  expect(await button('Stop')).toBeOnTheScreen();
  expect(await button('Start')).toBeOnTheScreen();
});

test('a phone that has not heard of the stop may go on, and the page says until when', async () => {
  show(stopped);
  expect(await screen.findByText(/Its location may stay changed until/)).toBeOnTheScreen();
});

test('a phone that has confirmed the stop is done', async () => {
  show({ ...stopped, phoneRevision: 2 });
  expect(await screen.findByText(/^Press the map/)).toBeOnTheScreen();
  expect(screen.queryByText(/has not confirmed/)).toBeNull();
});

test('a change that the phone has not confirmed is said', async () => {
  show({ ...aLocation, revision: 2, isPaused: true });
  expect(await screen.findByText('The phone has not confirmed yet.')).toBeOnTheScreen();
});

test('a phone that never answered a start can be stopped while somebody draws', async () => {
  draw.add(place);
  show({ ...aLocation, revision: 2, state: 'failed', problem: 'no-answer' });
  hub.answer('delete', path, { ...stopped, revision: 3 });
  expect(await screen.findByText('The phone did not answer')).toBeOnTheScreen();
  expect(await button('Start')).toBeOnTheScreen();
  fireEvent.press(await button('Stop'));
  await waitFor(() => expect(hub.countOf('delete', path)).toBe(1));
});

test('a start that the phone refused needs no stop while somebody draws', async () => {
  draw.add(place);
  show({ ...aLocation, state: 'failed', problem: 'not-allowed' });
  expect(await button('Start')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Stop the mock location' })).toBeNull();
});

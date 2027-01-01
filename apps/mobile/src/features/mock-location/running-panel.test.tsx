import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { aLocation } from '@/testing/mock-location-fixture';
import { renderWithHub } from '@/testing/render-with-hub';

import { RunningPanel } from './running-panel';
import { toMetersPerSecond } from './speeds';

const hub = installFakeHub();
const path = '/devices/{deviceId}/mock-location';
const clockAhead = Date.parse(aLocation.now) - Date.now();
const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

async function typeSpeed(...texts: readonly string[]) {
  fireEvent.press(await screen.findByRole('button', { name: /^Type the speed/ }));
  const field = await screen.findByLabelText('Speed');
  for (const text of texts) fireEvent.changeText(field, text);
  expect(field).toHaveDisplayValue(texts.at(-1) ?? '');
  return field;
}

beforeEach(() => {
  hub.answer('patch', path, aLocation);
  renderWithHub(hub, <RunningPanel name="Phone" location={aLocation} clockAhead={clockAhead} />);
});

test('a typed speed goes to the phone once, when the field is left', async () => {
  const field = await typeSpeed('', '3', '30');
  expect(changes()).toEqual([]);
  fireEvent(field, 'blur');
  await waitFor(() => expect(changes()).toEqual([{ metersPerSecond: toMetersPerSecond(30) }]));
});

test('a speed that was only cleared stays as it was', async () => {
  fireEvent(await typeSpeed(''), 'blur');
  expect(await screen.findByRole('button', { name: 'Type the speed. Now 18 km/h' })).toBeVisible();
  expect(changes()).toEqual([]);
});

test('a pause before the answer to a new speed leaves no wrong speed', async () => {
  const answer = createGate();
  hub.answer('patch', path, async () => {
    await answer.pass();
    return aLocation;
  });
  fireEvent(await typeSpeed('30'), 'blur');
  await screen.findByRole('button', { name: 'Type the speed. Now 30 km/h' });
  fireEvent.press(screen.getByRole('button', { name: 'Pause' }));
  await waitFor(() => expect(changes()).toHaveLength(2));
  answer.open();
  expect(await screen.findByRole('button', { name: 'Type the speed. Now 18 km/h' })).toBeVisible();
});

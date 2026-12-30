import { screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, problem } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { ComputerMark } from './computer-mark';
import { DeviceMark } from './device-mark';

const hub = installFakeHub();
const hidden = { includeHiddenElements: true } as const;
const sign = () => screen.queryByLabelText('Linux', hidden);

function answerWith(details: Parameters<typeof createDevice>[0]) {
  hub.answer('get', '/devices', { items: [createDevice({ id: 'attic', ...details })] });
}

test.each([
  ['stands', 'online', { online: true }, false],
  ['walks while an agent works there', 'working', { online: true }, true],
  ['sleeps when the computer is off', 'offline', { online: false }, true],
])('the animal of a computer %s', async (_, state, { online }, isAtWork) => {
  answerWith({ online, config: { character: 'penguin' } });
  renderWithHub(hub, <ComputerMark id="attic" os="linux" isAtWork={isAtWork} />);
  expect(await screen.findByTestId(`penguin ${state}`, hidden)).toBeOnTheScreen();
  expect(sign()).toBeOnTheScreen();
});

test.each([
  ['its owner wants none', { character: 'none' }],
  ['the hub is older', {}],
])('the sign of the system stands there alone when %s', async (_, config) => {
  answerWith({ config });
  renderWithHub(hub, <ComputerMark id="attic" os="linux" />);
  await waitFor(() => expect(hub.requests.some(({ path }) => path === '/devices')).toBe(true));
  expect(await screen.findByLabelText('Linux', hidden)).toBeOnTheScreen();
  expect(screen.queryByTestId(/online|offline|working/, hidden)).toBeNull();
});

test('it sleeps in the same pose beside a name and in the list of devices', async () => {
  const cat = {
    online: false,
    lastSeenAt: '2026-12-27T10:00:03Z',
    config: { character: 'chinchilla-cat' },
  };
  answerWith(cat);
  renderWithHub(
    hub,
    <>
      <ComputerMark id="attic" />
      <DeviceMark device={createDevice({ id: 'attic', ...cat })} />
    </>,
  );
  const animals = () => screen.getAllByTestId('chinchilla-cat offline', hidden);
  await waitFor(() => expect(animals()).toHaveLength(2));
  const withItsToy = [18];
  for (const { children } of animals()) {
    expect(children).toMatchObject([{ props: { cells: withItsToy } }]);
  }
});

test('a list still works when the devices could not be loaded', async () => {
  hub.respond('get', '/devices', () => problem(500));
  renderWithHub(hub, <ComputerMark id="attic" os="linux" />);
  expect(await screen.findByLabelText('Linux', hidden)).toBeOnTheScreen();
});

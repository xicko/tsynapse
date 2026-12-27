import type { RunningProgram } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { LargestPrograms } from './largest-programs';

jest.mock('../history/use-looks', () => ({ useLooks: () => true }));

const hub = installFakeHub();
const route = '/devices/{deviceId}/running-programs';

const program = (name: string, canEnd = true): RunningProgram => ({
  name,
  processes: 3,
  percent: 10,
  memoryBytes: 1_000_000_000,
  canEnd,
});

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));

function openWith(left: (force: boolean) => number, hostsHub = false) {
  const asked: unknown[] = [];
  hub.answer('get', route, {
    items: [program('browser'), program('system', false)],
    ownOnly: false,
  });
  hub.answer('post', `${route}/stop`, ({ body }) => {
    asked.push(body);
    return { left: left((body as { readonly force: boolean }).force) };
  });
  renderWithHub(hub, <LargestPrograms device={{ id: 'desk', hostsHub }} />);
  return asked;
}

test('ends a program after a yes, and by force only after a second one', async () => {
  const asked = openWith((force) => (force ? 0 : 2));
  await press(/^browser/);
  expect(await screen.findByText('End browser?')).toBeOnTheScreen();
  expect(asked).toEqual([]);
  await press('End');
  expect(await screen.findByText('browser is still running')).toBeOnTheScreen();
  expect(asked).toEqual([{ name: 'browser', force: false }]);
  await press('End by force');
  await waitFor(() => expect(asked).toHaveLength(2));
  expect(asked[1]).toEqual({ name: 'browser', force: true });
  await sheetToClose('browser is still running');
});

test('warns on the computer of the hub, and a no ends nothing', async () => {
  const asked = openWith(() => 0, true);
  await press(/^browser/);
  expect(await screen.findByText(/The hub runs on this computer/)).toBeOnTheScreen();
  await press('Cancel');
  await sheetToClose('End browser?');
  expect(screen.queryByRole('button', { name: /^system/ })).not.toBeOnTheScreen();
  expect(asked).toEqual([]);
});

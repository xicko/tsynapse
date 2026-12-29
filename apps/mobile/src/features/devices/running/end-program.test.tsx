import type { RunningProgram } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Text } from '@tsynapse/ui';
import { useState } from 'react';

import { installFakeHub, json } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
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

const byForce = 'It may be waiting for an answer on its screen. By force it ends without saving.';

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));

function PageToLeave({ hostsHub }: { readonly hostsHub: boolean }) {
  const [isLeft, setIsLeft] = useState(false);
  if (isLeft) return null;
  return (
    <>
      <LargestPrograms device={{ id: 'desk', hostsHub }} />
      <Text onPress={() => setIsLeft(true)}>Leave</Text>
    </>
  );
}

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
  renderWithHub(hub, <PageToLeave hostsHub={hostsHub} />);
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
  await sheetToClose(byForce);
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

test('a program that no force ends is a warning', async () => {
  openWith(() => 1);
  await press(/^browser/);
  await press('End');
  await press('End by force');
  expect(await screen.findByText('It cannot be ended from here.')).toBeOnTheScreen();
  expect(screen.getByRole('alert')).toHaveProp('accessibilityLiveRegion', 'assertive');
  await sheetToClose(byForce);
});

test.each([
  ['that a program still runs', () => json(200, { left: 2 }), 'browser is still running'],
  [
    'that nobody knows it',
    () => {
      throw new TypeError('The connection broke');
    },
    'browser may still run',
  ],
])('says %s also after its page was left', async (_, answer, said) => {
  openWith(() => 0);
  const computer = createGate();
  hub.respond('post', `${route}/stop`, async () => {
    await computer.pass();
    return answer();
  });
  await press(/^browser/);
  await press('End');
  await waitFor(() => expect(computer.wasReached()).toBe(true));
  await sheetToClose('End browser?');
  fireEvent.press(screen.getByText('Leave'));
  computer.open();
  expect(await screen.findByText(said)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'End by force' })).toBeNull();
});

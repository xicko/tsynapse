import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import type { RootDeed, RootState } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { rootIs } from '@/testing/phone-states';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';
import { useThemeStore } from '@/theme/theme-store';

import { ServicesScreen } from '../services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const rootSwitch = () => screen.getByRole('switch', { name: 'Use root' });
const at = new Date(2026, 0, 2, 18, 40).getTime();

beforeEach(resetPhone);

async function openScreen(root: RootState | null, change: Partial<typeof phone.state> = {}) {
  phone.state = { ...phone.state, ...change, root };
  renderWithHub(hub, <ServicesScreen />);
  await screen.findByText('Battery use');
}

async function answer(label: string) {
  fireEvent.press(await screen.findByRole('button', { name: label }));
  await sheetToClose('Stop using root?');
}

test('a phone without root shows nothing of it', async () => {
  await openScreen(null);
  expect(screen.queryByText(/root/i)).toBeNull();
});

test('says what root does before the owner turns it on, and asks only then', async () => {
  await openScreen(rootIs('off'), { mirrorAllowed: false });
  expect(rootSwitch()).not.toBeChecked();
  fireEvent.press(screen.getByRole('button', { name: 'About Use root' }));
  expect(await screen.findByText(/^It installs its updates without/)).toBeOnTheScreen();
  expect(screen.getByText(/one-time codes/)).toBeOnTheScreen();
  expect(screen.getByText(/^It keeps ADB open if you open it here/)).toBeOnTheScreen();
  expect(screen.getByText(/^It changes no other app and no other module/)).toBeOnTheScreen();
  expect(rootSwitch()).not.toBeChecked();
  expect(phone.rootCalls).toEqual([]);
  fireEvent.press(rootSwitch());
  await waitFor(() => expect(rootSwitch()).toBeChecked());
  expect(screen.getByRole('button', { name: 'Send to the hub: Allowed' })).toBeOnTheScreen();
  expect(phone.rootCalls).toEqual(['turn on']);
  expect(await screen.findByText('tsynapse uses root now')).toBeOnTheScreen();
});

test('waits for a late answer of the root app and asks once', async () => {
  const magisk = createGate();
  phone.root = async () => {
    await magisk.pass();
    return 'done';
  };
  await openScreen(rootIs('off'));
  fireEvent.press(rootSwitch());
  expect(await screen.findByText(/Waiting for root/)).toBeOnTheScreen();
  fireEvent.press(rootSwitch());
  magisk.open();
  await waitFor(() => expect(rootSwitch()).toBeChecked());
  expect(phone.rootCalls).toEqual(['turn on']);
});

test.each([
  ['refused', /Root was not allowed, so nothing changed/],
  ['no-answer', /Root gave no answer in time/],
] as const)('stays off when the root app answers "%s"', async (result, meaning) => {
  phone.root = () => Promise.resolve(result);
  await openScreen(rootIs('off'));
  fireEvent.press(rootSwitch());
  expect(await screen.findByText(meaning)).toBeOnTheScreen();
  expect(rootSwitch()).not.toBeChecked();
});

test('is turned off after a yes that says what stays', async () => {
  await openScreen(rootIs('on'));
  fireEvent.press(rootSwitch());
  expect(await screen.findByText(/closes ADB if it opened it/)).toHaveTextContent(/stays allowed/);
  await answer('Cancel');
  expect(phone.rootCalls).toEqual([]);
  fireEvent.press(rootSwitch());
  await answer('Stop using root');
  await waitFor(() => expect(rootSwitch()).not.toBeChecked());
  expect(phone.rootCalls).toEqual(['turn off']);
});

test('says so when the port of ADB could not be closed', async () => {
  phone.root = () => Promise.resolve('still-open');
  await openScreen(rootIs('on'));
  fireEvent.press(rootSwitch());
  await answer('Stop using root');
  expect(await screen.findByText(/closes when the phone restarts/)).toBeOnTheScreen();
  expect(rootSwitch()).not.toBeChecked();
});

test('says why root is not used after a refusal or without su', async () => {
  await openScreen(rootIs('refused'));
  expect(rootSwitch()).not.toBeChecked();
  expect(screen.getByText(/does not allow it any more/)).toBeOnTheScreen();
  screen.unmount();
  await openScreen(rootIs('gone'));
  expect(rootSwitch()).toBeChecked();
  expect(screen.getByText(/no root at the moment/)).toBeOnTheScreen();
});

test('shows what is left alone and sets it up again when asked', async () => {
  const root = rootIs('on', { leftAlone: ['battery'], failed: ['unused'] });
  await openScreen(root, { batteryUnrestricted: false });
  expect(screen.getByText(/you turned them off/)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^Permissions while/ })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Work while the phone sleeps/ }));
  await waitFor(() => expect(phone.rootCalls).toEqual(['set up battery']));
});

test('shows what tsynapse did with root, the newest first', async () => {
  const done: readonly RootDeed[] = [
    { deed: 'access', at, detail: null },
    { deed: 'battery', at: at + 1, detail: 'again' },
    { deed: 'app-installed', at: at + 2, detail: '1.2.3' },
    { deed: 'adb-opened', at: at + 3, detail: '5555' },
  ];
  await openScreen(rootIs('on', { done }));
  expect(screen.queryByText('Installed version 1.2.3')).toBeNull();
  const row = screen.getByRole('button', { name: 'Done with root' });
  expect(row).toBeCollapsed();
  fireEvent.press(row);
  expect(row).toBeExpanded();
  const said = screen.getAllByText(/^(Allowed|Installed|Opened) /);
  const expected = [
    'Opened ADB on port 5555',
    'Installed version 1.2.3',
    'Allowed itself to work while the phone sleeps again',
    'Allowed itself to read notifications',
  ];
  expect(said).toHaveLength(expected.length);
  for (const [place, text] of expected.entries()) expect(said[place]).toHaveTextContent(text);
});

describe('one-time codes', () => {
  const codes = () => screen.getByRole('switch', { name: 'Send one-time codes' });

  test('have their own switch', async () => {
    await openScreen(rootIs('on'));
    expect(codes()).toBeChecked();
    fireEvent.press(codes());
    await waitFor(() => expect(codes()).not.toBeChecked());
    expect(screen.queryByRole('button', { name: /^One-time codes:/ })).toBeNull();
    fireEvent.press(codes());
    await waitFor(() => expect(codes()).toBeChecked());
    expect(phone.rootCalls).toEqual(['codes off', 'codes on']);
  });

  test('come with the command when root did not help', async () => {
    phone.root = () => Promise.resolve('failed');
    await openScreen(rootIs('on'), { oneTimeCodesHidden: true });
    fireEvent.press(screen.getByRole('button', { name: 'One-time codes: Hidden' }));
    expect(await screen.findByText(/^adb shell/)).toBeOnTheScreen();
    fireEvent.press(codes());
    expect(await screen.findByText(/This did not work/)).toBeOnTheScreen();
  });

  test('have no switch on an Android that hides none', async () => {
    await openScreen(rootIs('on', { sendsCodes: null }));
    expect(screen.queryByRole('switch', { name: 'Send one-time codes' })).toBeNull();
  });
});

test('missing access is set up with root, without the settings of Android', async () => {
  await openScreen(rootIs('on'), { mirrorAllowed: false });
  expect(screen.queryByRole('button', { name: 'App info' })).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Send to the hub: Not allowed' }));
  expect(await screen.findByRole('button', { name: 'Send to the hub: Allowed' })).toBeOnTheScreen();
  expect(phone.calls).toEqual([]);
  expect(phone.rootCalls).toEqual(['set up access']);
});

test.each(['light', 'dark'] as const)('every text is readable on the %s theme', async (theme) => {
  useThemeStore.setState({ theme });
  await openScreen(
    rootIs('on', { leftAlone: ['battery'], done: [{ deed: 'codes', at, detail: null }] }),
  );
  const texts = paintedText(tamaguiConfig.themes[theme].background.val);
  expect(texts.map(({ text }) => text)).toContain('Use root');
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});

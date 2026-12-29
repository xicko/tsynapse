import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { focusManager } from '@tanstack/react-query';
import { router } from 'expo-router';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { rootIs } from '@/testing/phone-states';
import { renderWithHub } from '@/testing/render-with-hub';

import { useHiddenTroublesStore } from './hidden-troubles';
import { PhoneTrouble } from './phone-trouble';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const noAccess = 'This phone does not send its notifications';

beforeEach(() => {
  resetPhone();
  useHiddenTroublesStore.setState({ hidden: [] });
});

afterEach(() => act(() => focusManager.setFocused(undefined)));

const open = () => renderWithHub(hub, <PhoneTrouble />);
const cards = () => screen.queryAllByRole('button', { name: /^Hide: / });

async function comeBack() {
  await act(async () => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
    await Promise.resolve();
  });
}

test('says nothing while all is well', async () => {
  open();
  await comeBack();
  expect(cards()).toHaveLength(0);
});

test('leads to the setting that is missing and goes away once it is given', async () => {
  const working = phone.state;
  phone.state = { ...working, mirrorAllowed: false };
  open();
  expect(await screen.findByText(noAccess)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Allow access' }));
  expect(phone.calls).toEqual(['mirror settings']);
  phone.state = working;
  await comeBack();
  await waitFor(() => expect(screen.queryByText(noAccess)).not.toBeOnTheScreen());
});

test('shows the most important one and counts the others', async () => {
  phone.state = {
    ...phone.state,
    mirrorAllowed: false,
    notificationsAllowed: false,
    batteryUnrestricted: false,
  };
  open();
  expect(await screen.findByText(noAccess)).toBeOnTheScreen();
  expect(screen.getByText(/And 2 more under Background services\.$/)).toBeOnTheScreen();
  expect(cards()).toHaveLength(1);
});

describe('one-time codes that Android hides', () => {
  const title = 'Android hides one-time codes on this phone';
  const misses = { oneTimeCodesHidden: true, missesOneTimeCodes: true };

  test('come with one press while root is on', async () => {
    phone.state = { ...phone.state, ...misses, root: rootIs('on') };
    open();
    expect(await screen.findByText(title)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Allow it' }));
    await waitFor(() => expect(screen.queryByText(title)).not.toBeOnTheScreen());
    expect(phone.rootCalls).toEqual(['codes on']);
  });

  test('come with one press on a phone whose root was never asked', async () => {
    phone.state = { ...phone.state, ...misses, root: rootIs('off') };
    open();
    fireEvent.press(await screen.findByRole('button', { name: 'Use root' }));
    await waitFor(() => expect(screen.queryByText(title)).not.toBeOnTheScreen());
    expect(phone.rootCalls).toEqual(['turn on']);
  });

  test.each([
    ['without root', null],
    ['when root said no', rootIs('on')],
  ])('lead to the way over a computer %s', async (_, root) => {
    const push = jest.spyOn(router, 'push').mockImplementation(() => undefined);
    phone.root = () => Promise.resolve('refused');
    phone.state = { ...phone.state, ...misses, root };
    open();
    fireEvent.press(await screen.findByRole('button', { name: root ? 'Allow it' : 'Show how' }));
    await waitFor(() => expect(push).toHaveBeenCalledWith('/services'));
    push.mockRestore();
  });

  test('can stay on the phone, and then no other device speaks of them', async () => {
    phone.state = { ...phone.state, ...misses };
    open();
    fireEvent.press(await screen.findByRole('button', { name: `Hide: ${title}` }));
    await waitFor(() => expect(screen.queryByText(title)).not.toBeOnTheScreen());
    expect(phone.calls).toEqual(['keep codes']);
  });

  test('say nothing on a phone where none arrive', async () => {
    phone.state = { ...phone.state, oneTimeCodesHidden: true };
    open();
    await comeBack();
    expect(cards()).toHaveLength(0);
  });
});

test('stays hidden until the same trouble comes back', async () => {
  const broken = { ...phone.state, mirrorAllowed: false };
  phone.state = broken;
  open();
  fireEvent.press(await screen.findByRole('button', { name: `Hide: ${noAccess}` }));
  expect(screen.queryByText(noAccess)).toBeNull();
  await comeBack();
  expect(screen.queryByText(noAccess)).toBeNull();

  phone.state = { ...broken, mirrorAllowed: true };
  await comeBack();
  await waitFor(() => expect(useHiddenTroublesStore.getState().hidden).toEqual([]));
  phone.state = broken;
  await comeBack();
  expect(await screen.findByText(noAccess)).toBeOnTheScreen();
});

test('offers to send what has waited for long, and not what just arrived', async () => {
  phone.state = { ...phone.state, waitingNotifications: 34, waitingSince: Date.now() - 60_000 };
  const { unmount } = open();
  await comeBack();
  expect(cards()).toHaveLength(0);
  unmount();

  phone.state = { ...phone.state, waitingSince: Date.now() - 16 * 60_000 };
  open();
  expect(await screen.findByText(/^34 notifications wait since /)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Send now' }));
  expect(phone.calls).toEqual(['send']);
});

test('says so when a settings screen is missing', async () => {
  phone.hasSettingsScreens = false;
  phone.state = { ...phone.state, batteryUnrestricted: false };
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Allow it' }));
  expect(await screen.findByText('Could not open this screen')).toBeOnTheScreen();
});

describe('on a phone that uses root', () => {
  test('a missing permission is repaired without the settings of Android', async () => {
    phone.state = { ...phone.state, batteryUnrestricted: false, root: rootIs('on') };
    open();
    fireEvent.press(await screen.findByRole('button', { name: 'Allow it' }));
    await waitFor(() => expect(cards()).toHaveLength(0));
    expect(phone.rootCalls).toEqual(['set up battery']);
    expect(phone.calls).toEqual([]);
  });

  test('the settings of Android open when root did not help', async () => {
    phone.rootSetsUp = false;
    phone.state = { ...phone.state, batteryUnrestricted: false, root: rootIs('on') };
    open();
    fireEvent.press(await screen.findByRole('button', { name: 'Allow it' }));
    await waitFor(() => expect(phone.calls).toEqual(['battery question']));
  });

  test('what the owner took away by hand is no trouble', async () => {
    phone.state = {
      ...phone.state,
      mirrorAllowed: false,
      notificationsAllowed: false,
      batteryUnrestricted: false,
      root: rootIs('on', { leftAlone: ['access', 'messages', 'battery'] }),
    };
    open();
    await comeBack();
    expect(cards()).toHaveLength(0);
  });

  test('a refusal is said once and can be asked again', async () => {
    const title = 'Root is no longer allowed for tsynapse';
    phone.state = { ...phone.state, root: rootIs('refused') };
    const { unmount } = open();
    fireEvent.press(await screen.findByRole('button', { name: `Hide: ${title}` }));
    await comeBack();
    expect(cards()).toHaveLength(0);
    unmount();
    useHiddenTroublesStore.setState({ hidden: [] });
    open();
    fireEvent.press(await screen.findByRole('button', { name: 'Ask for root again' }));
    await waitFor(() => expect(cards()).toHaveLength(0));
    expect(phone.rootCalls).toEqual(['turn on']);
  });

  test('root that disappeared is said and can be let go', async () => {
    phone.state = { ...phone.state, root: rootIs('gone') };
    open();
    expect(await screen.findByText('This phone has no root any more')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Continue without root' }));
    await waitFor(() => expect(cards()).toHaveLength(0));
    expect(phone.rootCalls).toEqual(['turn off']);
  });
});

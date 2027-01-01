import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { AppTrial } from '@tsynapse/api';
import { TextField } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useState } from 'react';

import { useDesktopStore } from '@/desktop/desktop-store';
import { closeSheets } from '@/navigation/close-sheets';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { changeUpdate, phone, resetPhone } from '@/testing/fake-phone';
import { installFakeShell } from '@/testing/fake-shell';
import { lastSocket } from '@/testing/fake-socket';
import { renderWithHub } from '@/testing/render-with-hub';
import { storage } from '@/storage/storage';

import { placeBeforeUpdate } from './update-memory';
import { UpdateQuestion } from './update-question';

jest.mock('expo-router', () => ({
  usePathname: jest.fn(() => '/devices'),
  useUnstableGlobalHref: () => '/agents?tab=projects',
}));
jest.mock('./own-release', () => ({ ownRelease: () => '2026-12-22-0123456789ab' }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const appState = installFakeAppState();
const next = '2026-12-24-ba9876543210';
const question = 'New update';
const anHour = 60 * 60_000;

const isAsked = () => screen.findByText(question);
const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));

async function notAsked() {
  await hub.untilQuiet();
  expect(screen.queryByText(question)).toBeNull();
}

function Page() {
  const [name, setName] = useState('');
  return (
    <>
      <UpdateQuestion />
      <TextField label="Name" value={name} onChangeText={setName} />
    </>
  );
}

const open = () => renderWithHub(hub, <Page />);
const type = (name: string) => fireEvent.changeText(screen.getByLabelText('Name'), name);
const nextPageIs = (path: string) => jest.mocked(usePathname).mockReturnValue(path);

const closeAll = () => act(() => closeSheets());
const comeBack = () => {
  appState.change('background');
  appState.change('active');
};
const installs = () => phone.updateCalls.filter((call) => call !== 'look');
const trialIs = (state: AppTrial['state']) =>
  hub.answer('get', '/app-trial', { state, waiting: [] });
let now = Date.now();
const passes = (millis: number) => {
  now += millis;
};

beforeEach(() => {
  resetPhone();
  storage.clearAll();
  trialIs('none');
  now = Date.now();
  jest.spyOn(Date, 'now').mockImplementation(() => now);
  jest.mocked(usePathname).mockReturnValue('/devices');
});

describe('on Android', () => {
  beforeEach(() => shell.leave());
  afterEach(closeAll);

  test('a version that is ready asks once, and a press installs it', async () => {
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next, tookMillis: 80_000 };
    open();
    await isAsked();
    expect(screen.getByText(`Version ${next}`)).toBeOnTheScreen();
    expect(screen.getByText('80 MB. Last time this took 80 seconds.')).toBeOnTheScreen();
    const cat = screen.getByTestId('quiet cat looksAround', { includeHiddenElements: true });
    press('Update now');
    expect(installs()).toEqual(['install']);
    act(() => changeUpdate({ step: 'downloading', doneBytes: 20_000_000 }));
    expect(await screen.findByRole('progressbar')).toHaveProp('aria-valuenow', 25);
    expect(screen.getByText('25%', { includeHiddenElements: true })).toBeOnTheScreen();
    expect(cat).toBeOnTheScreen();
    expect(placeBeforeUpdate()).toBe('/agents?tab=projects');
    act(() => changeUpdate({ step: 'installing' }));
    expect(await screen.findByText(/You can keep using the app\./)).toBeOnTheScreen();
    press('Hide');
    await waitFor(() => expect(screen.queryByText(/is being installed/)).not.toBeOnTheScreen());
    expect(installs()).toEqual(['install']);
  });

  test('another phone that tries it first does not hold back a press', async () => {
    const trial = { state: 'trying', triedBy: 'Bench', onScreenSeconds: 60, neededSeconds: 300 };
    phone.update = { ...phone.update, step: 'waits-for-trial', release: next, trial };
    open();
    await isAsked();
    expect(screen.getByText(/Bench tries this version first\./)).toBeOnTheScreen();
    expect(screen.queryByText(/mobile data/)).toBeNull();
    press('Later');
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    expect(installs()).toEqual([]);
  });

  test.each(['failed', 'silent'] as const)(
    'a version that is %s on the other phone',
    async (state) => {
      const trial = { state, triedBy: 'Bench', onScreenSeconds: 60, neededSeconds: 300 };
      phone.update = { ...phone.update, step: 'waits-for-trial', release: next, trial };
      open();
      await notAsked();
      trialIs(state);
      act(() => changeUpdate({ step: 'switched-off', trial: null }));
      await notAsked();
    },
  );

  test('over mobile data it names the size, and only while something has to come', async () => {
    const change = { step: 'waits-for-wifi', release: next, needsWifi: true } as const;
    phone.update = { ...phone.update, ...change };
    open();
    await isAsked();
    expect(screen.getByText(/It comes over mobile data\./)).toBeOnTheScreen();
    expect(screen.getByText('80 MB.')).toBeOnTheScreen();
    act(() => changeUpdate({ step: 'waits-for-rest', doneBytes: 80_000_000 }));
    await waitFor(() => expect(screen.queryByText(/mobile data/)).not.toBeOnTheScreen());
  });

  test('later holds for this visit, and for an hour', async () => {
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next };
    open();
    await isAsked();
    press('Later');
    await waitFor(() => expect(installs()).toEqual(['later']));
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    passes(2 * anHour);
    act(() => changeUpdate({ step: 'waits-for-rest' }));
    await notAsked();
    passes(-1.5 * anHour);
    comeBack();
    await notAsked();
    passes(0.5 * anHour);
    comeBack();
    await isAsked();
  });

  test('later holds for one version only', async () => {
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next };
    open();
    await isAsked();
    press('Later');
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    act(() => changeUpdate({ step: 'waits-for-rest', release: '2026-12-25-ba9876543210' }));
    await isAsked();
  });

  test('later in the notification counts as well', async () => {
    const putOffAt = now - anHour / 2;
    phone.update = { ...phone.update, step: 'put-off', release: next, putOffAt };
    open();
    await notAsked();
    passes(anHour / 2);
    comeBack();
    await isAsked();
  });

  test('an install that fails says why and can be tried again', async () => {
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next };
    open();
    await isAsked();
    press('Update now');
    act(() => changeUpdate({ step: 'refused', detail: 'INSTALL_FAILED_OLDER_SDK' }));
    expect(
      await screen.findByText(/did not install it: INSTALL_FAILED_OLDER_SDK/),
    ).toBeOnTheScreen();
    expect(placeBeforeUpdate()).toBeUndefined();
    press('Try again');
    expect(installs()).toEqual(['install', 'install']);
  });

  test('a hub that is silent for a moment matters only after a press', async () => {
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next };
    open();
    await isAsked();
    act(() => changeUpdate({ step: 'hub-away' }));
    expect(screen.getByText(question)).toBeOnTheScreen();
    press('Update now');
    act(() => changeUpdate({ step: 'downloading' }));
    act(() => changeUpdate({ step: 'hub-away' }));
    expect(await screen.findByText('The update did not work')).toBeOnTheScreen();
  });

  test.each(['current', 'downloading', 'installing', 'refused', 'hub-away'] as const)(
    '%s does not open the question',
    async (step) => {
      phone.update = { ...phone.update, step, release: next };
      open();
      await notAsked();
    },
  );

  test('it waits while the app is in the background', async () => {
    appState.change('background');
    phone.update = { ...phone.update, step: 'waits-for-rest', release: next };
    open();
    await notAsked();
    appState.change('active');
    await isAsked();
  });

  test('it waits for the end of a call, a terminal and what somebody types', async () => {
    jest.useFakeTimers({ doNotFake: ['queueMicrotask'] });
    const waits = () => act(() => jest.advanceTimersByTimeAsync(10_000));
    const isThere = () => screen.queryByText(question) !== null;
    nextPageIs('/terminal');
    open();
    type('half a name');
    phone.isOnCall = true;
    act(() => changeUpdate({ step: 'waits-for-rest', release: next }));
    await waits();
    nextPageIs('/devices');
    comeBack();
    await waits();
    type('');
    await waits();
    expect(isThere()).toBe(false);
    phone.isOnCall = false;
    await waits();
    expect(isThere()).toBe(true);
    jest.useRealTimers();
  });

  test('it looks when the app comes to the front, and not in a hurry', async () => {
    jest.useFakeTimers({ doNotFake: ['queueMicrotask'] });
    const waits = (millis: number) => act(() => jest.advanceTimersByTimeAsync(millis));
    open();
    await waits(1_000);
    comeBack();
    await waits(1_000);
    comeBack();
    expect(phone.updateCalls).toEqual(['look']);
    await waits(8_000);
    expect(phone.updateCalls).toEqual(['look', 'look']);
    await waits(10_000);
    expect(phone.updateCalls).toHaveLength(2);
    comeBack();
    expect(phone.updateCalls).toHaveLength(3);
    jest.useRealTimers();
  });

  test('it looks when the hub has another version, but not beside a download', async () => {
    open();
    const hear = (release?: string) =>
      act(() => lastSocket().receiveEvent('ready', release ? { release } : undefined));
    passes(10_000);
    hear('2026-12-22-0123456789ab');
    hear();
    expect(phone.updateCalls).toEqual(['look']);
    hear(next);
    expect(phone.updateCalls).toEqual(['look', 'look']);
    act(() => changeUpdate({ step: 'downloading', release: next }));
    await hub.untilQuiet();
    passes(10_000);
    hear('2026-12-25-ba9876543210');
    expect(phone.updateCalls).toEqual(['look', 'look']);
  });
});

describe('on the desktop', () => {
  afterEach(closeAll);

  const ready = { step: 'ready', release: next, reason: 'the window is open' } as const;

  test('the open window asks, and a press installs', async () => {
    open();
    await shell.show({ update: ready });
    await isAsked();
    expect(screen.queryByText(/Terminals and agents/)).toBeNull();
    press('Update now');
    await waitFor(() => expect(shell.calls.installUpdate).toHaveBeenCalledTimes(1));
    await shell.show({ update: { step: 'installing', release: next } });
    expect(await screen.findByText('The new version is being installed')).toBeOnTheScreen();
  });

  test('it says when work on this computer would end', async () => {
    const status = { state: 'linked', device: 'n1', capabilities: ['terminal'] } as const;
    open();
    await shell.show({ nodeReport: { status, missing: [] }, update: ready });
    expect(await screen.findByText(/Terminals and agents that this app runs/)).toBeOnTheScreen();
  });

  test('later is told to the app', async () => {
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    press('Later');
    await waitFor(() => expect(shell.calls.putOffUpdate).toHaveBeenCalledTimes(1));
    expect(shell.calls.installUpdate).not.toHaveBeenCalled();
    await notAsked();
  });

  test('later is over an hour after it, when the window comes back', async () => {
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    press('Later');
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    comeBack();
    await notAsked();
    passes(anHour);
    comeBack();
    await isAsked();
  });

  test('later in the notification of the system counts from when the page sees it', async () => {
    open();
    await shell.show({ update: { step: 'put-off', release: next } });
    await notAsked();
    passes(anHour);
    comeBack();
    await isAsked();
  });

  test('the window looks for a version when it comes to the front', async () => {
    open();
    await shell.show({});
    expect(shell.calls.checkForUpdate).toHaveBeenCalledTimes(1);
    passes(10_000);
    comeBack();
    expect(shell.calls.checkForUpdate).toHaveBeenCalledTimes(2);
  });

  test('it names the size of its own package, and the time of the last update', async () => {
    const app = { name: 'tsynapse', version: '1.2.4', signature: 's', sha256: 'a'.repeat(64) };
    hub.answer('get', '/programs', {
      version: next,
      items: [],
      apps: [
        { ...app, os: 'linux', arch: 'amd64', bundle: 'appimage', sizeBytes: 99_000_000 },
        { ...app, os: 'linux', arch: 'amd64', bundle: 'deb', sizeBytes: 12_000_000 },
      ],
    });
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    press('Update now');
    passes(40_000);
    screen.unmount();
    useDesktopStore.setState({ state: undefined });
    open();
    const after = '2026-12-25-ba9876543210';
    await shell.show({ release: next, update: { step: 'on-hub', release: after } });
    expect(await screen.findByText('12 MB. Last time this took 40 seconds.')).toBeOnTheScreen();
  });

  test('a hub that restarts does not take the question away', async () => {
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    await shell.show({ update: { step: 'hub-away', reason: 'the hub did not answer' } });
    expect(screen.getByText(question)).toBeOnTheScreen();
    press('Update now');
    await shell.show({ update: { step: 'hub-away', reason: 'the hub did not answer' } });
    expect(
      await screen.findByText('The new version did not come: the hub did not answer.'),
    ).toBeOnTheScreen();
    expect(shell.calls.putOffUpdate).not.toHaveBeenCalled();
  });
});

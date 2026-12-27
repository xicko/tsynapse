import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { TextField } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useState } from 'react';

import { closeSheets } from '@/navigation/close-sheets';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { changeUpdate, phone, resetPhone } from '@/testing/fake-phone';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { UpdateQuestion } from './update-question';

jest.mock('expo-router', () => ({ usePathname: jest.fn(() => '/devices') }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const appState = installFakeAppState();
const next = '2026-12-24-ba9876543210';
const question = 'Do you want to update?';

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

beforeEach(() => {
  resetPhone();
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
    expect(screen.getByText(/Last time this took 80 seconds\./)).toBeOnTheScreen();
    const cat = screen.getByTestId('quiet cat looksAround', { includeHiddenElements: true });
    press('Update now');
    expect(phone.updateCalls).toEqual(['install']);
    act(() => changeUpdate({ step: 'downloading', doneBytes: 20_000_000 }));
    expect(await screen.findByRole('progressbar')).toHaveProp('aria-valuenow', 25);
    expect(screen.getByText('25%', { includeHiddenElements: true })).toBeOnTheScreen();
    expect(cat).toBeOnTheScreen();
    act(() => changeUpdate({ step: 'installing' }));
    expect(await screen.findByText(/You can go on using the app\./)).toBeOnTheScreen();
    press('Hide');
    await waitFor(() => expect(screen.queryByText(/is being installed/)).not.toBeOnTheScreen());
    expect(phone.updateCalls).toEqual(['install']);
  });

  test('later is told to the phone, which knows when it is over', async () => {
    phone.update = { ...phone.update, step: 'switched-off', release: next };
    open();
    await isAsked();
    press('Later');
    await waitFor(() => expect(phone.updateCalls).toEqual(['later']));
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    await notAsked();
    act(() => changeUpdate({ step: 'waits-for-rest' }));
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
    press('Try again');
    expect(phone.updateCalls).toEqual(['install', 'install']);
  });

  test.each(['current', 'put-off', 'waits-for-wifi', 'downloading', 'installing'] as const)(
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

  test('it does not disturb a terminal or somebody who types', async () => {
    nextPageIs('/terminal');
    open();
    act(() => changeUpdate({ step: 'waits-for-rest', release: next }));
    await notAsked();
    nextPageIs('/devices');
    type('half a name');
    comeBack();
    await notAsked();
    type('');
    comeBack();
    await isAsked();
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

  test('later is over when the app offers the version again', async () => {
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    press('Later');
    await shell.show({ update: { step: 'put-off', release: next } });
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
  });

  test('a question that a restart of the hub closed comes back', async () => {
    open();
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    await shell.show({ update: { step: 'hub-away', reason: 'the hub did not answer' } });
    await waitFor(() => expect(screen.queryByText(question)).not.toBeOnTheScreen());
    await shell.show({ update: { step: 'on-hub', release: next } });
    await isAsked();
    expect(shell.calls.putOffUpdate).not.toHaveBeenCalled();
  });
});

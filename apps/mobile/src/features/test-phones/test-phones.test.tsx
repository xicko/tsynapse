import type { PhoneUse, TestPhone, TestPhoneList } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { useRemoteStore } from '@/features/remote/remote-store';
import { openApp } from '@/testing/open-app';
import { answerAsConnected, openShellTab, phone } from '@/testing/open-shell-tab';

import { installFakeAgents } from '../agents/testing/fake-agents';
import { openGlance } from '../agents/testing/message-field';

const mockAuthenticate = jest.fn(() => Promise.resolve({ success: true }));

jest.mock('expo-local-authentication', () => ({
  ...jest.requireActual<object>('expo-local-authentication'),
  getEnrolledLevelAsync: () => Promise.resolve(3),
  authenticateAsync: () => mockAuthenticate(),
}));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;
const phonePath = '/test-phones/{deviceId}';
const usePath = '/test-phones/{deviceId}/use';
const stopButton = { name: 'Stop the agent on phone' };

let known: TestPhoneList;

const marked: TestPhone = {
  deviceId: phone.id,
  allowedAt: '2026-01-02T03:04:05Z',
  allowedBy: 'my tablet',
};

const usageOf = (sessionId: string): PhoneUse => ({
  sessionId,
  nodeId: 'desk',
  title: 'Try the new checkout',
  since: '2026-01-02T03:04:05Z',
  usedAt: '2026-01-02T03:04:05Z',
});

const usedBy = (sessionId: string): TestPhone => ({ ...marked, use: usageOf(sessionId) });

const theSwitch = () => screen.findByRole('switch', { name: 'For tests by agents' });

async function openPhone() {
  await openApp(hub, `/devices/${phone.id}?tab=settings`);
  await screen.findByRole('switch', { name: 'Battery sync' });
}

beforeEach(() => {
  known = { items: [] };
  mockAuthenticate.mockClear();
  sure.mockReset().mockResolvedValue(true);
  answerAsConnected(hub, [phone]);
  hub.answer('get', '/devices/{deviceId}', phone);
  hub.answer('get', '/test-phones', () => known);
});

describe('a phone for tests', () => {
  test('is marked after a plain warning and the lock of this device', async () => {
    hub.answer('put', phonePath, () => {
      known = { items: [marked] };
      return undefined;
    });
    await openPhone();
    expect(await theSwitch()).not.toBeChecked();
    fireEvent.press(await theSwitch());
    await waitFor(async () => expect(await theSwitch()).toBeChecked());
    expect(sure.mock.calls[0]?.[0].message).toMatch(/all notifications.*those with your accounts/);
    expect(mockAuthenticate).toHaveBeenCalledTimes(1);
    expect(screen.getByText(/^Allowed by my tablet/)).toBeOnTheScreen();
  });

  test('stays as it was after a no to the warning or to the lock', async () => {
    sure.mockResolvedValueOnce(false);
    mockAuthenticate.mockResolvedValueOnce({ success: false });
    await openPhone();
    fireEvent.press(await theSwitch());
    await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
    fireEvent.press(await theSwitch());
    await waitFor(() => expect(mockAuthenticate).toHaveBeenCalledTimes(1));
    expect(hub.countOf('put', phonePath)).toBe(0);
  });

  test('is taken from the agents without a question', async () => {
    known = { items: [marked] };
    hub.answer('delete', phonePath, () => {
      known = { items: [] };
      return undefined;
    });
    await openPhone();
    fireEvent.press(await theSwitch());
    await waitFor(async () => expect(await theSwitch()).not.toBeChecked());
    expect(sure).not.toHaveBeenCalled();
  });

  test('cannot be marked here, and it says why, but can be taken back here', async () => {
    const refusal = 'only a phone or tablet can allow this';
    known = { items: [], refusal };
    await openPhone();
    expect(await theSwitch()).toBeDisabled();
    expect(screen.getByText('Only a phone or tablet can allow this.')).toBeOnTheScreen();

    await hub.connect();
    known = { items: [marked], refusal };
    hub.publish({ type: 'test-phones.updated', data: undefined });
    await waitFor(async () => expect(await theSwitch()).toBeEnabled());
  });

  test('is not offered by an older hub', async () => {
    hub.fail('get', '/test-phones', 404);
    await openPhone();
    await waitFor(() => expect(hub.countOf('get', '/test-phones')).toBeGreaterThan(0));
    expect(screen.queryByRole('switch', { name: 'For tests by agents' })).toBeNull();
  });
});

describe('an agent on a phone', () => {
  const takeBack = () => {
    known = { items: [{ ...marked, restsUntil: new Date(Date.now() + 600_000).toISOString() }] };
    return undefined;
  };

  test('is on the page of the phone and stops at once, until the owner allows it again', async () => {
    known = { items: [usedBy('0197a000-0000-7000-8000-000000000001')] };
    hub.answer('delete', usePath, takeBack);
    hub.answer('put', phonePath, () => {
      known = { items: [marked] };
      return undefined;
    });
    await openShellTab(hub, 'Actions');
    expect(await screen.findByText(/: Try the new checkout$/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', stopButton));
    expect(await screen.findByText('Taken back from the agents')).toBeOnTheScreen();
    expect(sure).not.toHaveBeenCalled();
    fireEvent.press(screen.getByRole('button', { name: 'Allow it now' }));
    await waitFor(() =>
      expect(screen.queryByText('Taken back from the agents')).not.toBeOnTheScreen(),
    );
  });

  test('is in its session, and the stop there takes the phone back', async () => {
    const session = agents.session();
    known = { items: [usedBy(session.id)] };
    hub.answer('delete', usePath, takeBack);
    await agents.open(`/agents/${session.id}`);
    await openGlance(/^phone in use$/);
    fireEvent.press(await screen.findByRole('button', stopButton));
    await waitFor(() => expect(screen.queryByText('Uses phone')).not.toBeOnTheScreen());
    expect(hub.countOf('delete', usePath)).toBe(1);
  });

  test('is simulated only for its session, which can stop it', async () => {
    const session = agents.session();
    known = { items: [], simulated: [usageOf(session.id)] };
    hub.answer('delete', '/simulated-phones/{sessionId}', () => {
      known = { items: [] };
      return undefined;
    });
    await agents.open(`/agents/${session.id}`);
    await openGlance(/^Simulated phone in use$/);
    fireEvent.press(await screen.findByRole('button', { name: 'Stop the simulated phone' }));
    await waitFor(() => expect(screen.queryByText('Uses a simulated phone')).not.toBeOnTheScreen());
    expect(hub.countOf('delete', '/simulated-phones/{sessionId}')).toBe(1);
  });

  test('is not in another session', async () => {
    const session = agents.session();
    const other = agents.session().id;
    known = { items: [usedBy(other)], simulated: [usageOf(other)] };
    await agents.open(`/agents/${session.id}`);
    await waitFor(() => expect(hub.countOf('get', '/test-phones')).toBeGreaterThan(0));
    expect(screen.queryByText(/ in use$/)).not.toBeOnTheScreen();
  });

  test('can be watched from its session', async () => {
    const session = agents.session();
    known = { items: [usedBy(session.id)] };
    await agents.open(`/agents/${session.id}`);
    await openGlance(/^phone in use$/);
    fireEvent.press(await screen.findByRole('button', { name: 'See the screen of phone' }));
    await waitFor(() =>
      expect(useRemoteStore.getState().screenRequest).toEqual({ deviceId: phone.id }),
    );
    expect(useRemoteStore.getState().deviceId).toBe(phone.id);
  });
});

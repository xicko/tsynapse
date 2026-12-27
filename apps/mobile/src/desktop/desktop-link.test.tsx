import { act, screen, waitFor } from '@testing-library/react-native';
import { usePathname } from 'expo-router';

import { useHubStore } from '@/hub/hub-store';
import { saveRoute } from '@/hub/saved-route';
import { saveLanguage } from '@/language/language';
import { installFakeShell } from '@/testing/fake-shell';
import { renderInApp } from '@/testing/render-in-app';
import { useThemeStore } from '@/theme/theme-store';

import { DesktopLink } from './desktop-link';
import { useDesktopStore } from './desktop-store';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  usePathname: jest.fn(() => '/devices'),
}));
jest.mock('@/navigation/own-window', () => ({ isOwnWindow: () => mockOwnWindow }));
jest.mock('./shell', () => jest.requireActual<object>('@/testing/fake-shell'));

let mockOwnWindow = false;
const shell = installFakeShell();

beforeEach(() => {
  mockOwnWindow = false;
  jest.mocked(usePathname).mockReturnValue('/devices');
});

test('the desktop app follows the hub, the theme and the color of the page', async () => {
  act(() => useHubStore.getState().saveHubUrl('http://one.test:7420'));
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(useDesktopStore.getState().state?.hub).toBe('http://one.test:7420'));
  act(() => useHubStore.getState().saveHubUrl('http://two.test:7420'));
  await waitFor(() => expect(useDesktopStore.getState().state?.hub).toBe('http://two.test:7420'));
  await waitFor(() => expect(useDesktopStore.getState().state?.theme).toBe('system'));
  act(() => useThemeStore.getState().choose('light'));
  await waitFor(() => expect(useDesktopStore.getState().state?.theme).toBe('light'));
  act(() => useThemeStore.getState().chooseColor('teal'));
  await waitFor(() => expect(useDesktopStore.getState().state?.color).toBe('teal'));
  expect(shell.calls.watch).toHaveBeenCalledTimes(1);
});

test('the desktop app speaks the language of the page', async () => {
  saveLanguage('mn');
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(useDesktopStore.getState().state?.language).toBe('mn'));
  expect(shell.calls.setLanguage).toHaveBeenCalledTimes(1);
});

test('a window that is open does not undo the language that another one chose', async () => {
  saveLanguage('en');
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(useDesktopStore.getState().state?.language).toBe('en'));
  saveLanguage('mn');
  await act(() => shell.show({ language: 'mn' }));
  expect(shell.calls.setLanguage).not.toHaveBeenCalled();
});

test('the desktop app learns every address of its hub, also a new one', async () => {
  const usual = 'http://100.64.0.1:7420';
  const overIPv6 = 'http://[fd7a:115c:a1e0::1]:7420';
  act(() => useHubStore.getState().saveHubUrl(usual));
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(shell.calls.setHub).toHaveBeenLastCalledWith(usual, []));
  act(() => saveRoute(usual, { hubId: 'hub-1', others: [overIPv6], present: usual, named: [] }));
  await waitFor(() => expect(shell.calls.setHub).toHaveBeenLastCalledWith(usual, [overIPv6]));
  act(() => useHubStore.getState().saveHubUrl('http://100.64.0.9:7420'));
  await waitFor(() =>
    expect(shell.calls.setHub).toHaveBeenLastCalledWith('http://100.64.0.9:7420', []),
  );
});

test('the page works in a browser, where there is no desktop app', () => {
  shell.leave();
  renderInApp(<DesktopLink />);
  expect(shell.calls.watch).not.toHaveBeenCalled();
  expect(useDesktopStore.getState().state).toBeUndefined();
});

test('a refused hub is said, not swallowed', async () => {
  shell.refuse('setHub', 'the settings could not be saved: the disk is full');
  renderInApp(<DesktopLink />);
  expect(await screen.findByText(/the disk is full/)).toBeOnTheScreen();
});

test('the panel hears the state, takes its color, and chooses neither hub nor theme', async () => {
  jest.mocked(usePathname).mockReturnValue('/panel');
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(useDesktopStore.getState().state).toBeDefined());
  expect(shell.calls.setHub).not.toHaveBeenCalled();
  expect(shell.calls.setTheme).not.toHaveBeenCalled();
  expect(shell.calls.setColor).not.toHaveBeenCalled();
  await act(() => shell.show({ color: 'orange' }));
  expect(useThemeStore.getState().color).toBe('orange');
});

test('the window of a session has the theme of the page, and leaves the hub to the main window', async () => {
  mockOwnWindow = true;
  renderInApp(<DesktopLink />);
  await waitFor(() => expect(shell.calls.setTheme).toHaveBeenCalledWith('system'));
  expect(shell.calls.setHub).not.toHaveBeenCalled();
});

import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { ClipboardProblem } from './clipboard-problem';
import { KeptHere } from './kept-here';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const now = Date.now();
const kept = { id: '7', kind: 'code', since: Math.floor(now / 1000) };

test('a text that stayed on this computer is sent only after a press', async () => {
  renderWithHub(hub, <KeptHere now={now} />);
  await shell.show({ kept });
  expect(screen.getByText('Not sent, because it looks like a one-time code')).toBeOnTheScreen();
  expect(shell.calls.sendKept).not.toHaveBeenCalled();
  fireEvent.press(screen.getByRole('button', { name: 'Send this one' }));
  await waitFor(() => expect(shell.calls.sendKept).toHaveBeenCalledWith('7'));
});

test('a computer that cannot share by itself says why', async () => {
  renderWithHub(hub, <ClipboardProblem />);
  await shell.show({ clipboardProblem: 'This desktop does not let an app follow the clipboard.' });
  expect(screen.getByText(/does not let an app follow the clipboard/)).toBeOnTheScreen();
});

test('a browser shows nothing of it', () => {
  shell.leave();
  renderWithHub(hub, <KeptHere now={now} />);
  expect(screen.queryByRole('button')).not.toBeOnTheScreen();
});

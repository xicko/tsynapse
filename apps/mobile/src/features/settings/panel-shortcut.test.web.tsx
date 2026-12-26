import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import type * as FakeShell from '@/testing/fake-shell';
import { installFakeShell } from '@/testing/fake-shell';

import { PanelShortcut } from './panel-shortcut.web';

jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();

function Drawn() {
  const state = useDesktopStore((store) => store.state);
  const found = findShell();
  return found && state ? <PanelShortcut shell={found} state={state} /> : null;
}

const row = () => document.querySelector<HTMLElement>('[aria-label^="Keys for"]');
const press = (init: KeyboardEventInit) =>
  doing(() => window.dispatchEvent(new KeyboardEvent('keydown', { cancelable: true, ...init })));

let remove: () => Promise<void>;

beforeEach(async () => {
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Windows');
  remove = await drawInBrowser(<Drawn />);
  await shell.show({ shortcutProblem: 'Another program uses these keys.' });
});

afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('the next keys with Ctrl, Alt or Cmd open the panel from then on', async () => {
  expect(row()?.getAttribute('aria-label')).toContain('Alt+Shift+C');
  expect(row()?.textContent).toContain('Another program uses these keys.');
  await press({ code: 'KeyV', ctrlKey: true });
  expect(shell.calls.setPanelShortcut).not.toHaveBeenCalled();
  await doing(() => row()?.click());
  await press({ code: 'ControlLeft', ctrlKey: true });
  await press({ code: 'KeyV' });
  expect(shell.calls.setPanelShortcut).not.toHaveBeenCalled();
  await press({ code: 'KeyV', ctrlKey: true, altKey: true });
  expect(shell.calls.setPanelShortcut).toHaveBeenLastCalledWith('Ctrl+Alt+V');
});

test('Esc keeps the keys, and Backspace takes none', async () => {
  await doing(() => row()?.click());
  await press({ code: 'Escape', key: 'Escape' });
  await press({ code: 'Backspace', key: 'Backspace' });
  expect(shell.calls.setPanelShortcut).not.toHaveBeenCalled();
  await doing(() => row()?.click());
  await press({ code: 'Backspace', key: 'Backspace' });
  expect(shell.calls.setPanelShortcut).toHaveBeenLastCalledWith(null);
});

import { HasKeyboard } from '@/navigation/details/side';
import { followTyping } from '@/features/remote/screen/player/typing';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { useOneKeyStore } from './one-key-store';
import { useNewKey } from './use-new-key';

const begin = jest.fn();
const mockPlace = { inApp: false, inFront: true };

jest.mock('expo-router', () => ({ useIsFocused: () => mockPlace.inFront }));
jest.mock('./page-keys', () => ({ hasPageKeys: () => mockPlace.inApp }));

function Page({ enabled = true }: { readonly enabled?: boolean }) {
  useNewKey(begin, enabled);
  return (
    <>
      <input />
      <div className="xterm">
        <textarea />
      </div>
      <main />
    </>
  );
}

const held = { ctrlKey: true };
const part = (name: string) => document.querySelector(name) ?? document.body;

async function press(key: string, keys: KeyboardEventInit = {}, target: Element = document.body) {
  const event = new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true });
  await doing(() => target.dispatchEvent(event));
}

beforeEach(() => {
  begin.mockReset();
  mockPlace.inApp = false;
  mockPlace.inFront = true;
});

test('the app takes the held key, a browser the letter alone, because it keeps the other', async () => {
  const removeBrowser = await drawInBrowser(<Page />);
  await press('n', held);
  expect(begin).not.toHaveBeenCalled();
  await press('n');
  await press('т', { code: 'KeyN' });
  expect(begin).toHaveBeenCalledTimes(2);
  await doing(() => useOneKeyStore.getState().setOn(false));
  await press('n');
  expect(begin).toHaveBeenCalledTimes(2);
  await doing(() => useOneKeyStore.getState().setOn(true));
  await removeBrowser();
  mockPlace.inApp = true;
  const remove = await drawInBrowser(<Page />);
  await press('n');
  expect(begin).toHaveBeenCalledTimes(2);
  await press('n', held);
  await press('т', { ...held, code: 'KeyN' });
  expect(begin).toHaveBeenCalledTimes(4);
  await remove();
});

test.each([true, false])('it rests in a field, a terminal and a remote screen', async (inApp) => {
  mockPlace.inApp = inApp;
  const remove = await drawInBrowser(<Page />);
  const sent = jest.fn();
  const screen = part('main');
  const { field, stop } = followTyping(screen as HTMLElement, 'Phone', sent);
  for (const target of [part('input'), part('textarea'), field]) {
    await press('n', inApp ? held : {}, target);
  }
  expect(begin).not.toHaveBeenCalled();
  stop();
  await remove();
});

test('only the page in front, the active side and what can begin have the key', async () => {
  for (const [inFront, active, enabled] of [
    [false, true, true],
    [true, false, true],
    [true, true, false],
  ]) {
    mockPlace.inFront = inFront ?? true;
    const remove = await drawInBrowser(
      <HasKeyboard value={active ?? true}>
        <Page enabled={enabled ?? true} />
      </HasKeyboard>,
    );
    await press('n');
    await remove();
  }
  expect(begin).not.toHaveBeenCalled();
});

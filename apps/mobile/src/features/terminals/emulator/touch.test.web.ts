import {
  centreOf,
  createHost,
  installBrowser,
  placeAtOrigin,
  resizeHost,
} from '../testing/create-host';
import { openEmulator } from '../testing/open-emulator';

beforeAll(installBrowser);
beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

async function openPhone(output: string) {
  const terminal = openEmulator(createHost(40, 10), { touch: true });
  const { host, events } = terminal;
  const target = host.querySelector('.xterm-screen');
  if (!target) throw new Error('The terminal has no screen');
  placeAtOrigin(target, 40, 10);
  terminal.begin(1);
  await terminal.print(1, output);

  const send = (type: string, points: readonly (readonly [column: number, row: number])[]) => {
    const touches = points.map(([column, row]) => centreOf(column, row));
    const event = Object.assign(new Event(type, { bubbles: true, cancelable: true }), { touches });
    Object.defineProperty(event, 'timeStamp', { value: performance.now() });
    target.dispatchEvent(event);
    return event;
  };

  return {
    ...terminal,
    send,
    shown: () =>
      Array.from(host.querySelectorAll('.xterm-rows > div'), (row) => row.textContent.trimEnd()),
    copied: () => {
      terminal.run({ do: 'copy' });
      return events.onCopy.mock.calls.at(-1)?.[0];
    },
  };
}

const numbered = Array.from({ length: 50 }, (_, line) => `line ${line}`).join('\r\n');

describe('a finger that moves', () => {
  test('scrolls through the output instead of selecting it', async () => {
    const { send, shown, settle, events } = await openPhone(numbered);
    expect(shown().at(-1)).toBe('line 49');
    send('touchstart', [[5, 2]]);
    expect(send('touchmove', [[5, 7]]).defaultPrevented).toBe(true);
    await settle();
    expect(shown().at(-1)).toBe('line 44');
    expect(events.onSelection).not.toHaveBeenCalled();
  });

  test.each([
    { calm: false, rolls: true },
    { calm: true, rolls: false },
  ])('lets the output roll on after it: $rolls, less motion: $calm', async ({ calm, rolls }) => {
    const { send, shown, settle } = await openPhone(numbered);
    const wish = Object.assign(window.matchMedia(''), { matches: calm });
    const asked = jest.spyOn(window, 'matchMedia').mockReturnValue(wish);
    send('touchstart', [[5, 2]]);
    send('touchmove', [[5, 3]]);
    jest.advanceTimersByTime(20);
    send('touchmove', [[5, 4]]);
    send('touchend', []);
    await settle();
    expect(shown().at(-1) !== 'line 47').toBe(rolls);
    asked.mockRestore();
  });

  test('sends arrow keys to a full-screen program, which cannot scroll', async () => {
    const { send, typed } = await openPhone('\x1b[?1049hfull screen');
    send('touchstart', [[5, 7]]);
    send('touchmove', [[5, 4]]);
    expect(typed().join('')).toBe('\x1b[B'.repeat(3));
  });

  test('turns the wheel for a program that asked for the mouse', async () => {
    const { send, typed } = await openPhone('\x1b[?1049h\x1b[?1000h\x1b[?1006hmouse');
    send('touchstart', [[5, 4]]);
    send('touchmove', [[5, 5]]);
    expect(typed().join('')).toBe('\x1b[<64;6;6M');
  });

  test('stops doing anything once a second finger is there', async () => {
    const { send, shown, settle } = await openPhone(numbered);
    send('touchstart', [[5, 2]]);
    send('touchmove', [
      [5, 7],
      [9, 7],
    ]);
    send('touchmove', [[5, 9]]);
    await settle();
    expect(shown().at(-1)).toBe('line 49');
  });
});

describe('a finger that rests', () => {
  test('selects a word, and more when it moves on', async () => {
    const { send, copied, events } = await openPhone('cat /srv/notes.txt | wc -l');
    send('touchstart', [[8, 0]]);
    jest.advanceTimersByTime(500);
    expect(events.onSelection).toHaveBeenCalledWith(true);
    expect(copied()).toBe('/srv/notes.txt');

    send('touchend', []);
    send('touchstart', [[8, 0]]);
    jest.advanceTimersByTime(500);
    send('touchmove', [[22, 0]]);
    expect(copied()).toBe('/srv/notes.txt | wc');
    send('touchend', []);

    send('touchstart', [[8, 0]]);
    jest.advanceTimersByTime(500);
    send('touchmove', [[0, 0]]);
    expect(copied()).toBe('cat /srv/notes.txt');
  });

  test('says so again when it selects the word that was just copied', async () => {
    const { send, copied, events } = await openPhone('word');
    const press = () => {
      send('touchstart', [[1, 0]]);
      jest.advanceTimersByTime(500);
      send('touchend', []);
    };
    press();
    copied();
    expect(events.onSelection).toHaveBeenLastCalledWith(false);
    press();
    expect(events.onSelection).toHaveBeenLastCalledWith(true);
  });

  test.each([20, 6])('keeps the word when the height becomes %d rows', async (rows) => {
    const { host, send, settle, copied, events } = await openPhone(numbered);
    send('touchstart', [[1, 9]]);
    jest.advanceTimersByTime(500);
    send('touchend', []);
    resizeHost(host, 40, rows);
    await settle();
    expect(events.onResize).toHaveBeenCalledWith({ columns: 40, rows });
    expect(events.onSelection.mock.calls).toEqual([[true]]);
    expect(copied()).toBe('line');
  });

  test('forgets what a full-screen program draws anew for another height', async () => {
    const { host, send, settle, events } = await openPhone('\x1b[?1049hfull screen');
    send('touchstart', [[1, 0]]);
    jest.advanceTimersByTime(500);
    send('touchend', []);
    resizeHost(host, 40, 20);
    await settle();
    expect(events.onSelection).toHaveBeenLastCalledWith(false);
  });

  test('does not open the keyboard when it is lifted', async () => {
    const { send } = await openPhone('word');
    send('touchstart', [[1, 0]]);
    jest.advanceTimersByTime(500);
    expect(send('touchend', []).defaultPrevented).toBe(true);
  });
});

test('a short touch stays a tap', async () => {
  const { send, events } = await openPhone('word');
  expect(send('touchstart', [[1, 0]]).defaultPrevented).toBe(false);
  jest.advanceTimersByTime(100);
  expect(send('touchend', []).defaultPrevented).toBe(false);
  jest.advanceTimersByTime(5_000);
  expect(events.onSelection).not.toHaveBeenCalled();
});

test('nothing is selected once the terminal is gone', async () => {
  const { send, emulator, events } = await openPhone('word');
  send('touchstart', [[1, 0]]);
  emulator.dispose();
  jest.advanceTimersByTime(5_000);
  expect(events.onSelection).not.toHaveBeenCalled();
});

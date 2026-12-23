import { createHost, installBrowser } from '../testing/create-host';
import { openEmulator, pressKey } from '../testing/open-emulator';

import { createStrictField } from './strict-field';

const erase = '\x7f';

beforeAll(installBrowser);
beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

function openPhone(screenReader = false) {
  const terminal = openEmulator(createHost(), { touch: true, screenReader });
  const { field, run } = terminal;
  terminal.begin(1);
  run({ do: 'focus' });

  const change = (value: string, caret: number, inputType: string, data: string | null) => {
    const before = new InputEvent('beforeinput', {
      inputType,
      data,
      bubbles: true,
      cancelable: inputType !== 'insertCompositionText',
    });
    if (!field.dispatchEvent(before)) return;
    field.value = value;
    field.setSelectionRange(caret, caret);
    field.dispatchEvent(new InputEvent('input', { inputType, data, bubbles: true }));
  };
  const caret = () => field.selectionStart ?? 0;
  const replace = (count: number, text: string, inputType = 'insertText') => {
    const at = caret();
    const value = field.value.slice(0, at - count) + text + field.value.slice(at);
    change(value, at - count + text.length, inputType, text);
  };

  return {
    ...terminal,
    replace,
    commit: (text: string) => replace(0, text),
    compose: (typed: string, text: string) => replace(typed.length, text, 'insertCompositionText'),
    composing: (active: boolean) =>
      field.dispatchEvent(new Event(active ? 'compositionstart' : 'compositionend')),
    rubOut: () => replace(1, '', 'deleteContentBackward'),
    press: (key: string, keyCode: number, held?: KeyboardEventInit) =>
      pressKey(field, key, keyCode, held),
  };
}

test('the field asks for the keyboard of passwords, which has no words to suggest', () => {
  const types: string[] = [];
  const observer = jest
    .spyOn(HTMLInputElement.prototype, 'type', 'set')
    .mockImplementation((type) => void types.push(type));
  const field = createStrictField();
  observer.mockRestore();
  expect(types).toEqual(['password', 'text']);
  expect(field.getAttribute('autocomplete')).toBe('off');
  expect(field.getAttribute('autocorrect')).toBe('off');
  expect(field.getAttribute('autocapitalize')).toBe('off');
  expect(field.getAttribute('spellcheck')).toBe('false');
});

describe('letters', () => {
  test('reach the shell one by one, exactly as they were typed', () => {
    const { commit, typed } = openPhone();
    for (const letter of 'ro.product  $é😀') commit(letter);
    expect(typed()).toEqual(Array.from('ro.product  $é😀'));
  });

  test('that a keyboard composes are sent at once, and only the changed end again', () => {
    const { compose, composing, commit, typed } = openPhone();
    composing(true);
    compose('', 'r');
    compose('r', 're');
    compose('re', 'rep');
    compose('rep', 'ren');
    composing(false);
    commit(' ');
    expect(typed()).toEqual(['r', 'e', 'p', erase, 'n', ' ']);
  });

  test('that a keyboard replaces are erased by character, not by code unit', () => {
    const { commit, replace, typed } = openPhone();
    commit('a😀');
    replace(2, '😁');
    expect(typed()).toEqual(['a😀', erase, '😁']);
  });

  test('typed for a long time stay correct', () => {
    const { commit, field, typed } = openPhone();
    for (let count = 0; count < 600; count += 1) commit(String(count % 10));
    expect(typed().join('')).toBe('0123456789'.repeat(60));
    expect(field.value.length).toBeLessThan(300);
  });
});

describe('the erase key', () => {
  test('works as often as it is pressed, also with nothing typed before', () => {
    const { rubOut, typed } = openPhone();
    for (let count = 0; count < 40; count += 1) rubOut();
    expect(typed()).toEqual(Array.from({ length: 40 }, () => erase));
  });

  test('of a keyboard with real keys erases once', () => {
    const { press, typed } = openPhone();
    expect(press('Backspace', 8).defaultPrevented).toBe(true);
    expect(typed()).toEqual([erase]);
  });

  test('erases once for a screen reader too', () => {
    const { press, typed } = openPhone(true);
    expect(press('Backspace', 8).defaultPrevented).toBe(true);
    expect(typed()).toEqual([erase]);
  });
});

describe('Enter', () => {
  test('is sent once, and the line is forgotten', () => {
    const { commit, press, field, typed } = openPhone();
    const empty = field.value;
    commit('ls');
    expect(press('Enter', 13).defaultPrevented).toBe(true);
    expect(typed()).toEqual(['ls', '\r']);
    expect(field.value).toBe(empty);
  });

  test.each(['insertLineBreak', 'insertParagraph'])('also arrives as %s', (inputType) => {
    const { field, typed } = openPhone();
    const event = new InputEvent('beforeinput', { inputType, cancelable: true });
    field.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(true);
    expect(typed()).toEqual(['\r']);
  });

  test('also arrives as text', () => {
    const { commit, typed } = openPhone();
    commit('\n');
    expect(typed()).toEqual(['\r']);
  });
});

test('several lines from the clipboard of the keyboard are a paste, not typing', () => {
  const { commit, events, typed } = openPhone();
  commit('one\ntwo');
  expect(events.onPaste).toHaveBeenCalledWith('one\ntwo');
  expect(typed()).toEqual([]);
});

describe('control characters in inserted text', () => {
  test.each(['echo one\x0f', '\x15\x1b[201~two\x03', '\u009b201~'])(
    'make it a paste: %j',
    (text) => {
      const { commit, events, typed, field } = openPhone();
      const empty = field.value;
      commit(text);
      expect(events.onPaste.mock.calls).toEqual([[text]]);
      expect(typed()).toEqual([]);
      expect(field.value).toBe(empty);
    },
  );

  test('are left out when the keyboard cannot be stopped', () => {
    const { compose, composing, typed } = openPhone();
    composing(true);
    compose('', 'l\x0fs\x1b');
    compose('l\x0fs\x1b', 'cd');
    composing(false);
    expect(typed()).toEqual(['ls', erase + erase, 'cd']);
  });

  test('do not include a tab', () => {
    const { commit, events, typed } = openPhone();
    commit('\t');
    expect(typed()).toEqual(['\t']);
    expect(events.onPaste).not.toHaveBeenCalled();
  });
});

describe('other keys of a connected keyboard', () => {
  test('follow the mode of the program', async () => {
    const { press, print, typed } = openPhone();
    press('ArrowUp', 38);
    await print(1, '\x1b[?1h');
    press('ArrowUp', 38);
    press('c', 67, { ctrlKey: true });
    press('Tab', 9);
    expect(typed()).toEqual(['\x1b[A', '\x1bOA', '\x03', '\t']);
  });

  test('that only write text are left to the field', () => {
    const { press, typed } = openPhone();
    for (const key of ['a', ' ', 'Dead', 'Unidentified', 'Process']) {
      expect(press(key, 229).defaultPrevented).toBe(false);
    }
    expect(press('a', 65, { isComposing: true }).defaultPrevented).toBe(false);
    expect(typed()).toEqual([]);
  });

  test('work after an accent that was typed with two keys', () => {
    const { press, commit, typed } = openPhone();
    press('Dead', 229);
    commit('é');
    press('Enter', 13);
    expect(typed()).toEqual(['é', '\r']);
  });
});

describe('the focus', () => {
  test('goes to the strict field, and the terminal knows about it', async () => {
    const { field, host, print, run, typed } = openPhone();
    expect(document.activeElement).toBe(field);
    expect(host.querySelector('textarea')).toHaveProperty('tabIndex', -1);
    await print(1, '\x1b[?1004h');
    run({ do: 'blur' });
    expect(document.activeElement).not.toBe(field);
    run({ do: 'focus' });
    run({ do: 'focus' });
    expect(typed()).toEqual(['\x1b[I', '\x1b[O', '\x1b[I']);
  });

  test('leaves a tap next to the cursor to the output, where a link may be', () => {
    const { host, field } = openEmulator(createHost(), { touch: true });
    const fields = [field, host.querySelector('textarea')];
    expect(fields.map((some) => some?.style.pointerEvents)).toEqual(['none', 'none']);
  });

  test('has the name of the terminal', () => {
    expect(openPhone().field.getAttribute('aria-label')).toBe('Terminal on desk');
  });
});

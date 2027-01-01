import { TextBox } from '@tsynapse/ui/fields/text-box';
import { useState } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const lineHeight = 20;
const linesOf = (field: HTMLTextAreaElement) => field.value.split('\n').length;

function Field({ mostLines }: { readonly mostLines?: number }) {
  const [text, setText] = useState('');
  return (
    <TextBox
      label="Message"
      minH={0}
      value={text}
      onChangeText={setText}
      {...(mostLines === undefined ? {} : { mostLines })}
    />
  );
}

const field = () => {
  const found = document.querySelector('textarea');
  if (!found) throw new Error('there is no field');
  return found;
};

function write(text: string) {
  Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(field(), text);
  field().dispatchEvent(new Event('input', { bubbles: true }));
}

const shown = () => [field().style.height, field().style.overflowY];

beforeEach(() => {
  Object.defineProperty(HTMLTextAreaElement.prototype, 'scrollHeight', {
    configurable: true,
    get(this: HTMLTextAreaElement) {
      return linesOf(this) * lineHeight;
    },
  });
});

afterEach(() => {
  Reflect.deleteProperty(HTMLTextAreaElement.prototype, 'scrollHeight');
  Reflect.deleteProperty(globalThis, 'CSS');
});

test('without field-sizing the field follows its text up to the limit and back', async () => {
  const remove = await drawInBrowser(<Field mostLines={6} />, 390, 844);
  expect(shown()).toEqual(['20px', 'hidden']);
  expect(field().rows).toBe(1);

  await doing(() => write('a\nb\nc'));
  expect(shown()).toEqual(['60px', 'hidden']);

  await doing(() => write('line\n'.repeat(20)));
  expect(shown()).toEqual(['158px', 'auto']);

  await doing(() => write(''));
  expect(shown()).toEqual(['20px', 'hidden']);
  expect(field().parentElement?.style.minHeight).toBe('');
  await remove();
});

test('a wide window lets the field grow to 40 % of its height', async () => {
  const remove = await drawInBrowser(<Field mostLines={6} />, 1280, 800);
  await doing(() => write('line\n'.repeat(40)));
  expect(shown()).toEqual(['320px', 'auto']);
  await remove();
});

test('a field without a limit shows its whole text', async () => {
  const remove = await drawInBrowser(<Field />, 390, 844);
  await doing(() => write('line\n'.repeat(39)));
  expect(shown()).toEqual(['800px', 'hidden']);
  await remove();
});

test('a browser with field-sizing does the work itself', async () => {
  Object.assign(globalThis, { CSS: { supports: (name: string) => name === 'field-sizing' } });
  const remove = await drawInBrowser(<Field mostLines={6} />, 390, 844);
  await doing(() => write('a\nb\nc'));
  expect(field().style.height).toBe('');
  await remove();
});

describe('the movement to a new height', () => {
  const animate = jest.fn(() => ({ cancel: jest.fn() }));
  const placed = { top: 0 };

  beforeEach(() => {
    animate.mockClear();
    placed.top = 0;
    Object.assign(HTMLTextAreaElement.prototype, { animate });
    Object.defineProperty(HTMLTextAreaElement.prototype, 'offsetHeight', {
      configurable: true,
      get(this: HTMLTextAreaElement) {
        return linesOf(this) * lineHeight;
      },
    });
    HTMLTextAreaElement.prototype.getBoundingClientRect = function (this: HTMLTextAreaElement) {
      return new DOMRect(0, placed.top, 300, this.offsetHeight);
    };
  });

  afterEach(() => {
    Reflect.deleteProperty(HTMLTextAreaElement.prototype, 'animate');
    Reflect.deleteProperty(HTMLTextAreaElement.prototype, 'offsetHeight');
    Reflect.deleteProperty(HTMLTextAreaElement.prototype, 'getBoundingClientRect');
  });

  test('goes from the old height to the new one', async () => {
    const remove = await drawInBrowser(<Field />, 390, 844);
    await doing(() => write('a\nb'));
    expect(animate).toHaveBeenCalledTimes(1);
    expect(animate).toHaveBeenCalledWith(
      [{ height: '20px' }, { height: '40px' }],
      expect.anything(),
    );
    await remove();
  });

  test('is left out where the new line is past the edge, so the browser scrolls to it', async () => {
    const remove = await drawInBrowser(<Field />, 390, 844);
    placed.top = 810;
    await doing(() => write('a\nb'));
    expect(animate).not.toHaveBeenCalled();
    await remove();
  });
});

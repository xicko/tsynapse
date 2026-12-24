import type { AgentSession } from '@tsynapse/api';
import { View } from 'tamagui';

import { useDraftStore } from '@/drafts/draft-store';
import { useDraft } from '@/drafts/use-draft';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { MultilineField } from '../multiline-field';

import { SuggestionArea, useSuggestionField } from './suggestion-area';
import type { Found } from './use-found';

const names = ['alpha', 'beta', 'gamma'];
const mockFound: Found = {
  items: names.map((name) => ({ name, about: '', insert: `@${name}` })),
};
const mockNothing: Found = { items: [] };

jest.mock('./use-found', () => ({
  useFound: (_: unknown, token: unknown) => (token ? mockFound : mockNothing),
}));
jest.mock('@/hub/hub-session', () => ({ useHub: () => ({ hubUrl: 'http://hub.test' }) }));

const sent = jest.fn();

function Message() {
  const { text, setText } = useDraft('agent/1');
  const { field, takesKey, onLayout } = useSuggestionField();
  return (
    <View onLayout={onLayout}>
      <MultilineField
        label="Message"
        value={text}
        minH={44}
        onChangeText={setText}
        onSubmit={sent}
        takesKey={takesKey}
        {...field}
      />
    </View>
  );
}

const field = () => {
  const found = document.querySelector('textarea');
  if (!found) throw new Error('there is no field');
  return found;
};
const options = () => [...document.querySelectorAll<HTMLElement>('[role=option]')];
const marked = () => options().find((option) => option.getAttribute('aria-selected') === 'true');

const write = (text: string) =>
  doing(() => {
    Reflect.set(HTMLTextAreaElement.prototype, 'value', text, field());
    field().setSelectionRange(text.length, text.length);
    field().dispatchEvent(new Event('input', { bubbles: true }));
  });

async function press(key: string, more: KeyboardEventInit = {}) {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more });
  await doing(() => field().dispatchEvent(event));
  return event.defaultPrevented;
}

let remove: () => Promise<void>;

beforeEach(async () => {
  useDraftStore.setState({ texts: {} });
  sent.mockReset();
  remove = await drawInBrowser(
    <SuggestionArea session={{ id: '1' } as AgentSession} draftName="agent/1">
      <Message />
    </SuggestionArea>,
  );
  await doing(() => field().focus());
});

afterEach(() => remove());

test('the field names its list and the marked option while the list is open', async () => {
  expect(field().getAttribute('role')).toBeNull();
  await write('see @');
  const list = document.querySelector('[role=listbox]');
  expect(list?.getAttribute('aria-label')).toBe('Files');
  expect(field().getAttribute('role')).toBe('combobox');
  expect(field().getAttribute('aria-expanded')).toBe('true');
  expect(field().getAttribute('aria-autocomplete')).toBe('list');
  expect(field().getAttribute('aria-controls')).toBe(list?.id);
  expect(field().getAttribute('aria-activedescendant')).toBe(options()[0]?.id);
  expect(marked()?.textContent).toBe('alpha');
});

test('a caret that leaves the word closes the list', async () => {
  await write('see @');
  expect(options()).toHaveLength(3);
  await doing(() => {
    field().setSelectionRange(1, 1);
    field().dispatchEvent(new KeyboardEvent('keyup', { key: 'Home', bubbles: true }));
  });
  expect(options()).toEqual([]);
});

test('the arrows go round and Enter writes the marked one', async () => {
  await write('see @');
  expect(await press('ArrowDown')).toBe(true);
  expect(marked()?.textContent).toBe('beta');
  await press('ArrowUp');
  await press('ArrowUp');
  expect(marked()?.textContent).toBe('gamma');
  expect(await press('Enter')).toBe(true);
  expect(field().value).toBe('see @gamma ');
  expect(field().selectionStart).toBe(11);
  expect(options()).toEqual([]);
  expect(field().getAttribute('role')).toBeNull();
  expect(await press('Enter')).toBe(false);
});

test('Tab writes too, and Escape closes the list until the next word', async () => {
  await write('@');
  expect(await press('Escape')).toBe(true);
  expect(options()).toEqual([]);
  await write('@a');
  expect(options()).toEqual([]);
  expect(await press('Tab')).toBe(false);
  await write('@a @');
  expect(options()).toHaveLength(3);
  expect(await press('Tab')).toBe(true);
  expect(field().value).toBe('@a @alpha ');
});

test('the shortcut still sends, and a half-written character is left alone', async () => {
  await write('@');
  await press('Enter', { metaKey: true });
  expect(sent).toHaveBeenCalledTimes(1);
  expect(field().value).toBe('@');
  expect(await press('Enter', { isComposing: true })).toBe(false);
  expect(await press('Enter', { shiftKey: true })).toBe(false);
  expect(field().value).toBe('@');
});

test('a click writes without taking the focus from the field', async () => {
  await write('@');
  const down = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
  const [, beta] = options();
  await doing(() => beta?.dispatchEvent(down));
  expect(down.defaultPrevented).toBe(true);
  await doing(() => beta?.click());
  expect(field().value).toBe('@beta ');
  expect(document.activeElement).toBe(field());
});

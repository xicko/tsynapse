import type { AgentSession } from '@tsynapse/api';
import { View } from 'tamagui';

import { useDraftStore } from '@/drafts/draft-store';
import { useDraft } from '@/drafts/use-draft';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { MultilineField } from '../multiline-field';
import { sessionDraft } from '../sessions/session-draft';

import { NextMessage } from './next-message';
import { NextMessageArea, useOffer } from './next-message-area';

jest.mock('@/hub/hub-session', () => ({ useHub: () => ({ hubUrl: 'http://hub.test' }) }));
jest.mock('../sessions/later-queries', () => ({ useLaterMessages: () => ({ messages: [] }) }));
jest.mock('../sessions/waiting-queries', () => ({ useWaitingMessages: () => ({}) }));

const suggestedMessage = 'Run the tests';
const session = { id: '1', state: 'idle', suggestedMessage } as AgentSession;

function Field() {
  const { text, setText } = useDraft(sessionDraft(session.id));
  const offer = useOffer();
  return (
    <View ref={(around) => offer.aroundField(around)}>
      <MultilineField
        label="Message"
        value={text}
        minH={44}
        onChangeText={setText}
        takesKey={offer.takesKey}
      />
    </View>
  );
}

const draw = (width: number) =>
  drawInBrowser(
    <NextMessageArea>
      <NextMessage isAtEnd session={session} />
      <Field />
    </NextMessageArea>,
    width,
  );

const field = () => document.querySelector('textarea');
const chip = () => document.querySelector<HTMLElement>('button');

async function press(key: string, more: KeyboardEventInit = {}) {
  const event = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...more });
  await doing(() => field()?.dispatchEvent(event));
  return event.defaultPrevented;
}

let remove: () => Promise<void>;

beforeEach(() => useDraftStore.setState({ texts: {} }));
afterEach(() => remove());

test('in a wide window Tab takes the message once, and moves on after that', async () => {
  remove = await draw(1280);
  expect(chip()?.getAttribute('aria-keyshortcuts')).toBe('Tab');
  expect(await press('Tab', { shiftKey: true })).toBe(false);
  expect(field()?.value).toBe('');
  expect(await press('Tab')).toBe(true);
  expect(field()?.value).toBe(suggestedMessage);
  expect(field()?.selectionStart).toBe(suggestedMessage.length);
  expect(await press('Tab')).toBe(false);
});

test('a press moves the focus into the field, because the chip goes away', async () => {
  remove = await draw(1280);
  await doing(() => {
    chip()?.focus();
    chip()?.click();
  });
  expect(field()?.value).toBe(suggestedMessage);
  expect(document.activeElement).toBe(field());
});

test('in a narrow window Tab stays the way to the next part of the page', async () => {
  remove = await draw(390);
  expect(chip()?.getAttribute('aria-keyshortcuts')).toBeNull();
  expect(await press('Tab')).toBe(false);
  expect(field()?.value).toBe('');
});

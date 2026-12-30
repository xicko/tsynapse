import type { SpeechEngine } from './types';

type Voice = Pick<SpeechSynthesisVoice, 'name' | 'lang' | 'localService' | 'default'>;

class Utterance {
  voice: Voice | undefined;
  lang = '';
  onend: () => void = () => undefined;
  onerror: (event: { readonly error: string }) => void = () => undefined;
  constructor(readonly text: string) {}
}

const voice = (name: string, lang: string, localService = true): Voice => ({
  name,
  lang,
  localService,
  default: false,
});

let voices: Voice[] = [];
const said: Utterance[] = [];
const speech = Object.assign(new EventTarget(), {
  getVoices: () => voices,
  speak: (utterance: Utterance) => said.push(utterance),
  cancel: () => said.at(-1)?.onerror({ error: 'canceled' }),
});

let engine: SpeechEngine;

beforeAll(async () => {
  Object.assign(globalThis, { speechSynthesis: speech, SpeechSynthesisUtterance: Utterance });
  const loaded = await import('./engine.web.ts');
  if (!loaded.engine) throw new Error('The browser has no speech');
  engine = loaded.engine;
});

beforeEach(() => {
  voices = [];
  said.length = 0;
});

const nextTurn = () => new Promise((resolve) => setTimeout(resolve));

test('is there only while the browser has a voice of its own', () => {
  const heard = jest.fn();
  const forget = engine.onVoices(heard);
  voices = [voice('Server', 'en-US', false)];
  expect(engine.hasVoice()).toBe(false);
  voices = [voice('Server', 'en-US', false), voice('Here', 'en-US')];
  speech.dispatchEvent(new Event('voiceschanged'));
  expect([heard.mock.calls.length, engine.hasVoice()]).toEqual([1, true]);
  forget();
});

test('never speaks with a voice of a server or of another language', async () => {
  voices = [voice('Server', 'mn-MN', false), voice('Here', 'en-US')];
  await expect(engine.read('mn', ['Болсон.'])).resolves.toBe('no_voice');
  expect(said).toEqual([]);
});

test('says one piece after the other with the voice of the language', async () => {
  voices = [voice('Server', 'en-US', false), voice('German', 'de-DE'), voice('Here', 'en_US')];
  const reading = engine.read('en', ['One.', 'Two.']);
  expect(said.map(({ text }) => text)).toEqual(['One.']);
  said[0]?.onend();
  await nextTurn();
  expect(said.map((utterance) => [utterance.text, utterance.voice?.name])).toEqual([
    ['One.', 'Here'],
    ['Two.', 'Here'],
  ]);
  said[1]?.onend();
  await expect(reading).resolves.toBe('done');
});

test('stops at once, also when the page is closed', async () => {
  voices = [voice('Here', 'en-US')];
  const first = engine.read('en', ['One.', 'Two.']);
  engine.stop();
  await expect(first).resolves.toBe('stopped');
  const second = engine.read('en', ['Three.', 'Four.']);
  globalThis.dispatchEvent(new Event('pagehide'));
  await expect(second).resolves.toBe('stopped');
  expect(said.map(({ text }) => text)).toEqual(['One.', 'Three.']);
});

import { act, screen } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { paintedText } from '@/testing/painted-text';
import { renderInApp } from '@/testing/render-in-app';
import { useThemeStore } from '@/theme/theme-store';

import { hear, useLiveStore } from './live-store';
import { LiveWords } from './live-words';

const draft = 'draft';
const sentence = 'Look at the settings page and write down what is still missing.';

const say = (words: string, areSettled = false) => act(() => hear(draft, words, areSettled));

beforeEach(() => {
  useLiveStore.setState(useLiveStore.getInitialState(), true);
  useLiveStore.getState().begin(draft, false);
});

test.each(['light', 'dark'] as const)('is readable in the %s theme', (theme) => {
  act(() => useThemeStore.setState({ theme }));
  renderInApp(<LiveWords draft={draft} isRecording trouble={undefined} />);
  const page = tamaguiConfig.themes[theme].background.val;
  const hint = paintedText(page);
  say('Fix the test.', true);
  say('then');
  const words = paintedText(page);
  expect(hint.map(({ text }) => text)).toEqual(['Your words appear here']);
  expect(words.map(({ text }) => text)).toEqual(['Fix the test.', ' then']);
  for (const { contrast } of [...hint, ...words]) expect(contrast).toBeGreaterThanOrEqual(4.5);
});

test('a long text goes on in a new paragraph, where its open words already were', () => {
  renderInApp(<LiveWords draft={draft} isRecording trouble={undefined} />);
  for (let index = 0; index < 7; index += 1) say(sentence, true);
  say('and then');
  expect(screen.getByText('and then')).toBeOnTheScreen();
  say('And then push.', true);
  expect(screen.getByText('And then push.')).toBeOnTheScreen();
  say('now');
  expect(screen.getByText('And then push. now')).toBeOnTheScreen();
});

test('the last words stay while the strip closes', () => {
  renderInApp(<LiveWords draft={draft} isRecording={false} trouble={undefined} />);
  say('Fix the test.', true);
  act(() => useLiveStore.getState().forget(draft));
  expect(screen.getByText('Fix the test.')).toBeOnTheScreen();
});

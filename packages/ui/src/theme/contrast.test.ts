import { contrast, toRgb } from '../testing/contrast';
import { toastColors } from '../toast/toast';
import { themes } from './themes';

const readable = 4.5;

describe.each(['light', 'dark'] as const)('text on the %s theme', (name) => {
  const theme = themes[name];
  const input = themes[`${name}_Input`];
  test.each([
    ['body text', theme.color, theme.background],
    ['secondary text', theme.color9, theme.background],
    ['state messages', theme.color10, theme.background],
    ['error text', theme.red10, theme.background],
    ['field errors', theme.red9, theme.background],
    ['errors in a row', theme.red10, theme.color3],
    ['placeholders', input.placeholderColor, input.background],
    ['the stale notice', theme.color11, theme.color3],
  ])('%s is readable', (_, foreground, background) => {
    expect(contrast(toRgb(foreground), toRgb(background))).toBeGreaterThanOrEqual(readable);
  });
});

test.each(['info', 'error'] as const)('an %s toast is readable', (tone) => {
  const { text, [tone]: background } = toastColors;
  expect(contrast(toRgb(text), toRgb(background))).toBeGreaterThanOrEqual(readable);
});

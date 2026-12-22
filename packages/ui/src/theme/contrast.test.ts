import { toastColors } from '../toast/toast';
import { themes } from './themes';

const readable = 4.5;

function asHex(color: string): string {
  const lightness = /^hsla\(0, 0%, (\d+)%, 1\)$/.exec(color)?.[1];
  if (lightness === undefined) return color;
  const channel = Math.round(Number(lightness) * 2.55)
    .toString(16)
    .padStart(2, '0');
  return `#${channel.repeat(3)}`;
}

function luminance(color: string): number {
  const hex = asHex(color);
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((start) => {
    const channel = parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(first: string, second: string): number {
  const [lighter = 0, darker = 0] = [luminance(first), luminance(second)].sort((a, b) => b - a);
  return (lighter + 0.05) / (darker + 0.05);
}

describe.each(['light', 'dark'] as const)('text on the %s theme', (name) => {
  const theme = themes[name];
  const input = themes[`${name}_Input`];
  test.each([
    ['body text', theme.color, theme.background],
    ['secondary text', theme.color9, theme.background],
    ['state messages', theme.color10, theme.background],
    ['error text', theme.red10, theme.background],
    ['field errors', theme.red9, theme.background],
    ['placeholders', input.placeholderColor, input.background],
    ['the stale notice', theme.color11, theme.color3],
  ])('%s is readable', (_, foreground, background) => {
    expect(contrast(foreground, background)).toBeGreaterThanOrEqual(readable);
  });
});

test.each(['info', 'error'] as const)('an %s toast is readable', (tone) => {
  expect(contrast(toastColors.text, toastColors[tone])).toBeGreaterThanOrEqual(readable);
});

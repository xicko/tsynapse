import { processColor } from 'react-native';

export type Rgb = readonly [red: number, green: number, blue: number];

export function toRgb(color: string): Rgb {
  const packed = processColor(color);
  if (typeof packed !== 'number') throw new Error(`cannot read the color ${color}`);
  return [(packed >> 16) & 255, (packed >> 8) & 255, packed & 255];
}

export function mix(over: Rgb, under: Rgb, opacity: number): Rgb {
  const blend = (index: 0 | 1 | 2) => over[index] * opacity + under[index] * (1 - opacity);
  return [blend(0), blend(1), blend(2)];
}

function luminance(color: Rgb): number {
  const linear = (value: number) => {
    const channel = value / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(color[0]) + 0.7152 * linear(color[1]) + 0.0722 * linear(color[2]);
}

export function contrast(first: Rgb, second: Rgb): number {
  const [lighter = 0, darker = 0] = [luminance(first), luminance(second)].sort((a, b) => b - a);
  return (lighter + 0.05) / (darker + 0.05);
}

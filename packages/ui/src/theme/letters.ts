import { PixelRatio } from 'react-native';

const large = 1.2;

export const growthOfLetters = () => Math.max(PixelRatio.getFontScale(), 1);

export const hasLargeLetters = () => growthOfLetters() > large;

export const oneLineOrTwo = () => (hasLargeLetters() ? 2 : 1);

export const linesForLetters = (lines: number) =>
  lines > 1 ? Math.ceil(lines * Math.min(growthOfLetters(), 2)) : lines;

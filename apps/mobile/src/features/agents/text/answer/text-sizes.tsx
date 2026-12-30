import { quietSizes, scale, useForFingers } from '@tsynapse/ui';
import { createContext, use, type ReactNode } from 'react';

const { fontSize, lineHeight } = scale;

const sizes = {
  small: { letters: '$2', height: '$2', code: fontSize[1], line: lineHeight[2] },
  normal: { letters: '$4', height: '$4', code: fontSize[2], line: lineHeight[4] },
  large: { letters: '$5', height: '$5', code: fontSize[4], line: lineHeight[5] },
  largest: { letters: '$6', height: '$6', code: fontSize[5], line: lineHeight[6] },
} as const;

const inATalk = {
  fingers: {
    letters: '$4',
    height: '$5',
    code: quietSizes.fingers.letters,
    line: lineHeight[5],
  },
  mouse: { letters: '$3', height: '$4', code: quietSizes.mouse.letters, line: lineHeight[4] },
} as const;

export type InlineSize = keyof typeof sizes;

const IsTalk = createContext(false);

export function TalkText({ children }: { readonly children: ReactNode }) {
  return <IsTalk value>{children}</IsTalk>;
}

export function useTextSize(size: InlineSize) {
  const isTalk = use(IsTalk);
  const forFingers = useForFingers();
  if (!isTalk || size !== 'normal') return sizes[size];
  return inATalk[forFingers ? 'fingers' : 'mouse'];
}

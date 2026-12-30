import { codeStyle, oneOff, RollingText, useQuietSizes } from '@tsynapse/ui';
import { createContext, use, type ComponentProps } from 'react';
import { View } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import type { StepTitle } from './words';

type RollingProps = ComponentProps<typeof RollingText>;

const looks = {
  about: { color: '$color' },
  failed: { color: '$dangerText' },
  code: { color: '$color', style: codeStyle, fontSize: '$1' },
} as const satisfies RollingProps['looks'];

const inOneColor = { about: {}, code: {}, failed: looks.failed } as const;
const codeLetters = oneOff(12.5, 'code beside words of 13.5 looks as large as they do');

const picture = oneOff(16, 'as large as the letters beside it are high');

export const lineStart = {
  picture,
  words: oneOff(30, 'the words begin behind the edge, the picture and the gap'),
} as const;

export type LineKind = 'line' | 'entry';
type LineOf = { readonly kind: LineKind; readonly isLit: boolean };

const Line = createContext<LineOf | undefined>(undefined);
export const LineIs = Line;

const colorOf = ({ kind, isLit }: LineOf) =>
  isLit ? '$color' : kind === 'line' ? '$textQuiet' : '$textMuted';

export function useLineColor() {
  return colorOf(use(Line) ?? { kind: 'line', isLit: false });
}

const placeOfAbout = '\uFFFC';

export function titleParts({ say, about, isCode }: StepTitle) {
  const [before = '', after = ''] = say(about && placeOfAbout).split(placeOfAbout);
  return [
    { text: before },
    { text: revealHidden(about), look: isCode ? 'code' : 'about' },
    { text: after },
  ].filter(({ text }) => text !== '');
}

type TitleLineProps = Pick<RollingProps, 'parts'> & { readonly small?: boolean };

export function TitleLine({ small = false, parts }: TitleLineProps) {
  const line = use(Line);
  const { stepLetters } = useQuietSizes();
  if (!line) {
    return (
      <View flex={1} minW={0}>
        <RollingText
          parts={parts}
          looks={looks}
          text="left"
          fontSize={small ? '$1' : '$2'}
          color="$textMuted"
        />
      </View>
    );
  }
  return (
    <View shrink={1} minW={0}>
      <RollingText
        parts={parts}
        looks={inOneColor}
        text="left"
        fontSize={stepLetters}
        lineHeight="$2"
        color={colorOf(line)}
      />
    </View>
  );
}

export function CodeLine({ children }: { readonly children: string }) {
  return (
    <View shrink={1} minW={0}>
      <RollingText
        parts={revealHidden(children)}
        text="left"
        style={codeStyle}
        fontSize={codeLetters}
        lineHeight="$2"
        color={useLineColor()}
      />
    </View>
  );
}

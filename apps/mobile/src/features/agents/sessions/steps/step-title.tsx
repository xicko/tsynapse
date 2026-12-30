import { codeStyle, RollingText } from '@tsynapse/ui';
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

const inOneColor = {
  about: {},
  failed: looks.failed,
  code: { style: codeStyle, fontSize: '$1' },
} as const satisfies RollingProps['looks'];

export const LineLight = createContext<boolean | undefined>(undefined);

const placeOfAbout = '\uFFFC';

export function titleParts({ say, about, isCode }: StepTitle) {
  const [before = '', after = ''] = say(about && placeOfAbout).split(placeOfAbout);
  return [
    { text: before },
    { text: revealHidden(about), look: isCode ? 'code' : 'about' },
    { text: after },
  ].filter(({ text }) => text !== '');
}

type TitleLineProps = Pick<RollingProps, 'parts' | 'lines'> & { readonly small?: boolean };

export function TitleLine({ small = false, ...rolling }: TitleLineProps) {
  const isLit = use(LineLight);
  const isLine = isLit !== undefined;
  return (
    <View {...(isLine ? { shrink: 1 } : { flex: 1 })} minW={0}>
      <RollingText
        {...rolling}
        looks={isLine ? inOneColor : looks}
        text="left"
        fontSize={small ? '$1' : '$2'}
        color={isLine ? (isLit ? '$color' : '$textFaint') : '$textMuted'}
      />
    </View>
  );
}

import { RollingText } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { View } from 'tamagui';

import { codeStyle } from '../../text/monospace';
import { revealHidden } from '../../text/plain-text';

import type { StepTitle } from './words';

type RollingProps = ComponentProps<typeof RollingText>;

const looks = {
  about: { color: '$color' },
  failed: { color: '$dangerText' },
  code: { color: '$color', style: codeStyle, fontSize: '$1' },
} as const satisfies RollingProps['looks'];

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
  return (
    <View flex={1} minW={0}>
      <RollingText
        {...rolling}
        looks={looks}
        text="left"
        fontSize={small ? '$1' : '$2'}
        color="$textMuted"
      />
    </View>
  );
}

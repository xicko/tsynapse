import { memo, useMemo, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { Text } from 'tamagui';

import type { Alignment } from '../markdown/blocks';
import { parseInline } from '../markdown/inline';
import { codeStyle } from '../monospace';
import { revealHidden } from '../plain-text';

import { askToOpen } from './ask-to-open';
import { runGroups, type Run } from './runs';

const sizes = {
  small: { size: '$2', code: '$1' },
  normal: { size: '$4', code: '$2' },
  large: { size: '$5', code: '$4' },
  largest: { size: '$6', code: '$5' },
} as const;

export type InlineSize = keyof typeof sizes;
type Weight = '400' | '600' | '700';

type RunTextProps = {
  readonly run: Run;
  readonly size: InlineSize;
  readonly weight: Weight;
  readonly isLink: boolean;
};

function lineOf(isLink: boolean, isDeleted = false) {
  if (isLink) return isDeleted ? 'underline line-through' : 'underline';
  return isDeleted ? 'line-through' : 'none';
}

function RunText({ run, size, weight, isLink }: RunTextProps) {
  const { text, isCode, isStrong, isEmphasis, isDeleted } = run;
  const shown = revealHidden(text);
  if (!isCode && !isStrong && !isEmphasis && !isDeleted && !isLink) return shown;
  return (
    <Text
      color={isLink ? '$infoText' : '$color'}
      fontWeight={isStrong ? '700' : weight}
      fontStyle={isEmphasis ? 'italic' : 'normal'}
      textDecorationLine={lineOf(isLink, isDeleted)}
      {...(isCode ? { style: codeStyle, fontSize: sizes[size].code, bg: '$field' } : {})}
    >
      {shown}
    </Text>
  );
}

type LinkProps = { readonly target: string; readonly children: ReactNode };

function LinkText({ target, children }: LinkProps) {
  const open = () => void askToOpen(target);
  const keys = {
    tabIndex: 0,
    onKeyDown: ({ key }: { readonly key: string }) => {
      if (key === 'Enter') open();
    },
  } as const;
  return (
    <Text
      role="link"
      color="$infoText"
      cursor="pointer"
      focusVisibleStyle={{ outlineColor: '$outlineColor', outlineStyle: 'solid', outlineWidth: 2 }}
      onPress={open}
      {...(Platform.OS === 'web' ? keys : {})}
    >
      {children}
    </Text>
  );
}

type InlineTextProps = {
  readonly children: string;
  readonly level?: number;
  readonly size?: InlineSize;
  readonly weight?: Weight;
  readonly align?: Alignment;
  readonly growing?: boolean;
};

export const InlineText = memo(function InlineText({
  children,
  size = 'normal',
  weight = '400',
  align = 'left',
  growing = false,
  level,
}: InlineTextProps) {
  const groups = useMemo(() => runGroups(parseInline(children, growing)), [children, growing]);
  return (
    <Text
      select="text"
      fontSize={sizes[size].size}
      lineHeight={sizes[size].size}
      fontWeight={weight}
      color="$color"
      text={align}
      {...(level === undefined ? {} : { role: 'heading', 'aria-level': level })}
    >
      {groups.map(({ target, runs }, index) => {
        const texts = runs.map((run, at) => (
          <RunText key={at} run={run} size={size} weight={weight} isLink={target !== undefined} />
        ));
        return target === undefined ? (
          texts
        ) : (
          <LinkText key={index} target={target}>
            {texts}
          </LinkText>
        );
      })}
    </Text>
  );
});

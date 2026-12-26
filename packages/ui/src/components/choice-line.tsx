import type { ComponentProps, ReactElement, ReactNode } from 'react';
import { Platform } from 'react-native';
import { styled, Text, XStack, YStack } from 'tamagui';

import { isBlank, noName } from './name-parts';
import { fromTheStart, focusRing, unavailable } from './pressable';

const LineFrame = styled(XStack, {
  tag: 'button',
  items: 'center',
  gap: '$3',
  width: '100%',
  minH: '$8',
  px: '$2',
  py: '$2',
  borderWidth: 0,
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: { ...focusRing, outlineOffset: -2 },
});

const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", monospace',
});
const codeStyle = { fontFamily: monospace, writingDirection: 'ltr' } as const;

export type ChoiceWords = {
  readonly label: string;
  readonly explanation?: string | undefined;
  readonly code?: boolean;
};

export const nameOfChoice = ({ label, explanation }: ChoiceWords): string =>
  [isBlank(label) ? noName : label, explanation].filter(Boolean).join('. ');

type ChoiceLineProps = ChoiceWords &
  Omit<ComponentProps<typeof LineFrame>, 'children' | 'aria-label' | 'opacity'> & {
    readonly mark: ReactElement;
    readonly children?: ReactNode;
  };

export function ChoiceLine({
  label,
  explanation,
  code = false,
  mark,
  children,
  ...attributes
}: ChoiceLineProps) {
  return (
    <LineFrame
      {...attributes}
      aria-label={nameOfChoice({ label, explanation })}
      opacity={attributes.disabled ? unavailable : 1}
    >
      {mark}
      <YStack flex={1} minW={0}>
        <Text
          {...fromTheStart}
          {...(code ? { style: codeStyle } : {})}
          fontSize={code ? '$2' : '$4'}
          color={isBlank(label) ? '$textMuted' : '$color'}
          select="none"
        >
          {isBlank(label) ? noName : label}
        </Text>
        {explanation ? (
          <Text {...fromTheStart} fontSize="$2" color="$textMuted" select="none">
            {explanation}
          </Text>
        ) : null}
      </YStack>
      {children}
    </LineFrame>
  );
}

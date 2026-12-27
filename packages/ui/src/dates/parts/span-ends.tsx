import { t } from '@lingui/core/macro';
import { CalendarClock, X } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { Spinner, styled, View, XStack } from 'tamagui';

import { IconButton } from '../../components/icon-button';
import { offLook, reachable } from '../../components/pressable';
import { Text } from '../../components/text';
import { focusRing } from '../../theme/focus-ring';
import { growthOfLetters } from '../../theme/letters';
import { oneOff } from '../../theme/one-off';
import { scale } from '../../theme/scale';
import { endWords, saidEnd, type End, type MomentSpan } from './moment-spans';

const besideEachOther = oneOff(150, 'a day and a time fit in half of a phone');
const overTheEdge = { marginTop: -scale.line.hairline, marginInlineStart: -scale.line.hairline };
const names = {
  from: t({ message: 'From', context: 'a span begins' }),
  until: t`Until`,
} as const satisfies Record<End, string>;
const takeAway = {
  from: t`Take away from`,
  until: t`Take away until`,
} as const satisfies Record<End, string>;

const Frame = styled(XStack, {
  flexWrap: 'wrap',
  overflow: 'hidden',
  borderWidth: '$line.hairline',
  borderColor: '$borderColor',
  rounded: '$4',
  bg: '$field',
  variants: { wrong: { true: { borderColor: '$danger' } } } as const,
});

const Half = styled(XStack, {
  grow: 1,
  shrink: 1,
  minW: 0,
  items: 'stretch',
  borderTopWidth: '$line.hairline',
  borderInlineStartWidth: '$line.hairline',
  borderStyle: 'solid',
  borderColor: '$borderColor',
  variants: { active: { true: { bg: '$accentSurface' } } } as const,
});

const Pressed = styled(View, {
  tag: 'button',
  grow: 1,
  shrink: 1,
  flexBasis: 0,
  minW: 0,
  minH: '$8',
  justify: 'center',
  items: 'flex-start',
  paddingInlineStart: '$3',
  paddingInlineEnd: 0,
  py: '$1',
  borderWidth: 0,
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
});

function stateOf(isActive: boolean | undefined): object {
  if (isActive === undefined) return { 'aria-haspopup': 'dialog' };
  return Platform.OS === 'web'
    ? { 'aria-pressed': isActive }
    : { role: undefined, accessibilityRole: 'togglebutton', 'aria-checked': isActive };
}

type SpanEndsProps = {
  readonly label: string;
  readonly span: MomentSpan;
  readonly today: string;
  readonly active?: End;
  readonly wrong?: boolean;
  readonly disabled?: boolean;
  readonly busy?: boolean;
  readonly noteId?: string | undefined;
  readonly onPress: (end: End) => void;
  readonly onEmpty: (end: End) => void;
};

type OneEndProps = Omit<SpanEndsProps, 'span' | 'wrong'> & {
  readonly end: End;
  readonly moment: string | undefined;
};

function AtTheEnd({ end, moment, active, disabled = false, busy = false, onEmpty }: OneEndProps) {
  if (moment && !busy) {
    return (
      <IconButton
        label={takeAway[end]}
        icon={X}
        iconSize="$icon.standard"
        iconColor="$textMuted"
        disabled={disabled}
        onPress={() => onEmpty(end)}
      />
    );
  }
  if (busy) return <Spinner size="small" color="$textMuted" aria-hidden />;
  return active ? null : <CalendarClock size={scale.icon.standard} color="$textMuted" />;
}

function OneEnd(props: OneEndProps) {
  const { end, label, moment, today, active, disabled = false, busy = false, noteId } = props;
  const isActive = active && active === end;
  const color = !moment ? '$placeholderColor' : isActive ? '$accentText' : '$color';
  const off = disabled || busy;
  const value = saidEnd(end, moment);
  return (
    <Half
      active={isActive === true}
      style={overTheEdge}
      flexBasis={besideEachOther * growthOfLetters()}
    >
      <Pressed
        {...reachable}
        role="button"
        {...stateOf(isActive)}
        aria-label={end === 'from' ? t`${label}, from: ${value}` : t`${label}, until: ${value}`}
        aria-describedby={noteId}
        aria-disabled={off}
        aria-busy={busy}
        disabled={off}
        onPress={off ? undefined : () => props.onPress(end)}
      >
        <Text fontSize="$1" color="$textMuted">
          {names[end]}
        </Text>
        <Text fontSize="$2" fontWeight="500" color={color}>
          {endWords(end, moment, today)}
        </Text>
      </Pressed>
      <View shrink={0} width="$true" items="center" justify="center">
        <AtTheEnd {...props} />
      </View>
    </Half>
  );
}

export function SpanEnds({ span, wrong = false, disabled = false, ...ends }: SpanEndsProps) {
  return (
    <Frame role="group" aria-label={ends.label} wrong={wrong} {...offLook(disabled)}>
      <OneEnd {...ends} disabled={disabled} end="from" moment={span.from} />
      <OneEnd {...ends} disabled={disabled} end="until" moment={span.until} />
    </Frame>
  );
}

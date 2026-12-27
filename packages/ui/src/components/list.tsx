import { ChevronRight, type X } from '@tamagui/lucide-icons';
import { useId, type ReactNode } from 'react';
import { Platform, type GestureResponderEvent } from 'react-native';
import { Spinner, styled, View, XStack, YStack } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { menuTrigger } from '../menu/menu-trigger';
import type { MenuItem } from '../menu/open-menu';
import { focusRing } from '../theme/focus-ring';
import { FadeIn } from './fade-in';
import { Name } from './name';
import { describedBy, fromTheStart, offLook, reachable, shortWait } from './pressable';
import { Problem } from './problem';
import { Reveal } from './reveal';
import {
  endGoesBelow,
  insideRow,
  rowDetail,
  rowGap,
  rowIcon,
  rowShape,
  rowTitle,
  textBeforeAnEnd,
} from './row-shape';
import { Text } from './text';
import { ToggleTrack } from './toggle';
import { WithInfo, type OnInfo } from './with-info';

const RowFrame = styled(XStack, {
  ...rowShape,
  tag: 'button',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
  variants: {
    shown: {
      true: {
        bg: '$accentSurface',
        hoverStyle: { bg: '$accentSurface' },
        pressStyle: { bg: '$accentSurface' },
      },
    },
  } as const,
});

function stateOf(shown: boolean | undefined, chosen: boolean | undefined) {
  if (chosen !== undefined) {
    return { role: 'checkbox', 'aria-checked': chosen, shown: chosen } as const;
  }
  return shown === undefined
    ? ({ role: 'button' } as const)
    : ({ role: 'button', 'aria-current': shown, shown } as const);
}

const underTheFrame = oneOff(-1, 'the line of the first row lies under the frame');
const mostForTheEnd = '50%';

export function Group({ children }: { readonly children: ReactNode }) {
  return (
    <YStack
      bg="$surface"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      rounded="$5"
      overflow="hidden"
    >
      <YStack mt={underTheFrame}>{children}</YStack>
    </YStack>
  );
}

type GroupPartProps = {
  readonly first: boolean;
  readonly last: boolean;
  readonly children: ReactNode;
};

export function GroupPart({ first, last, children }: GroupPartProps) {
  return (
    <YStack
      bg="$surface"
      borderColor="$borderColor"
      borderWidth="$line.hairline"
      borderBottomWidth={last ? '$line.hairline' : 0}
      borderTopLeftRadius={first ? '$5' : 0}
      borderTopRightRadius={first ? '$5' : 0}
      borderBottomLeftRadius={last ? '$5' : 0}
      borderBottomRightRadius={last ? '$5' : 0}
      overflow="hidden"
    >
      <YStack mt={underTheFrame}>{children}</YStack>
    </YStack>
  );
}

type RowButtonProps = {
  readonly title: string;
  readonly label?: string;
  readonly shown?: boolean | undefined;
  readonly chosen?: boolean | undefined;
  readonly expanded?: boolean;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onPress: (event: GestureResponderEvent) => void;
  readonly actions?: readonly MenuItem[];
  readonly children: ReactNode;
};

function RingAtTheEnd() {
  return (
    <XStack
      aria-hidden
      position="absolute"
      inset={0}
      px="$4"
      items="center"
      justify="flex-end"
      pointerEvents="none"
    >
      <FadeIn after={shortWait}>
        <View p="$1" rounded="$round" bg="$surface">
          <Spinner size="small" color="$textMuted" />
        </View>
      </FadeIn>
    </XStack>
  );
}

export function RowButton({
  title,
  label,
  shown,
  chosen,
  expanded,
  busy = false,
  disabled = false,
  onPress,
  actions = [],
  children,
}: RowButtonProps) {
  const off = busy || disabled;
  return (
    <RowFrame
      {...reachable}
      {...(off ? {} : menuTrigger(title, actions))}
      {...stateOf(shown, chosen)}
      {...(label ? { 'aria-label': label } : {})}
      {...(expanded === undefined ? {} : { 'aria-expanded': expanded })}
      {...offLook(disabled)}
      aria-disabled={off}
      aria-busy={busy}
      disabled={off}
      items="flex-start"
      onPress={off ? undefined : onPress}
    >
      {children}
      {busy ? <RingAtTheEnd /> : null}
    </RowFrame>
  );
}

type RowTextProps = {
  readonly title: string;
  readonly titleLines?: number | undefined;
  readonly detail?: string | undefined;
  readonly detailId?: string;
  readonly detailLines?: number | undefined;
  readonly problem?: string | undefined;
  readonly danger?: boolean;
  readonly beforeAnEnd?: boolean;
  readonly children?: ReactNode;
};

function RowText({
  title,
  titleLines,
  detail,
  detailId,
  detailLines,
  problem,
  danger = false,
  beforeAnEnd = false,
  children,
}: RowTextProps) {
  return (
    <YStack {...(beforeAnEnd ? textBeforeAnEnd() : { flex: 1, minW: 0 })} gap={rowGap}>
      <Name
        {...fromTheStart}
        {...rowTitle}
        color={danger ? '$dangerText' : '$color'}
        lines={titleLines}
      >
        {title}
      </Name>
      <Reveal open={Boolean(problem)} inGap={rowGap}>
        <Problem lasts {...fromTheStart} numberOfLines={2}>
          {problem}
        </Problem>
      </Reveal>
      <Reveal open={Boolean(detail)} inGap={rowGap}>
        <Text
          {...(detailId ? { id: detailId } : {})}
          {...fromTheStart}
          {...rowDetail}
          color="$textMuted"
          {...(detailLines ? { numberOfLines: detailLines } : {})}
        >
          {detail}
        </Text>
      </Reveal>
      {children}
    </YStack>
  );
}

function RowEnd({ busy, children }: { readonly busy: boolean; readonly children: ReactNode }) {
  if (!busy && !children) return null;
  return (
    <View shrink={0} maxW={mostForTheEnd} ml="auto" items="center" justify="center">
      {children ? (
        <View maxW="100%" opacity={busy ? 0 : 1}>
          {children}
        </View>
      ) : null}
      {busy ? (
        <View {...(children ? { position: 'absolute' } : {})}>
          <FadeIn>
            <Spinner aria-hidden size="small" color="$textMuted" />
          </FadeIn>
        </View>
      ) : null}
    </View>
  );
}

type RowProps = Omit<RowTextProps, 'beforeAnEnd' | 'children' | 'detailId'> & {
  readonly label?: string | undefined;
  readonly icon?: typeof X | undefined;
  readonly leading?: ReactNode;
  readonly trailing?: ReactNode;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly shown?: boolean | undefined;
  readonly chosen?: boolean | undefined;
  readonly expanded?: boolean;
  readonly actions?: readonly MenuItem[];
  readonly onPress: (event: GestureResponderEvent) => void;
  readonly onLongPress?: () => void;
};

export function Row({
  title,
  titleLines,
  detail,
  detailLines,
  problem,
  danger = false,
  label,
  icon: Icon,
  leading,
  trailing = <ChevronRight size="$icon.standard" color="$textFaint" />,
  busy = false,
  disabled = false,
  shown,
  chosen,
  expanded,
  actions = [],
  onPress,
  onLongPress,
}: RowProps) {
  const off = busy || disabled;
  const holds = onLongPress && !off && Platform.OS !== 'web';
  return (
    <RowFrame
      {...endGoesBelow}
      {...reachable}
      {...stateOf(shown, chosen)}
      {...(expanded === undefined ? {} : { 'aria-expanded': expanded })}
      aria-label={label ?? [title, problem, detail].filter(Boolean).join(', ')}
      aria-disabled={off}
      aria-busy={busy}
      disabled={off}
      {...offLook(disabled)}
      onPress={off ? undefined : onPress}
      {...(off ? {} : menuTrigger(title, actions))}
      {...(holds ? { onLongPress } : {})}
    >
      {Icon ? (
        <View shrink={0}>
          <Icon size={rowIcon} color={danger || problem ? '$dangerText' : '$textMuted'} />
        </View>
      ) : null}
      {leading}
      <RowText
        title={title}
        titleLines={titleLines}
        detail={detail}
        detailLines={detailLines}
        problem={problem}
        danger={danger}
        beforeAnEnd
      />
      <RowEnd busy={busy}>{trailing}</RowEnd>
    </RowFrame>
  );
}

type SwitchRowProps = {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly hintLines?: number;
  readonly value: boolean | undefined;
  readonly problem?: string | undefined;
  readonly saving?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (value: boolean) => void;
  readonly onInfo?: OnInfo | undefined;
  readonly children?: ReactNode;
};

type TextOfSwitch = Pick<RowTextProps, 'title' | 'detail' | 'detailLines' | 'problem' | 'children'>;

type OverSwitchProps = TextOfSwitch & {
  readonly detailId: string;
  readonly onInfo: OnInfo;
  readonly track: ReactNode;
};

function OverSwitch({
  title,
  detail,
  detailId,
  detailLines,
  problem,
  onInfo,
  track,
  children,
}: OverSwitchProps) {
  return (
    <XStack {...insideRow} pointerEvents="box-none">
      <YStack flex={1} minW={0} pointerEvents="box-none">
        <WithInfo label={title} onInfo={onInfo}>
          <View aria-hidden>
            <RowText title={title} />
          </View>
        </WithInfo>
        <View pointerEvents="none">
          <Reveal open={Boolean(problem)}>
            <Problem lasts numberOfLines={2}>
              {problem}
            </Problem>
          </Reveal>
          <Reveal open={Boolean(detail)}>
            <Text id={detailId} fontSize="$2" color="$textMuted" numberOfLines={detailLines}>
              {detail}
            </Text>
          </Reveal>
          {children}
        </View>
      </YStack>
      <View pointerEvents="none">{track}</View>
    </XStack>
  );
}

export function SwitchRow({
  label,
  hint,
  hintLines,
  value,
  problem,
  saving = false,
  disabled = false,
  onChange,
  onInfo,
  children,
}: SwitchRowProps) {
  const off = disabled || value === undefined;
  const detailId = useId();
  const detail = value === undefined ? 'No data' : hint;
  const text = {
    title: label,
    detail,
    detailId,
    detailLines: hintLines,
    problem,
    children,
  };
  const track = <ToggleTrack on={value ?? false} busy={saving} />;
  const { opacity, ...untouched } = offLook(off);
  const button = {
    ...reachable,
    ...untouched,
    role: 'switch',
    'aria-label': [label, problem].filter(Boolean).join(', '),
    ...describedBy(detailId, detail),
    'aria-invalid': problem !== undefined,
    'aria-checked': value ?? false,
    'aria-disabled': off,
    'aria-busy': saving,
    disabled: off,
    onPress: off ? undefined : () => onChange(!value),
  } as const;
  if (!onInfo) {
    return (
      <RowFrame {...button} animation="standard" animateOnly={['opacity']} opacity={opacity}>
        <RowText {...text} />
        {track}
      </RowFrame>
    );
  }
  return (
    <View animation="standard" animateOnly={['opacity']} opacity={opacity}>
      <RowFrame {...button} position="absolute" t={0} b={0} />
      <OverSwitch {...text} onInfo={onInfo} track={track} />
    </View>
  );
}

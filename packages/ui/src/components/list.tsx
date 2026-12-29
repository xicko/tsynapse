import { t } from '@lingui/core/macro';
import { ChevronRight } from '@tamagui/lucide-icons';
import { useId, type ReactNode } from 'react';
import { Platform, type GestureResponderEvent } from 'react-native';
import { Spinner, styled, View, XStack, YStack } from 'tamagui';

import { menuTrigger } from '../menu/menu-trigger';
import type { MenuItem } from '../menu/open-menu';
import { focusRing } from '../theme/focus-ring';
import { FadeIn } from './fade-in';
import { describedBy, offLook, reachable, shortWait, wordsFromTheStart } from './pressable';
import { Problem } from './problem';
import { Reveal } from './reveal';
import { RowPicture, type PictureOrLeading, type RowIcon } from './row-picture';
import { endGoesBelow, insideRow, rowShape } from './row-shape';
import { RowText, type RowTextProps } from './row-text';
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

const mostForTheEnd = '50%';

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
      {...wordsFromTheStart}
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

function RowEnd({ busy, children }: { readonly busy: boolean; readonly children: ReactNode }) {
  if (!busy && !children) return null;
  return (
    <View shrink={0} maxW={mostForTheEnd} marginInlineStart="auto" items="center" justify="center">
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

const leadsOn = <ChevronRight size="$icon.standard" color="$textFaint" />;

type RowProps = Omit<RowTextProps, 'beforeAnEnd' | 'icon' | 'detailId'> &
  PictureOrLeading & {
    readonly label?: string | undefined;
    readonly trailing?: ReactNode;
    readonly busy?: boolean;
    readonly disabled?: boolean;
    readonly shown?: boolean | undefined;
    readonly chosen?: boolean | undefined;
    readonly expanded?: boolean | undefined;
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
  icon,
  leading,
  trailing = leadsOn,
  busy = false,
  disabled = false,
  shown,
  chosen,
  expanded,
  actions = [],
  onPress,
  onLongPress,
  children,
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
      <RowPicture icon={icon} isWrong={danger || Boolean(problem)} isChosen={chosen ?? false} />
      {leading}
      <RowText
        title={title}
        titleLines={titleLines}
        detail={detail}
        detailLines={detailLines}
        problem={problem}
        danger={danger}
        icon={icon}
        beforeAnEnd
      >
        {children}
      </RowText>
      <RowEnd busy={busy}>{trailing}</RowEnd>
    </RowFrame>
  );
}

type SwitchRowProps = {
  readonly label: string;
  readonly icon: RowIcon;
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

type TextOfSwitch = Pick<
  RowTextProps,
  'title' | 'icon' | 'detail' | 'detailLines' | 'problem' | 'children'
>;

type OverSwitchProps = TextOfSwitch & {
  readonly icon: RowIcon;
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
  icon,
  onInfo,
  track,
  children,
}: OverSwitchProps) {
  return (
    <XStack {...insideRow} pointerEvents="box-none">
      <RowPicture icon={icon} isWrong={Boolean(problem)} />
      <YStack flex={1} minW={0} pointerEvents="box-none">
        <WithInfo label={title} onInfo={onInfo}>
          <View aria-hidden>
            <RowText title={title} icon={icon} />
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
  icon,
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
  const detail = value === undefined && !saving ? t`No data` : hint;
  const text = {
    title: label,
    detail,
    detailId,
    detailLines: hintLines,
    problem,
    icon,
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
        <RowPicture icon={icon} isWrong={Boolean(problem)} />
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

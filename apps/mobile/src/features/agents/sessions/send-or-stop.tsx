import { t } from '@lingui/core/macro';
import { ArrowUp, ChevronDown, RotateCcw } from '@tamagui/lucide-icons';
import { Button, menuTrigger, oneOff, scale, showMenu, Swap, type MenuItem } from '@tsynapse/ui';
import { Joined } from '@tsynapse/ui/content/shown/joined';
import { useLayoutEffect, useRef, type ReactNode } from 'react';
import { Platform, View as Plain, type ViewInstance } from 'react-native';
import { View } from 'tamagui';

import { useOffer } from '../next-message/next-message-area';
import { whenTitle } from '../queue/when-choice';

import { useHasKeys } from './has-keys';
import { useQuietSize } from './quiet-size';
import type { TurnAction } from './turn-action';

const arrowOf = (isDesk: boolean) =>
  isDesk
    ? oneOff(24, 'narrow beside the button that sends')
    : oneOff(30, 'with its reach it is a full target');
const arrowReach =
  Platform.OS === 'web' ? {} : { hitSlop: { top: 2, bottom: 2, left: 6, right: 8 } };

const holdsFocus = (part: unknown) =>
  Platform.OS === 'web' && part instanceof HTMLElement && part.contains(document.activeElement);

function LeavesFocusToField({ children }: { readonly children: ReactNode }) {
  const offer = useOffer();
  const hasKeys = useHasKeys();
  const around = useRef<ViewInstance>(null);
  useLayoutEffect(() => {
    const part = around.current;
    return () => {
      if (hasKeys && holdsFocus(part)) offer.focusField();
    };
  }, [offer, hasKeys]);
  return <Plain ref={around}>{children}</Plain>;
}

type ActionButtonProps = {
  readonly action: TurnAction;
  readonly isSecondPress: () => boolean;
};

function ActionButton({ action, isSecondPress }: ActionButtonProps) {
  const { name, label, isBusy, run } = action;
  const { side, reach } = useQuietSize();
  const keys = name === 'stop' ? { 'aria-keyshortcuts': 'Escape' } : {};
  return (
    <Button
      look="secondary"
      width={side}
      height={side}
      p={0}
      aria-label={label}
      icon={
        name === 'restart' ? (
          <RotateCcw size="$icon.standard" />
        ) : (
          <View width="$3" height="$3" rounded="$1" bg="$color" />
        )
      }
      busy={isBusy}
      onPress={() => {
        if (!isSecondPress()) run();
      }}
      {...reach}
      {...keys}
    />
  );
}

type SendProps = {
  readonly isReady: boolean;
  readonly isPending: boolean;
  readonly ways: readonly MenuItem[];
  readonly onPress: () => void;
};

type SplitProps = SendProps & { readonly isBlank: boolean };

function SplitSend({ isReady, isPending, isBlank, ways, onPress }: SplitProps) {
  const { isDesk, side, reach } = useQuietSize();
  const isOff = isBlank || isPending;
  return (
    <Joined label={t`Send`}>
      <Button
        look="primary"
        width={side}
        height={side}
        p={0}
        aria-label={t`Send the message`}
        icon={ArrowUp}
        busy={isPending}
        disabled={!isReady}
        onPress={onPress}
        {...reach}
        {...(isOff ? {} : menuTrigger(whenTitle, ways))}
      />
      <Button
        look="primary"
        width={arrowOf(isDesk)}
        height={side}
        p={0}
        aria-label={whenTitle}
        aria-haspopup="menu"
        icon={<ChevronDown size="$icon.small" />}
        disabled={isOff}
        onPress={(event) => showMenu(whenTitle, ways, event, { atEnd: true })}
        {...arrowReach}
      />
    </Joined>
  );
}

type SendOrStopProps = {
  readonly isBlank: boolean;
  readonly action: TurnAction | undefined;
  readonly send: SendProps;
};

const secondPress = 400;

function useJustChanged(name: string): () => boolean {
  const last = useRef({ name, at: 0 });
  useLayoutEffect(() => {
    if (last.current.name !== name) last.current = { name, at: Date.now() };
  }, [name]);
  return () => Date.now() - last.current.at < secondPress;
}

export function SendOrStop({ isBlank, action, send }: SendOrStopProps) {
  const stands = isBlank ? action : undefined;
  const name = stands?.name ?? 'send';
  const isSecondPress = useJustChanged(name);
  const { isDesk, side } = useQuietSize();
  return (
    <View width={side + scale.space[0.5] + arrowOf(isDesk)} items="flex-end" ml="$1.5">
      <Swap at={name} quick>
        <LeavesFocusToField>
          {stands ? (
            <ActionButton action={stands} isSecondPress={isSecondPress} />
          ) : (
            <SplitSend {...send} isBlank={isBlank} />
          )}
        </LeavesFocusToField>
      </Swap>
    </View>
  );
}

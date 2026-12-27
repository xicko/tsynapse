import { t } from '@lingui/core/macro';
import { CirclePause, EyeOff, Lock, type X } from '@tamagui/lucide-icons';
import { Button, endGoesBelow, Reveal, scale, Text, textBeforeAnEnd } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { styled, View, XStack, YStack } from 'tamagui';

import type { DesktopShell, DesktopState, KeptText } from '@/desktop/desktop-shell';
import { nameOfSecret } from '@/features/clipboard/secret-names';
import { useDesktopAction } from '@/features/settings/use-desktop-action';

const Strip = styled(XStack, {
  ...endGoesBelow,
  items: 'center',
  columnGap: '$3',
  minH: '$8',
  px: '$4',
  py: '$1',
  borderBottomWidth: '$line.hairline',
  borderColor: '$borderColor',
});

type PanelStripsProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

type LineProps = {
  readonly icon: typeof X;
  readonly text: string;
  readonly children: ReactNode;
};

function Line({ icon: Icon, text, children }: LineProps) {
  return (
    <Strip>
      <View shrink={0}>
        <Icon size={scale.icon.standard} color="$textMuted" />
      </View>
      <Text {...textBeforeAnEnd()} fontSize="$3" numberOfLines={2}>
        {text}
      </Text>
      {children}
    </Strip>
  );
}

function Kept({ shell, kept }: { readonly shell: DesktopShell; readonly kept: KeptText | null }) {
  const { busy, run } = useDesktopAction(t`Not shared`);
  return (
    <Reveal open={kept !== null}>
      {kept ? (
        <Line
          icon={Lock}
          text={t`Not sent, because it looks like ${{ secret: nameOfSecret(kept.kind) }}`}
        >
          <Button
            look="outline"
            busy={busy}
            onPress={() => run(() => shell.sendKept(kept.id))}
          >{t`Send this one`}</Button>
        </Line>
      ) : null}
    </Reveal>
  );
}

export function PanelStrips({ shell, state }: PanelStripsProps) {
  const { ignoresNextCopy, clipboard, kept } = state;
  const pause = useDesktopAction(t`Not changed`);
  return (
    <YStack shrink={0}>
      <Reveal open={!clipboard}>
        <Line icon={CirclePause} text={t`Paused on this computer`}>
          <Button
            look="outline"
            busy={pause.busy}
            onPress={() => pause.run(() => shell.setClipboard(true))}
          >{t`Go on`}</Button>
        </Line>
      </Reveal>
      <Reveal open={clipboard && ignoresNextCopy}>
        <Line icon={EyeOff} text={t`The next copy is ignored`}>
          <Button
            look="outline"
            busy={pause.busy}
            onPress={() => pause.run(() => shell.ignoreNextCopy(false))}
          >{t`Undo`}</Button>
        </Line>
      </Reveal>
      <Kept shell={shell} kept={kept} />
    </YStack>
  );
}

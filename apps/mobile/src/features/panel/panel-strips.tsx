import { Bot, ChevronRight, CirclePause, EyeOff, Lock } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { styled, Text, View, XStack, YStack } from 'tamagui';

import type { DesktopShell, DesktopState, KeptText } from '@/desktop/desktop-shell';
import { nameOfSecret } from '@/features/clipboard/secret-names';
import { useDesktopAction } from '@/features/settings/use-desktop-action';

const Strip = styled(XStack, {
  items: 'center',
  gap: '$3',
  minH: 48,
  px: '$4',
  py: '$1',
  borderBottomWidth: 1,
  borderColor: '$borderColor',
});

type PanelStripsProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

type LineProps = {
  readonly icon: typeof Bot;
  readonly text: string;
  readonly children: ReactNode;
};

function Line({ icon: Icon, text, children }: LineProps) {
  return (
    <Strip>
      <View shrink={0}>
        <Icon size={18} color="$textMuted" />
      </View>
      <Text flex={1} minW={0} fontSize="$3" numberOfLines={2}>
        {text}
      </Text>
      {children}
    </Strip>
  );
}

const requests = (count: number) =>
  count === 1 ? '1 request of an agent waits' : `${count} requests of agents wait`;

function Waiting({ shell, count }: { readonly shell: DesktopShell; readonly count: number }) {
  return (
    <Reveal open={count > 0}>
      <Strip
        tag="button"
        role="link"
        bg="$accentSurface"
        width="100%"
        cursor="pointer"
        borderWidth={0}
        borderBottomWidth={1}
        onPress={() => void shell.openFromPanel('page agents')}
      >
        <Bot size={18} color="$accentText" />
        <Text flex={1} text="left" fontSize="$3" fontWeight="500" color="$accentText">
          {requests(count)}
        </Text>
        <ChevronRight size={16} color="$accentText" />
      </Strip>
    </Reveal>
  );
}

function Kept({ shell, kept }: { readonly shell: DesktopShell; readonly kept: KeptText | null }) {
  const { busy, run } = useDesktopAction('Not shared');
  return (
    <Reveal open={kept !== null}>
      {kept ? (
        <Line icon={Lock} text={`Kept here: looks like ${nameOfSecret(kept.kind)}`}>
          <Button look="outline" busy={busy} onPress={() => run(() => shell.sendKept(kept.id))}>
            Send this one
          </Button>
        </Line>
      ) : null}
    </Reveal>
  );
}

export function PanelStrips({ shell, state }: PanelStripsProps) {
  const { requestsWaiting, ignoresNextCopy, clipboard, kept } = state;
  const pause = useDesktopAction('Not changed');
  return (
    <YStack shrink={0}>
      <Waiting shell={shell} count={requestsWaiting} />
      <Reveal open={!clipboard}>
        <Line icon={CirclePause} text="Paused on this computer">
          <Button
            look="outline"
            busy={pause.busy}
            onPress={() => pause.run(() => shell.setClipboard(true))}
          >
            Go on
          </Button>
        </Line>
      </Reveal>
      <Reveal open={clipboard && ignoresNextCopy}>
        <Line icon={EyeOff} text="The next copy is ignored">
          <Button
            look="outline"
            busy={pause.busy}
            onPress={() => pause.run(() => shell.ignoreNextCopy(false))}
          >
            Undo
          </Button>
        </Line>
      </Reveal>
      <Kept shell={shell} kept={kept} />
    </YStack>
  );
}

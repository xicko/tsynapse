import { t } from '@lingui/core/macro';
import { Button, Group, Reveal, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import type { DesktopShell, KeptText } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useDesktopAction } from '@/features/settings/use-desktop-action';
import { timeAgo } from '@/time/format-time';

import { nameOfSecret } from './secret-names';

type KeptRowProps = {
  readonly shell: DesktopShell;
  readonly kept: KeptText;
  readonly now: number;
};

function KeptRow({ shell, kept, now }: KeptRowProps) {
  const { busy, run } = useDesktopAction(t`Not shared`);
  const since = timeAgo(new Date(kept.since * 1000).toISOString(), now);
  return (
    <Group>
      <XStack items="center" gap="$3" px="$4" py="$2.5">
        <YStack flex={1} minW={0} gap="$1">
          <Text fontSize="$3">{t`Not sent, because it looks like ${{ secret: nameOfSecret(kept.kind) }}`}</Text>
          <Text fontSize="$2" color="$textMuted">
            {t`This computer · ${since}`}
          </Text>
        </YStack>
        <Button
          look="outline"
          busy={busy}
          onPress={() => run(() => shell.sendKept(kept.id))}
        >{t`Send this one`}</Button>
      </XStack>
    </Group>
  );
}

export function KeptHere({ now }: { readonly now: number }) {
  const kept = useDesktopStore(({ state }) => state?.kept ?? null);
  const shell = findShell();
  if (!shell) return null;
  return (
    <Reveal open={kept !== null} inGap="$3">
      {kept ? <KeptRow shell={shell} kept={kept} now={now} /> : null}
    </Reveal>
  );
}

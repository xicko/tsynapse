import { t } from '@lingui/core/macro';
import { Button, Group, InfoRow, Reveal } from '@tsynapse/ui';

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
      <InfoRow
        icon="lock"
        title={t`Not sent, because it looks like ${{ secret: nameOfSecret(kept.kind) }}`}
        detail={t`This computer · ${since}`}
        isLive
      >
        <Button
          look="outline"
          busy={busy}
          onPress={() => run(() => shell.sendKept(kept.id))}
        >{t`Send this one`}</Button>
      </InfoRow>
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

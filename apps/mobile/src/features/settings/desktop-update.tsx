import { Download, RefreshCw } from '@tamagui/lucide-icons';
import { Button, Section } from '@tsynapse/ui';
import { useState } from 'react';
import { Text } from 'tamagui';

import type { DesktopShell, DesktopState, DesktopUpdate } from '@/desktop/desktop-shell';

import { useDesktopAction } from './use-desktop-action';

type DesktopVersionProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

type Found = DesktopUpdate | null | undefined;

function describe(version: string, found: Found): string {
  if (found) return `Version ${found.version} is ready. This is version ${version}.`;
  return found === null ? `Version ${version} is the newest.` : `Version ${version}`;
}

function UpdateButton({
  shell,
  onFound,
}: {
  readonly shell: DesktopShell;
  readonly onFound: (found: Found) => void;
}) {
  const { busy, run } = useDesktopAction('Updates');
  const look = async () => onFound(await shell.checkForUpdate());
  return (
    <Button justify="flex-start" icon={RefreshCw} disabled={busy} onPress={() => run(look)}>
      {busy ? 'Looking for an update…' : 'Look for an update'}
    </Button>
  );
}

function InstallButton({ shell }: { readonly shell: DesktopShell }) {
  const { busy, run } = useDesktopAction('Updates');
  return (
    <Button
      justify="flex-start"
      icon={Download}
      disabled={busy}
      onPress={() => run(shell.installUpdate)}
    >
      {busy ? 'Installing…' : 'Install and start again'}
    </Button>
  );
}

export function DesktopVersion({ shell, state }: DesktopVersionProps) {
  const [found, setFound] = useState<Found>();
  return (
    <Section label="Desktop app">
      {state.updates && !found ? <UpdateButton shell={shell} onFound={setFound} /> : null}
      {found ? <InstallButton shell={shell} /> : null}
      <Text fontSize="$2" color="$textMuted">
        {describe(state.version, found)}
      </Text>
    </Section>
  );
}

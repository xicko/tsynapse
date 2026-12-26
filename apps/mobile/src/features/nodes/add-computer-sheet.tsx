import { BottomSheet, Button, ChoiceGroup, Group, SwitchRow } from '@tsynapse/ui';
import { Copy } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Platform } from 'react-native';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { SheetScroll } from '@/components/sheet-scroll';
import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';

import {
  commandFor,
  type ComputerSystem,
  type InstallCommands,
  systemOfThisBrowser,
} from './add-computer';
import { useInstallCommands } from './nodes-queries';

type KnownComputer = { readonly system: ComputerSystem; readonly displayName: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'add-computer-sheet': SheetDefinition<{ payload: KnownComputer }>;
  }
}

const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", monospace',
});

const systems = [
  { value: 'unix', label: 'macOS or Linux' },
  { value: 'windows', label: 'Windows' },
] as const;

const howTo: Readonly<Record<ComputerSystem, string>> = {
  unix: 'Turn on Tailscale on the computer, open a terminal there and run this as your own user, without sudo. On a Mac it also puts the app into Applications.',
  windows:
    'Turn on Tailscale on the computer, open PowerShell there with “Run as administrator” and run this. It works in the background, and tsynapse is in the Start menu afterwards.',
};

type CommandProps = {
  readonly commands: InstallCommands;
  readonly known: ComputerSystem | undefined;
};

function Command({ commands, known }: CommandProps) {
  const { hubUrl } = useHub();
  const [system, setSystem] = useState<ComputerSystem>(known ?? systemOfThisBrowser);
  const [allowsShell, setAllowsShell] = useState(false);
  const command = commandFor(commands, system, allowsShell);
  return (
    <>
      <ChoiceGroup label="System" choices={systems} selected={system} onSelect={setSystem} />
      <Text color="$textMuted">{howTo[system]}</Text>
      <YStack bg="$field" rounded="$4" p="$3">
        <Text
          fontSize="$2"
          select="text"
          aria-label="Command"
          style={{ fontFamily: monospace, writingDirection: 'ltr' }}
        >
          {command}
        </Text>
      </YStack>
      <Button look="primary" icon={Copy} onPress={() => void copyText(command, 'Command')}>
        Copy the command
      </Button>
      <Group>
        <SwitchRow
          label="Offer its shell"
          hint="The hub uses it only after you press Allow on its page."
          value={allowsShell}
          onChange={setAllowsShell}
        />
      </Group>
      <Text color="$textMuted">
        {Platform.OS === 'web'
          ? 'As soon as it runs, its page shows what it can do.'
          : `To copy it on the computer itself, open ${hubUrl}/devices there. As soon as it runs, its page shows what it can do.`}
      </Text>
    </>
  );
}

export function AddComputerSheet({ payload }: SheetProps<'add-computer-sheet'>) {
  return (
    <BottomSheet id="add-computer-sheet" title="Add a computer" subtitle={payload?.displayName}>
      <SheetScroll>
        <QueryView
          query={useInstallCommands()}
          loading="Loading the command…"
          failed="No command to show"
          fits="content"
        >
          {(commands) => <Command commands={commands} known={payload?.system} />}
        </QueryView>
      </SheetScroll>
    </BottomSheet>
  );
}

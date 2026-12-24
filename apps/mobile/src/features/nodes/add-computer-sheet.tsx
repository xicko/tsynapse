import { BottomSheet, Button, ChoiceGroup, Group, SwitchRow } from '@tsynapse/ui';
import { Copy } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Platform } from 'react-native';
import type { SheetDefinition } from 'react-native-actions-sheet';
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

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'add-computer-sheet': SheetDefinition;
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
    'Turn on Tailscale on the computer, open PowerShell there with “Run as administrator” and run this.',
};

function Command({ commands }: { readonly commands: InstallCommands }) {
  const { hubUrl } = useHub();
  const [system, setSystem] = useState<ComputerSystem>(systemOfThisBrowser);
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
          hint="The hub uses it only after you press Allow in this list."
          value={allowsShell}
          onChange={setAllowsShell}
        />
      </Group>
      <Text color="$textMuted">
        {Platform.OS === 'web'
          ? 'The computer appears in the list as soon as it runs.'
          : `To copy it on the computer itself, open ${hubUrl}/nodes there. It appears in the list as soon as it runs.`}
      </Text>
    </>
  );
}

export function AddComputerSheet() {
  return (
    <BottomSheet id="add-computer-sheet" title="Add a computer">
      <SheetScroll>
        <QueryView
          query={useInstallCommands()}
          loading="Loading the command…"
          failed="No command to show"
          fits="content"
        >
          {(commands) => <Command commands={commands} />}
        </QueryView>
      </SheetScroll>
    </BottomSheet>
  );
}

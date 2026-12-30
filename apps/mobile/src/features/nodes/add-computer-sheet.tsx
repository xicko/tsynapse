import { t } from '@lingui/core/macro';
import {
  BottomSheet,
  Button,
  ChoiceGroup,
  codeStyle,
  Group,
  Reveal,
  SwitchRow,
  Text,
} from '@tsynapse/ui';
import { Copy } from '@tamagui/lucide-icons';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';

import {
  commandFor,
  commandWith,
  type ComputerSystem,
  type InstallCommands,
  itsShell,
  nothingMore,
  systemOfThisBrowser,
} from './add-computer';
import { LikeAnother } from './like-another';
import { useInstallCommands } from './nodes-queries';
import { useExamples } from './use-examples';

type KnownComputer = {
  readonly system: ComputerSystem;
  readonly displayName: string;
  readonly options?: string;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'add-computer-sheet': SheetDefinition<{ payload: KnownComputer }>;
  }
}

const systems = [
  { value: 'unix', label: t`macOS or Linux` },
  { value: 'windows', label: 'Windows' },
] as const;

const howTo: Readonly<Record<ComputerSystem, string>> = {
  unix: t`Turn on Tailscale there, open a terminal and run this, without sudo.`,
  windows: t`Turn on Tailscale there, open PowerShell as administrator and run this.`,
};

type CommandProps = {
  readonly commands: InstallCommands;
  readonly known: ComputerSystem | undefined;
  readonly options: string | undefined;
};

function Command({ commands, known, options }: CommandProps) {
  const { hubUrl } = useHub();
  const [system, setSystem] = useState<ComputerSystem>(known ?? systemOfThisBrowser);
  const [allowsShell, setAllowsShell] = useState(false);
  const [likeId, setLikeId] = useState('');
  const examples = useExamples();
  const like = examples.find(({ id }) => id === likeId);
  const command =
    options === undefined
      ? commandFor(commands, system, like?.offered ?? (allowsShell ? itsShell : nothingMore))
      : commandWith(commands, system, options);
  return (
    <>
      <ChoiceGroup label={t`System`} choices={systems} selected={system} onSelect={setSystem} />
      <Text color="$textMuted">{howTo[system]}</Text>
      <YStack bg="$field" rounded="$4" p="$3">
        <Text fontSize="$2" select="text" aria-label={t`Command`} style={codeStyle}>
          {command}
        </Text>
      </YStack>
      <Button
        look="primary"
        icon={Copy}
        onPress={() => void copyText(command, t`Command`)}
      >{t`Copy the command`}</Button>
      {options === undefined ? (
        <LikeAnother examples={examples} chosen={like} onChoose={setLikeId} />
      ) : null}
      <Reveal open={!like && options === undefined} inGap="$4">
        <Group>
          <SwitchRow
            label={t`Offer its shell`}
            icon="shell"
            hint={t`Then press Allow in its settings`}
            value={allowsShell}
            onChange={setAllowsShell}
          />
        </Group>
      </Reveal>
      <Text color="$textMuted">
        {Platform.OS === 'web'
          ? t`Its page appears as soon as it runs.`
          : t`To copy it there, open ${hubUrl}/devices on that computer.`}
      </Text>
    </>
  );
}

export function AddComputerSheet({ payload }: SheetProps<'add-computer-sheet'>) {
  return (
    <BottomSheet id="add-computer-sheet" title={t`Add a computer`} subtitle={payload?.displayName}>
      <QueryView
        query={useInstallCommands()}
        loading={t`Loading the command…`}
        failed={t`No command to show`}
        fits="content"
      >
        {(commands) => (
          <Command commands={commands} known={payload?.system} options={payload?.options} />
        )}
      </QueryView>
    </BottomSheet>
  );
}

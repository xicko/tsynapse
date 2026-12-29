import { t } from '@lingui/core/macro';
import { BottomSheet, Text } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { allowCommand, forgetCommand } from '../owner-key/allow-command';
import { ownerKey } from '../owner-key/owner-key-queries';
import { RunCommand } from '../owner-key/run-command';
import { WithOwnerKey, type PhoneKey } from '../owner-key/with-owner-key';
import { useComputers } from '../use-computers';

import { useAskGuardAgain, useStepGuard } from './step-queries';

const sheetId = 'step-guard-sheet';

type Guarded = { readonly nodeId: string };

type GuardPartProps = {
  readonly computer: string;
  readonly command: string;
  readonly onDone: () => void;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'step-guard-sheet': SheetDefinition<{ payload: Guarded }>;
  }
}

export function openStepGuard(nodeId: string) {
  void openSheet(sheetId, { nodeId });
}

function Muted({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$2" color="$textMuted">
      {children}
    </Text>
  );
}

function What({ computer }: { readonly computer: string }) {
  return (
    <YStack gap="$2">
      <Text>{t`With this, agents on ${computer} need your fingerprint for sudo, for deleting outside of their folder and the like.`}</Text>
      <Muted>{t`This guards against mistakes. It does not stop an agent that wants to get around it.`}</Muted>
      <Muted>{t`Codex works without Auto there, and commands that cannot be read are refused.`}</Muted>
    </YStack>
  );
}

function IsOn({ computer, command, onDone }: GuardPartProps) {
  return (
    <YStack gap="$4">
      <Text>{t`Dangerous steps of agents on ${computer} need your fingerprint.`}</Text>
      <Muted>{t`To turn it off, run this there in a terminal:`}</Muted>
      <RunCommand command={command} onDone={onDone} />
    </YStack>
  );
}

type AllowPhoneProps = GuardPartProps & { readonly code: string; readonly isOn: boolean };

function AllowPhone({ computer, command, onDone, code, isOn }: AllowPhoneProps) {
  return (
    <YStack gap="$4">
      {isOn ? null : <What computer={computer} />}
      <Text>
        {isOn
          ? t`${computer} does not know this phone yet. Run this there once, in a terminal:`
          : t`To turn it on, run this there once, in a terminal:`}
      </Text>
      <RunCommand command={command} code={code} onDone={onDone} />
    </YStack>
  );
}

function Guard({ nodeId, phoneKey }: Guarded & { readonly phoneKey?: PhoneKey }) {
  const guard = useStepGuard(nodeId, phoneKey?.publicKey);
  const computer = useComputers().nameOf(nodeId);
  const onDone = useAskGuardAgain(nodeId);
  return (
    <QueryView
      query={guard}
      loading={t`Asking the computer…`}
      failed={t`This is not possible now`}
      fits="content"
    >
      {({ isOn, knowsKey, program }) => {
        if (isOn && (knowsKey || !phoneKey)) {
          const command = forgetCommand(program, 'steps');
          return <IsOn computer={computer} command={command} onDone={onDone} />;
        }
        if (!phoneKey) return <What computer={computer} />;
        const command = allowCommand(program, phoneKey.publicKey, 'steps');
        return (
          <AllowPhone
            computer={computer}
            command={command}
            code={phoneKey.code}
            isOn={isOn}
            onDone={onDone}
          />
        );
      }}
    </QueryView>
  );
}

function GuardFor({ nodeId }: Guarded) {
  const computer = useComputers().nameOf(nodeId);
  if (!ownerKey) return <Guard nodeId={nodeId} />;
  return (
    <WithOwnerKey about={<What computer={computer} />}>
      {(key) => <Guard nodeId={nodeId} phoneKey={key} />}
    </WithOwnerKey>
  );
}

export function StepGuardSheet({ payload }: SheetProps<'step-guard-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Dangerous steps`}>
      {payload ? <GuardFor nodeId={payload.nodeId} /> : null}
    </BottomSheet>
  );
}

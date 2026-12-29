import { t } from '@lingui/core/macro';
import type { AgentSession, OwnerQuestion } from '@tsynapse/api';
import { Copy, Fingerprint } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { Failure } from '@/components/failure';
import { PlainText } from '@/components/plain-text-view';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { doubleTap } from '../approvals/request';
import { useComputers } from '../use-computers';
import { useOpenFor } from '../use-open-for';

import { allowCommand } from './allow-command';
import {
  useAllowEverything,
  useCreateKey,
  useOwnerKey,
  useQuestion,
  type Outcome,
} from './everything-queries';

const sheetId = 'everything-sheet';

type EverythingRequest = { readonly session: AgentSession };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'everything-sheet': SheetDefinition<{ payload: EverythingRequest }>;
  }
}

export function openEverything(session: AgentSession) {
  void openSheet(sheetId, { session });
}

const outcomes: Readonly<Partial<Record<Outcome, string>>> = {
  blocked: t`The fingerprint reader is locked. Unlock the phone with its PIN, then try again.`,
  invalid: t`This key no longer counts. Create a new one.`,
  foreign: t`The computer asked for something else, so nothing was signed.`,
};

function Code({ children, label }: { readonly children: string; readonly label: string }) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted">
        {label}
      </Text>
      <PlainText code fontSize="$3" p="$3" rounded="$4" bg="$field">
        {children}
      </PlainText>
    </YStack>
  );
}

function CreateKey({ isInvalid }: { readonly isInvalid: boolean }) {
  const { mutate, isPending, error } = useCreateKey();
  return (
    <YStack gap="$4">
      <Text>
        {isInvalid
          ? t`The fingerprints of this phone were changed, so its key no longer counts.`
          : t`This needs a key that never leaves this phone. Each use of it asks for your fingerprint.`}
      </Text>
      <Failure what={t`Create the key`} error={error} />
      <Button look="primary" icon={Fingerprint} busy={isPending} onPress={() => mutate()}>
        {isInvalid ? t`Create a new key` : t`Create the key`}
      </Button>
    </YStack>
  );
}

type KeyProps = { readonly publicKey: string; readonly code: string };

type UnknownKeyProps = KeyProps & {
  readonly computer: string;
  readonly program: string;
  readonly onDone: () => void;
};

function UnknownKey({ publicKey, code, computer, program, onDone }: UnknownKeyProps) {
  const command = allowCommand(program, publicKey);
  return (
    <YStack gap="$4">
      <Text>{t`${computer} does not know this phone yet. Run this there once, in a terminal:`}</Text>
      <Code label={t`Command`}>{command}</Code>
      <Code label={t`The command has to show this code`}>{code}</Code>
      <Button
        look="primary"
        icon={Copy}
        onPress={() => void copyText(command, t`Command`)}
      >{t`Copy the command`}</Button>
      <Button onPress={onDone}>{t`I ran it`}</Button>
    </YStack>
  );
}

type AgreeProps = EverythingRequest & {
  readonly publicKey: string;
  readonly statement: NonNullable<OwnerQuestion['statement']>;
};

function Agree({ session, publicKey, statement }: AgreeProps) {
  const { mutate, data, isPending, error } = useAllowEverything(session.id, publicKey);
  const ready = useOpenFor(doubleTap);
  const problem = data && outcomes[data];
  const allow = () => {
    if (!ready) return;
    mutate(undefined, {
      onSuccess: (outcome) => {
        if (outcome === 'allowed') void SheetManager.hide(sheetId);
      },
    });
  };
  return (
    <YStack gap="$4">
      <PlainText fontWeight="600">{statement.about}</PlainText>
      <Text color="$warningText">{t`It can delete, send and change whatever you can on ${{ computer: statement.computerName }}, also because of a text that it reads.`}</Text>
      <Text
        fontSize="$2"
        color="$textMuted"
      >{t`Questions and plans still come to you. It ends at a usage limit, and whenever you want on any device.`}</Text>
      {problem ? <Text color="$dangerText">{problem}</Text> : null}
      <Failure what={t`Allow everything`} error={error} />
      <Button
        key={ready ? 'everything' : 'everything later'}
        look="danger"
        icon={Fingerprint}
        busy={isPending}
        disabled={!ready || isPending}
        onPress={allow}
      >{t`Allow everything`}</Button>
    </YStack>
  );
}

function WithKey({ session, publicKey, code }: EverythingRequest & KeyProps) {
  const question = useQuestion(session.id, publicKey);
  const computer = useComputers().nameOf(session.nodeId);
  return (
    <QueryView
      query={question}
      loading={t`Asking the computer…`}
      failed={t`This is not possible now`}
      fits="content"
    >
      {({ statement, program = '' }) =>
        statement ? (
          <Agree session={session} publicKey={publicKey} statement={statement} />
        ) : (
          <UnknownKey
            publicKey={publicKey}
            code={code}
            computer={computer}
            program={program}
            onDone={() => void question.refetch()}
          />
        )
      }
    </QueryView>
  );
}

function Steps({ session }: EverythingRequest) {
  return (
    <QueryView
      query={useOwnerKey()}
      loading={t`Looking for the key…`}
      failed={t`Could not read the key`}
      fits="content"
    >
      {(key) => {
        if (key?.state === 'there' && key.publicKey && key.code) {
          return <WithKey session={session} publicKey={key.publicKey} code={key.code} />;
        }
        if (key?.state === 'no-fingerprint') {
          return <Text>{t`Set up a fingerprint or face on this device first.`}</Text>;
        }
        if (key?.state === 'missing' || key?.state === 'invalid') {
          return <CreateKey isInvalid={key.state === 'invalid'} />;
        }
        return <Text>{t`This needs Android 12 and a phone that keeps keys in its hardware.`}</Text>;
      }}
    </QueryView>
  );
}

export function EverythingSheet({ payload }: SheetProps<'everything-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Allow everything?`}>
      {payload ? <Steps session={payload.session} /> : null}
    </BottomSheet>
  );
}

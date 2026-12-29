import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Fingerprint } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { PlainText } from '@/components/plain-text-view';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { doubleTap } from '../approvals/request';
import { allowCommand } from '../owner-key/allow-command';
import { refusals, type Statement } from '../owner-key/owner-key-queries';
import { RunCommand } from '../owner-key/run-command';
import { WithOwnerKey, type PhoneKey } from '../owner-key/with-owner-key';
import { useComputers } from '../use-computers';
import { useOpenFor } from '../use-open-for';

import { useAllowEverything, useQuestion } from './everything-queries';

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

type AgreeProps = EverythingRequest & {
  readonly publicKey: string;
  readonly statement: Statement;
};

function Agree({ session, publicKey, statement }: AgreeProps) {
  const { mutate, data, isPending, error } = useAllowEverything(session.id, publicKey, statement);
  const ready = useOpenFor(doubleTap);
  const problem = data && data !== 'allowed' ? refusals[data] : undefined;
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

function WithKey({ session, publicKey, code }: EverythingRequest & PhoneKey) {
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
          <YStack gap="$4">
            <Text>{t`${computer} does not know this phone yet. Run this there once, in a terminal:`}</Text>
            <RunCommand
              command={allowCommand(program, publicKey, 'everything')}
              code={code}
              onDone={() => void question.refetch()}
            />
          </YStack>
        )
      }
    </QueryView>
  );
}

export function EverythingSheet({ payload }: SheetProps<'everything-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Allow everything?`}>
      {payload ? (
        <WithOwnerKey>{(key) => <WithKey session={payload.session} {...key} />}</WithOwnerKey>
      ) : null}
    </BottomSheet>
  );
}

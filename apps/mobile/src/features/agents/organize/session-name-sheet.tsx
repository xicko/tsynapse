import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { TextQuote } from '@tamagui/lucide-icons';
import { BottomSheet, Button, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';

import { useSession } from '../sessions/session-queries';
import { firstWords, isUnnamed, sessionName, usualName } from '../session-name';

import { useOrganizeSession } from './organize-queries';

const sheetId = 'session-name-sheet';
const longestName = 200;
const followsWork = t`Leave it empty, and the name says what the worker does now.`;

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'session-name-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function NameForm({ session }: { readonly session: AgentSession }) {
  const [name, setName] = useState(isUnnamed(session) ? '' : session.title);
  const { mutateAsync } = useOrganizeSession(session);
  const form = useSheetForm({ sheetId, fields: ['title'], failed: t`The name was not saved` });
  const suggestion = firstWords(session.prompt);

  const save = (title: string) =>
    void form.save(async () => {
      const saved = await mutateAsync({ title });
      return { title: t`Renamed`, message: revealHidden(saved.title) };
    });

  return (
    <>
      <TextField
        label={t`Name`}
        placeholder={usualName(session)}
        value={name}
        hint={session.role === 'worker' ? followsWork : undefined}
        error={form.problems.title}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        returnKeyType="done"
        onChangeText={(text) => {
          setName(text);
          form.forget('title');
        }}
        onSubmitEditing={() => save(name.trim())}
      />
      {suggestion && suggestion !== sessionName(session) ? (
        <Button
          height="auto"
          minH="$true"
          py="$2"
          justify="flex-start"
          icon={TextQuote}
          onPress={() => save(suggestion)}
        >
          {t`Use “${{ revealHidden: revealHidden(suggestion) }}”`}
        </Button>
      ) : null}
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => save(name.trim())}
      />
    </>
  );
}

function RenameSheet({ sessionId }: { readonly sessionId: string }) {
  const { data: session } = useSession(sessionId);
  return (
    <BottomSheet id={sheetId} title={t`Rename`} subtitle={session && sessionName(session)}>
      {session ? <NameForm session={session} /> : null}
    </BottomSheet>
  );
}

export function SessionNameSheet({ payload }: SheetProps<'session-name-sheet'>) {
  return payload ? <RenameSheet sessionId={payload.sessionId} /> : null;
}

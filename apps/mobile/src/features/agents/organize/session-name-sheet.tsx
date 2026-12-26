import type { AgentSession } from '@tsynapse/api';
import { Check, TextQuote } from '@tamagui/lucide-icons';
import { BottomSheet, Button, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { folderName } from '../names';
import { useSession } from '../sessions/session-queries';
import { revealHidden } from '../text/plain-text';

import { useOrganizeSession } from './organize-queries';

const sheetId = 'session-name-sheet';
const longestName = 200;
const longestSuggestion = 80;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'session-name-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function firstLineOf({ prompt }: AgentSession): string {
  const line = prompt.trim().split('\n', 1)[0]?.trim() ?? '';
  if (line.length <= longestSuggestion) return line;
  const cut = line.slice(0, longestSuggestion);
  return `${cut.slice(0, Math.max(cut.lastIndexOf(' '), longestSuggestion / 2)).trimEnd()}…`;
}

function NameForm({ session }: { readonly session: AgentSession }) {
  const automatic = session.question
    ? 'Your question'
    : `${session.provider} in ${folderName(session.directory)}`;
  const [name, setName] = useState(session.title === automatic ? '' : session.title);
  const { mutateAsync } = useOrganizeSession(session);
  const form = useSheetForm({ sheetId, fields: ['title'], failed: 'The name was not saved' });
  const suggestion = firstLineOf(session);

  const save = (title: string) =>
    void form.save(async () => {
      const saved = await mutateAsync({ title });
      return { title: 'Renamed', message: revealHidden(saved.title) };
    });

  return (
    <>
      <TextField
        label="Name"
        placeholder={automatic}
        hint={
          session.question
            ? 'Without a name it is called after your question.'
            : `Without a name it is called “${automatic}”.`
        }
        value={name}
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
      {suggestion && suggestion !== session.title ? (
        <Button
          height="auto"
          minH={44}
          py="$2"
          justify="flex-start"
          icon={TextQuote}
          onPress={() => save(suggestion)}
        >
          {`Use “${revealHidden(suggestion)}”`}
        </Button>
      ) : null}
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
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
    <BottomSheet id={sheetId} title="Rename" subtitle={session && revealHidden(session.title)}>
      {session ? <NameForm session={session} /> : null}
    </BottomSheet>
  );
}

export function SessionNameSheet({ payload }: SheetProps<'session-name-sheet'>) {
  return payload ? <RenameSheet sessionId={payload.sessionId} /> : null;
}

import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { BottomSheet, Group, Row, showToast, SwitchRow } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';

import { openSheet } from '@/sheets/open-sheet';

import { useOrganizeSession } from '../organize/organize-queries';
import { useSession } from '../sessions/session-queries';
import { sessionName } from '../session-name';

import { ProjectChoices } from './project-choices';
import { useUndoMove } from './use-undo-move';

const sheetId = 'move-session-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'move-session-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function MoveForm({ session }: { readonly session: AgentSession }) {
  const [leads, setLeads] = useState(false);
  const { mutateAsync, isPending, variables } = useOrganizeSession(session);
  const shown = useStillShown();
  const undo = useUndoMove(session);

  const move = (projectId: string, message: (leads: boolean) => string, manager?: string) =>
    void mutateAsync({
      projectId,
      ...(leads && projectId ? { role: 'manager' as const } : {}),
    }).then(
      ({ role }) => {
        if (shown.current) void SheetManager.hide(sheetId);
        showToast({
          title: t`Moved`,
          message: message(role === 'manager'),
          action: undo(leads ? manager : undefined),
        });
      },
      (error: unknown) => showFailure(t`Not moved`, error),
    );

  return (
    <YStack gap="$4">
      <Group>
        <SwitchRow
          label={t`Make it the manager`}
          icon="manager"
          hint={t`The manager before stays in the project`}
          value={leads}
          onChange={setLeads}
        />
      </Group>
      <ProjectChoices
        except={session.projectId}
        busy={isPending ? variables.projectId : undefined}
        onChoose={({ id, name, manager }) => {
          const project = revealHidden(name);
          move(
            id,
            (isManager) =>
              isManager
                ? t`It belongs to ${project} as its manager now.`
                : t`It belongs to ${project} now.`,
            manager?.id,
          );
        }}
        onNew={() => void openSheet('new-project-sheet', { sessionId: session.id })}
      />
      {session.moved ? (
        <Group>
          <Row
            title={t`Back to its own project`}
            detail={session.directory}
            icon="takeBack"
            busy={isPending && variables.projectId === ''}
            onPress={() => move('', () => t`It belongs to the project of its folder again.`)}
          />
        </Group>
      ) : null}
    </YStack>
  );
}

function MoveSheet({ sessionId }: { readonly sessionId: string }) {
  const { data: session } = useSession(sessionId);
  return (
    <BottomSheet
      id={sheetId}
      title={t`Move to a project`}
      subtitle={session && sessionName(session)}
    >
      {session ? <MoveForm session={session} /> : null}
    </BottomSheet>
  );
}

export function MoveSessionSheet({ payload }: SheetProps<'move-session-sheet'>) {
  return payload ? <MoveSheet sessionId={payload.sessionId} /> : null;
}

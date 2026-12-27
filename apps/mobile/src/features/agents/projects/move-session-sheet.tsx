import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { BottomSheet, Group, Row, showToast, SwitchRow } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';

import { useOrganizeSession } from '../organize/organize-queries';
import { useSession } from '../sessions/session-queries';

import { ProjectChoices } from './project-choices';
import { useProject } from './project-queries';
import { isLoneSession } from './project-words';

const sheetId = 'move-session-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'move-session-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function MoveForm({ session }: { readonly session: AgentSession }) {
  const { data: project } = useProject(session.projectId);
  const [wanted, setWanted] = useState<boolean>();
  const { mutateAsync, isPending, variables } = useOrganizeSession(session);
  const shown = useStillShown();
  const leads = wanted ?? (project !== undefined && isLoneSession(project));

  const move = (projectId: string, message: string) =>
    void mutateAsync({
      projectId,
      ...(leads && projectId ? { role: 'manager' as const } : {}),
    }).then(
      () => {
        if (shown.current) void SheetManager.hide(sheetId);
        showToast({ title: t`Moved`, message });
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
          onChange={setWanted}
        />
      </Group>
      <ProjectChoices
        except={session.projectId}
        busy={isPending ? variables.projectId : undefined}
        onChoose={({ id, name }) => {
          const project = revealHidden(name);
          move(
            id,
            leads
              ? t`It belongs to ${project} as its manager now.`
              : t`It belongs to ${project} now.`,
          );
        }}
      />
      {session.moved ? (
        <Group>
          <Row
            title={t`Back to its own project`}
            detail={session.directory}
            icon="takeBack"
            busy={isPending && variables.projectId === ''}
            onPress={() => move('', t`It belongs to the project of its folder again.`)}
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
      subtitle={session && revealHidden(session.title)}
    >
      {session ? <MoveForm session={session} /> : null}
    </BottomSheet>
  );
}

export function MoveSessionSheet({ payload }: SheetProps<'move-session-sheet'>) {
  return payload ? <MoveSheet sessionId={payload.sessionId} /> : null;
}

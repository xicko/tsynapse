import type { AgentSession } from '@tsynapse/api';
import { FolderSync } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row, showToast, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { showFailure } from '@/hub/show-failure';

import { useOrganizeSession } from '../organize/organize-queries';
import { useSession } from '../sessions/session-queries';
import { revealHidden } from '../text/plain-text';

import { ProjectChoices } from './project-choices';
import { useProject } from './project-queries';
import { isLoneSession } from './project-words';

const sheetId = 'move-session-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'move-session-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function MoveForm({ session }: { readonly session: AgentSession }) {
  const { data: project } = useProject(session.projectId);
  const [wanted, setWanted] = useState<boolean>();
  const { mutate, isPending, variables } = useOrganizeSession(session);
  const leads = wanted ?? (project !== undefined && isLoneSession(project));

  const move = (projectId: string, message: string) =>
    mutate(
      { projectId, ...(leads && projectId ? { role: 'manager' as const } : {}) },
      {
        onSuccess: () => {
          void SheetManager.hide(sheetId);
          showToast({ title: 'Moved', message });
        },
        onError: (error) => showFailure('Not moved', error),
      },
    );

  return (
    <YStack gap="$4">
      <Group>
        <SwitchRow
          label="Make it the manager"
          hint="The manager is the conversation you see in the list. The one before stays on the page of the project."
          value={leads}
          onChange={setWanted}
        />
      </Group>
      <ProjectChoices
        except={session.projectId}
        busy={isPending ? variables.projectId : undefined}
        onChoose={({ id, name }) =>
          move(id, `It belongs to ${revealHidden(name)}${leads ? ' as its manager' : ''} now.`)
        }
      />
      {session.moved ? (
        <Group>
          <Row
            title="Back to the project of its folder"
            detail={session.directory}
            icon={FolderSync}
            busy={isPending && variables.projectId === ''}
            onPress={() => move('', 'It belongs to the project of its folder again.')}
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
      title="Move to a project"
      subtitle={session && revealHidden(session.title)}
    >
      <SheetScroll>{session ? <MoveForm session={session} /> : null}</SheetScroll>
    </BottomSheet>
  );
}

export function MoveSessionSheet({ payload }: SheetProps<'move-session-sheet'>) {
  return payload ? <MoveSheet sessionId={payload.sessionId} /> : null;
}

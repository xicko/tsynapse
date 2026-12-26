import type { AgentProject } from '@tsynapse/api';
import { BottomSheet, confirm, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';
import { showFailure } from '@/hub/show-failure';

import { revealHidden } from '../text/plain-text';

import { ProjectChoices } from './project-choices';
import { useJoinProject, useProject } from './project-queries';

const sheetId = 'join-project-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'join-project-sheet': SheetDefinition<{ payload: { readonly projectId: string } }>;
  }
}

function JoinSheet({ projectId }: { readonly projectId: string }) {
  const { data: project } = useProject(projectId);
  const { mutate, isPending, variables } = useJoinProject(projectId);
  const name = project ? revealHidden(project.name) : '';

  const join = async (into: AgentProject) => {
    const target = revealHidden(into.name);
    const agreed = await confirm({
      title: `Join ${name} with ${target}?`,
      message: `All agents of ${name} go to ${target}, which keeps its name and its manager. You can move single agents back, but not split the projects again.`,
      confirmLabel: 'Join',
      destroys: true,
    });
    if (!agreed) return;
    mutate(into.id, {
      onSuccess: () => {
        void SheetManager.hide(sheetId);
        showToast({ title: 'Joined', message: `${name} is now a part of ${target}.` });
      },
      onError: (error) => showFailure('Not joined', error),
    });
  };

  return (
    <BottomSheet id={sheetId} title="Join with another project" subtitle={name}>
      <SheetScroll>
        <ProjectChoices
          except={projectId}
          busy={isPending ? variables : undefined}
          onChoose={(into) => void join(into)}
        />
      </SheetScroll>
    </BottomSheet>
  );
}

export function JoinProjectSheet({ payload }: SheetProps<'join-project-sheet'>) {
  return payload ? <JoinSheet projectId={payload.projectId} /> : null;
}

import type { AgentProject } from '@tsynapse/api';
import { BottomSheet, confirm, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { SheetScroll } from '@/components/sheet-scroll';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';

import { revealHidden } from '../text/plain-text';

import { ProjectChoices } from './project-choices';
import { useJoinProject, useProject } from './project-queries';

const sheetId = 'join-project-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'join-project-sheet': SheetDefinition<{ payload: { readonly projectId: string } }>;
  }
}

function JoinSheet({ projectId }: { readonly projectId: string }) {
  const { data: project } = useProject(projectId);
  const { mutateOnce, isPending, variables } = useJoinProject(projectId);
  const shown = useStillShown();
  const name = project ? revealHidden(project.name) : '';

  const join = async (into: AgentProject) => {
    const target = revealHidden(into.name);
    const agreed = await confirm({
      title: `Join ${name} with ${target}?`,
      message: `All its agents go to ${target}. You can move single agents back, but not split the projects again.`,
      confirmLabel: 'Join',
      destroys: true,
    });
    if (!agreed) return;
    await mutateOnce(into.id)?.then(
      () => {
        if (shown.current) void SheetManager.hide(sheetId);
        showToast({ title: 'Joined', message: `${name} is now a part of ${target}.` });
      },
      (error: unknown) => showFailure('Not joined', error),
    );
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

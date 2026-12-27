import { t } from '@lingui/core/macro';
import type { AgentProject, ChangeProjectInputBody } from '@tsynapse/api';
import { Eye, EyeOff, Info, Merge, PenLine, Pin, PinOff } from '@tamagui/lucide-icons';
import { showToast, type MenuItem } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { openProject } from '../open-agent';

import { useChangeProject } from './project-queries';

export function useOrganizeProject(project: AgentProject) {
  const { id: projectId, name, pinned = false, hidden = false } = project;
  const { mutateOnce, isPending } = useChangeProject(projectId);

  const change = (body: ChangeProjectInputBody, onSaved?: () => void) =>
    void mutateOnce(body)?.then(onSaved, (error: unknown) => showFailure(t`Not saved`, error));
  const show = () => change({ hidden: false });

  return {
    pinned,
    hidden,
    changing: isPending,
    togglePinned: () => change({ pinned: !pinned }),
    toggleHidden: () => {
      if (hidden) show();
      else {
        change({ hidden: true }, () =>
          showToast({
            title: t({ message: 'Hidden', context: 'a project was just hidden' }),
            message: t`${revealHidden(name)} is in the archive.`,
            action: { label: t`Undo`, onPress: show },
          }),
        );
      }
    },
    rename: () => void openSheet('project-name-sheet', { projectId }),
    join: () => void openSheet('join-project-sheet', { projectId }),
  };
}

export const hideWords = (hidden: boolean) =>
  hidden ? { label: t`Back to the list`, icon: Eye } : { label: t`Hide`, icon: EyeOff };

export function useProjectMenu(project: AgentProject): readonly MenuItem[] {
  const { pinned, hidden, ...organizing } = useOrganizeProject(project);
  return [
    { name: 'about', label: t`About the project`, icon: Info, run: () => openProject(project.id) },
    ...(project.manager
      ? [
          {
            name: 'pin',
            label: pinned ? t`Unpin` : t`Pin`,
            icon: pinned ? PinOff : Pin,
            run: organizing.togglePinned,
          },
        ]
      : []),
    { name: 'rename', label: t`Rename`, icon: PenLine, run: organizing.rename },
    { name: 'join', label: t`Join with another project`, icon: Merge, run: organizing.join },
    { name: 'hide', ...hideWords(hidden), run: organizing.toggleHidden },
  ];
}

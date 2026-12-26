import type { AgentProject, ChangeProjectInputBody } from '@tsynapse/api';
import { Eye, EyeOff, Info, Merge, PenLine, Pin, PinOff } from '@tamagui/lucide-icons';
import { showToast, type MenuItem } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';

import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { openProject } from '../open-agent';
import { revealHidden } from '../text/plain-text';

import { useChangeProject } from './project-queries';

export function useOrganizeProject(project: AgentProject) {
  const { id: projectId, name, pinned = false, hidden = false } = project;
  const { mutate, isPending } = useChangeProject(projectId);

  const change = (body: ChangeProjectInputBody, onSaved?: () => void) =>
    mutate(body, {
      onSuccess: onSaved,
      onError: (error) => showFailure('Not saved', error),
    });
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
            title: 'Hidden',
            message: `${revealHidden(name)} is in the archive.`,
            action: { label: 'Undo', onPress: show },
          }),
        );
      }
    },
    rename: () => void openSheet('project-name-sheet', { projectId }),
    join: () => void openSheet('join-project-sheet', { projectId }),
  };
}

export const hideWords = (hidden: boolean) =>
  hidden ? { label: 'Back to the list', icon: Eye } : { label: 'Hide', icon: EyeOff };

export function useProjectMenu(project: AgentProject): readonly MenuItem[] {
  const { pinned, hidden, ...organizing } = useOrganizeProject(project);
  return [
    { name: 'about', label: 'About the project', icon: Info, run: () => openProject(project.id) },
    ...(project.manager
      ? [
          {
            name: 'pin',
            label: pinned ? 'Unpin' : 'Pin',
            icon: pinned ? PinOff : Pin,
            run: organizing.togglePinned,
          },
        ]
      : []),
    { name: 'rename', label: 'Rename', icon: PenLine, run: organizing.rename },
    { name: 'join', label: 'Join with another project', icon: Merge, run: organizing.join },
    { name: 'hide', ...hideWords(hidden), run: organizing.toggleHidden },
  ];
}

import { t } from '@lingui/core/macro';
import type { AgentFolderChanges } from '@tsynapse/api';

type Obstacle = NonNullable<AgentFolderChanges['obstacle']>;
type Told = { readonly title: string; readonly message: string };

const told: Readonly<Record<Obstacle, Told>> = {
  no_git: {
    title: t`Git is not installed there`,
    message: t`Install Git there and start again.`,
  },
  no_repository: {
    title: t`The folder has no Git repository`,
    message: t`Without Git nobody knows what changed. The steps still show the edits.`,
  },
  ignored: {
    title: t`Git ignores this folder`,
    message: t`It is inside a repository that leaves it out, so its changes are not known.`,
  },
  slow: {
    title: t`The folder is too large to compare`,
    message: t`It took too long. The steps still show the edits.`,
  },
  not_begun: {
    title: t`The beginning is not known`,
    message: t`It is compared from your next message on.`,
  },
  no_folder: {
    title: t`The folder no longer exists`,
    message: t`It was moved or deleted on the computer.`,
  },
  unreadable: {
    title: t`Git could not read the repository`,
    message: t`Check it there with git status. An old version of Git can be the reason, too.`,
  },
};

export function obstacleText(obstacle: Obstacle): Told {
  return told[obstacle];
}

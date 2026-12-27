import type { AgentFolderChanges } from '@tsynapse/api';

type Obstacle = NonNullable<AgentFolderChanges['obstacle']>;
type Told = { readonly title: string; readonly message: string };

const told: Readonly<Record<Obstacle, Told>> = {
  no_git: {
    title: 'Git is not installed there',
    message: 'Install Git there and start again.',
  },
  no_repository: {
    title: 'The folder has no Git repository',
    message: 'Without Git nobody knows what changed. The steps still show the edits.',
  },
  ignored: {
    title: 'Git ignores this folder',
    message: 'It is inside a repository that leaves it out, so its changes are not known.',
  },
  slow: {
    title: 'The folder is too large to compare',
    message: 'It took too long. The steps still show the edits.',
  },
  not_begun: {
    title: 'The beginning is not known',
    message: 'It is compared from your next message on.',
  },
  no_folder: {
    title: 'The folder is gone',
    message: 'It was moved or deleted on the computer.',
  },
  unreadable: {
    title: 'Git could not read the repository',
    message: 'Look there with git status. An old version of Git can be the reason too.',
  },
};

export function obstacleText(obstacle: Obstacle): Told {
  return told[obstacle];
}

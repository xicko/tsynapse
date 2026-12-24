import type { AgentFolderChanges } from '@tsynapse/api';

type Obstacle = NonNullable<AgentFolderChanges['obstacle']>;
type Told = { readonly title: string; readonly message: string };

const told: Readonly<Record<Obstacle, Told>> = {
  no_git: {
    title: 'Git is not installed there',
    message: 'The computer compares the folder with the help of Git. Install it and start again.',
  },
  no_repository: {
    title: 'The folder has no Git repository',
    message:
      'Without one it is not known what changed. The steps of the agent still show its edits.',
  },
  ignored: {
    title: 'Git ignores this folder',
    message: 'It is inside a repository that leaves it out, so its changes are not known.',
  },
  slow: {
    title: 'The folder is too large to compare',
    message:
      'The computer did not get through it in time. The steps of the agent still show its edits.',
  },
  not_begun: {
    title: 'The beginning is not known',
    message:
      'The computer remembers a folder from the moment an agent starts in it. The next message that starts the agent again begins it.',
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

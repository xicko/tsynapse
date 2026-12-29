import { whenLoaded } from '@tsynapse/ui';

export const AccountsScreen = whenLoaded(
  async () => (await import('../accounts/accounts-screen')).AccountsScreen,
);
export const ArchivedSessions = whenLoaded(
  async () => (await import('../organize/archived-sessions')).ArchivedSessions,
);
export const ArtifactsScreen = whenLoaded(
  async () => (await import('../artifacts/artifacts-screen')).ArtifactsScreen,
);
export const HiddenProjects = whenLoaded(
  async () => (await import('../projects/hidden-projects')).HiddenProjects,
  () => null,
);
export const LoadScreen = whenLoaded(async () => (await import('../load/load-screen')).LoadScreen);
export const TodosScreen = whenLoaded(
  async () => (await import('../todos/todos-screen')).TodosScreen,
);
export const UnpushedScreen = whenLoaded(
  async () => (await import('../unpushed/unpushed-screen')).UnpushedScreen,
);

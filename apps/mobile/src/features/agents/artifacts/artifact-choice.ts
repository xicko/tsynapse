import type { AgentArtifact, AgentProject } from '@tsynapse/api';

export const lists = [
  { value: 'review', label: 'To review' },
  { value: 'all', label: 'All' },
  { value: 'starred', label: 'With a star' },
] as const;

export const kindChoices = [
  { value: 'any', label: 'All kinds' },
  { value: 'page', label: 'Pages' },
  { value: 'document', label: 'Documents' },
  { value: 'picture', label: 'Pictures' },
  { value: 'file', label: 'Files' },
] as const;

export type ListName = (typeof lists)[number]['value'];

export type ArtifactFilter = {
  readonly kind?: AgentArtifact['kind'] | undefined;
  readonly project?: Pick<AgentProject, 'id' | 'name'> | undefined;
};

export type LibraryChoice = {
  readonly show: Exclude<ListName, 'review'>;
  readonly search: string;
  readonly kind?: AgentArtifact['kind'] | undefined;
  readonly projectId?: string | undefined;
};

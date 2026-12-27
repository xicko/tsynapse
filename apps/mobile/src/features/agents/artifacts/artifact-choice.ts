import { t } from '@lingui/core/macro';
import type { AgentArtifact, AgentProject } from '@tsynapse/api';

export const lists = [
  { value: 'review', label: t`To review` },
  { value: 'all', label: t`All` },
  { value: 'starred', label: t`With a star` },
] as const;

export const kindChoices = [
  { value: 'any', label: t`All kinds` },
  { value: 'page', label: t`Pages` },
  { value: 'document', label: t`Documents` },
  { value: 'picture', label: t`Pictures` },
  { value: 'file', label: t`Files` },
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

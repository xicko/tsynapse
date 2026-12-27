import type { AgentArtifact } from '@tsynapse/api';
import { File, FileImage, FileText, PanelsTopLeft } from '@tamagui/lucide-icons';

import type { ItemGroup } from '@/queries/grouped-list';
import { dayName, timeInDay } from '@/time/format-time';

const kinds = {
  page: { word: 'Page', icon: PanelsTopLeft },
  document: { word: 'Document', icon: FileText },
  picture: { word: 'Picture', icon: FileImage },
  file: { word: 'File', icon: File },
} as const;

export const iconOf = ({ kind }: AgentArtifact) => kinds[kind].icon;

export function detailOf({ kind, at, recipient }: AgentArtifact, now: number): string {
  const what = recipient ? `File for ${recipient}` : kinds[kind].word;
  return `${what} · ${timeInDay(at, now)}`;
}

export function byDay(
  artifacts: readonly AgentArtifact[],
  now: number,
): readonly ItemGroup<AgentArtifact>[] {
  const labels = [...new Set(artifacts.map(({ at }) => dayName(at, now)))];
  return labels.map((label) => ({
    label,
    items: artifacts.filter(({ at }) => dayName(at, now) === label),
  }));
}

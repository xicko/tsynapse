import { t } from '@lingui/core/macro';
import type { AgentArtifact } from '@tsynapse/api';
import { File, FileImage, FileText, PanelsTopLeft } from '@tamagui/lucide-icons';

import { revealHidden } from '@/components/plain-text';
import type { ItemGroup } from '@/queries/grouped-list';
import { dayName, timeInDay } from '@/time/format-time';

const kinds = {
  page: { word: t`Page`, icon: PanelsTopLeft },
  document: { word: t`Document`, icon: FileText },
  picture: { word: t`Picture`, icon: FileImage },
  file: { word: t`File`, icon: File },
} as const;

export const iconOf = ({ kind }: AgentArtifact) => kinds[kind].icon;

export function partsOf(artifact: AgentArtifact, now: number): readonly string[] {
  const { kind, at, recipient, sessionTitle } = artifact;
  return [
    recipient ? t`File for ${recipient}` : kinds[kind].word,
    ...(sessionTitle ? [revealHidden(sessionTitle)] : []),
    timeInDay(at, now),
  ];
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

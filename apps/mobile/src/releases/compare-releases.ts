import { t } from '@lingui/core/macro';
export type Age = 'same' | 'older' | 'newer' | 'other' | 'unknown';

const releaseName = /^(\d{4}-\d{2}-\d{2})-[0-9a-f]{12}$/;

const dayOf = (release: string) => releaseName.exec(release)?.[1];

export function compareReleases(own: string | undefined, hub: string | undefined): Age {
  if (!own || !hub) return 'unknown';
  if (own === hub) return 'same';
  const [ownDay, hubDay] = [dayOf(own), dayOf(hub)];
  if (!ownDay || !hubDay) return 'unknown';
  if (ownDay === hubDay) return 'other';
  return ownDay < hubDay ? 'older' : 'newer';
}

const texts: Readonly<Record<Age, string | undefined>> = {
  same: undefined,
  unknown: undefined,
  older: t`This app is older than the hub.`,
  newer: t`This app is newer than the hub.`,
  other: t`This app and the hub are not the same version.`,
};

export const ageText = (age: Age) => texts[age];

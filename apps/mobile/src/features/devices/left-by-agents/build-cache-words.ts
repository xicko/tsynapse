import { t } from '@lingui/core/macro';
import type { AgentLeftoverList, BuildCache } from '@tsynapse/api';

import { formatBytes } from '@/features/files/file-facts';

const large = 5_000_000_000;

type About = { readonly name: string; readonly detail: string; readonly command?: string };

const about: Record<BuildCache['kind'], About> = {
  'go-builds': {
    name: t`What Go compiled`,
    detail: t`Deleted after 5 days without use`,
    command: 'go clean -cache',
  },
  'go-modules': {
    name: t`Modules that Go downloaded`,
    detail: t`Never deleted by itself`,
    command: 'go clean -modcache',
  },
  gradle: {
    name: t`Cache of Gradle`,
    detail: t`Deleted after 7 to 30 days without use`,
  },
  cargo: {
    name: t`Crates that Cargo downloaded`,
    detail: t`Deleted after 3 months without use`,
  },
};

export const aboutCache = ({ kind }: BuildCache) => about[kind];

const sizeOf = ({ sizeBytes = 0 }: BuildCache) => sizeBytes;

const largestFirst = (caches: readonly BuildCache[]) =>
  [...caches].sort((one, other) => sizeOf(other) - sizeOf(one));

export const cachesOf = ({ caches = [] }: AgentLeftoverList) =>
  largestFirst(caches.filter(({ sizeBytes }) => sizeBytes !== 0));

export function largeCachesOf(list: AgentLeftoverList): string | undefined {
  const named = cachesOf(list)
    .filter((cache) => sizeOf(cache) > large)
    .map((cache) => `${aboutCache(cache).name} (${formatBytes(sizeOf(cache))})`);
  return named.length > 0 ? named.join(', ') : undefined;
}

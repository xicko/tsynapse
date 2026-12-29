import { t } from '@lingui/core/macro';
import type { BuildCache, Node } from '@tsynapse/api';
import { Copy, SquareTerminal } from '@tamagui/lucide-icons';
import { Group, type MenuItem, Row, Section, showMenu, Text } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { formatBytes } from '@/features/files/file-facts';
import { hostsOf } from '@/features/terminals/hosts';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';

import { aboutCache } from './build-cache-words';

type CacheRowProps = { readonly node: Node; readonly cache: BuildCache };

function CacheRow({ node, cache }: CacheRowProps) {
  const { openOn, openingOn } = useNewTerminal();
  const [host] = hostsOf([node]);
  const { name, detail, command } = aboutCache(cache);
  const size = cache.sizeBytes === undefined ? t`measuring…` : formatBytes(cache.sizeBytes);
  const actions: readonly MenuItem[] = [
    ...(command
      ? [
          {
            name: 'empty',
            label: t`Type “${command}” in a terminal`,
            icon: SquareTerminal,
            blocked: host?.obstacle?.title,
            run: () => void openOn(node, { typed: command }),
          },
        ]
      : []),
    {
      name: 'copy-path',
      label: t`Copy the path`,
      icon: Copy,
      run: () => void copyText(cache.folder, t`Path`),
    },
  ];
  return (
    <Row
      icon="folder"
      title={name}
      titleLines={2}
      detail={detail}
      label={[name, size, detail].join(', ')}
      trailing={
        <Text fontSize="$2" color="$textMuted">
          {size}
        </Text>
      }
      busy={openingOn === node.id}
      actions={actions}
      onPress={(event) => showMenu(name, actions, event)}
    />
  );
}

type BuildCachesProps = { readonly node: Node; readonly caches: readonly BuildCache[] };

export function BuildCaches({ node, caches }: BuildCachesProps) {
  if (caches.length === 0) return null;
  return (
    <Section label={t`Caches of builds`}>
      <Group>
        {caches.map((cache) => (
          <CacheRow key={cache.kind} node={node} cache={cache} />
        ))}
      </Group>
      <Text
        px="$1"
        fontSize="$2"
        color="$textMuted"
      >{t`They belong to the whole computer. tsynapse never deletes them. A command starts when you press Enter.`}</Text>
    </Section>
  );
}

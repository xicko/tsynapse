import { plural, t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { useQuery } from '@tanstack/react-query';

import { formatBytes } from '@/features/files/file-facts';
import { useNode } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { FactRow } from './fact-section';
import { useIsOwn } from './history/use-is-own';
import { useLooks } from './history/use-looks';
import { deviceKeys } from './keys';

const day = 86_400_000;

function useGrownFolder(deviceId: string) {
  const { api } = useHub();
  const node = useNode(deviceId);
  const canTell = node?.connected === true && node.capabilities.includes('terminal');
  return useQuery({
    queryKey: deviceKeys.grownFolder(deviceId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/devices/{deviceId}/grown-folder', { params: { path: { deviceId } }, signal }),
      ),
    enabled: useLooks() && canTell,
    retry: false,
  });
}

type GrownFolderProps = { readonly device: Device; readonly now: number };

export function GrownFolder({ device, now }: GrownFolderProps) {
  const query = useGrownFolder(device.id);
  const isOwn = useIsOwn(device);
  useTellMissing(query, t`the folder that grew`, isOwn);
  const { folder, bytes, since } = query.data ?? {};
  if (!isOwn || !folder || !bytes || !since) return null;
  const size = formatBytes(bytes);
  const days = Math.max(1, Math.round((now - Date.parse(since)) / day));
  return (
    <>
      <FactRow canCopy label={t`Grew most`} icon="folder" value={folder} />
      <Text fontSize="$2" color="$textMuted">
        {plural(days, {
          one: `${size} of it came in the last day.`,
          other: `${size} of it came in the last # days.`,
        })}
      </Text>
    </>
  );
}

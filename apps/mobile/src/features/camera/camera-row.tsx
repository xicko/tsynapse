import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Reveal, Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useNode } from '@/features/nodes/nodes-queries';

type CameraRowProps = { readonly deviceId: Device['id']; readonly isOurs: boolean };

export function CameraRow({ deviceId, isOurs }: CameraRowProps) {
  const isOffered = useNode(deviceId)?.capabilities.includes('camera') ?? false;
  return (
    <Reveal open={isOurs && isOffered}>
      <Row
        title={t`Camera`}
        icon="camera"
        onPress={() =>
          router.push({ pathname: '/devices/camera/[deviceId]', params: { deviceId } })
        }
      />
    </Reveal>
  );
}

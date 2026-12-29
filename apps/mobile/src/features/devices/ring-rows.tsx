import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';
import { Row, showToast } from '@tsynapse/ui';
import { useEffect, useState } from 'react';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';

const ringsFor = 120_000;

type Way = 'sound' | 'light';

function useRing({ id, displayName }: Pick<Device, 'id' | 'displayName'>) {
  const { api } = useHub();
  const [way, setWay] = useState<Way>();
  const params = { path: { deviceId: id } };

  useEffect(() => {
    if (!way) return undefined;
    const end = setTimeout(() => setWay(undefined), ringsFor);
    return () => clearTimeout(end);
  }, [way]);

  const start = useMutation({
    mutationFn: async (wanted: Way) => {
      await api.POST('/devices/{deviceId}/ring', {
        params,
        body: { silently: wanted === 'light' },
      });
    },
    onSuccess: (_, wanted) => setWay(wanted),
    onError: (failure) => {
      showToast({
        title: t`${displayName} was not asked`,
        message: failureMessage(failure),
        tone: 'error',
      });
    },
  });
  const stop = useMutation({
    mutationFn: async () => {
      await api.DELETE('/devices/{deviceId}/ring', { params });
    },
    onSuccess: () => setWay(undefined),
    onError: (failure) => {
      showToast({
        title: t`${displayName} was not stopped`,
        message: failureMessage(failure),
        tone: 'error',
      });
    },
  });
  return { way, start, stop };
}

export function RingRows({ device }: { readonly device: Device }) {
  const { way, start, stop } = useRing(device);
  const asked = start.isPending ? start.variables : undefined;
  const rings = way === 'sound';
  const blinks = way === 'light';
  const loudness = device.online
    ? t`At alarm volume, also when silent`
    : t`Offline now, so it may not ring`;
  return (
    <>
      <Row
        title={rings ? t`Stop ringing` : t`Ring to find it`}
        detail={rings ? t`It ends by itself after 2 minutes` : loudness}
        icon={rings ? 'quiet' : 'ring'}
        busy={asked === 'sound' || (rings && stop.isPending)}
        disabled={asked === 'light' || blinks}
        trailing={null}
        onPress={() => (rings ? stop.mutate() : start.mutate('sound'))}
      />
      <Row
        title={blinks ? t`Stop blinking` : t`Blink without a sound`}
        icon={blinks ? 'blinkStop' : 'blink'}
        busy={asked === 'light' || (blinks && stop.isPending)}
        disabled={asked === 'sound' || rings}
        trailing={null}
        onPress={() => (blinks ? stop.mutate() : start.mutate('light'))}
      />
    </>
  );
}

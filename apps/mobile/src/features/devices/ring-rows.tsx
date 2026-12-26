import type { Device } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';
import { BellOff, BellRing, Flashlight } from '@tamagui/lucide-icons';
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
        title: `${displayName} was not asked`,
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
        title: `${displayName} was not stopped`,
        message: failureMessage(failure),
        tone: 'error',
      });
    },
  });
  return { way, start, stop };
}

export function RingRows({ device }: { readonly device: Device }) {
  const { way, start, stop } = useRing(device);
  if (way) {
    return (
      <Row
        title={way === 'sound' ? 'Stop ringing' : 'Stop blinking'}
        detail="It ends by itself after 2 minutes"
        icon={BellOff}
        busy={stop.isPending}
        trailing={null}
        onPress={() => stop.mutate()}
      />
    );
  }
  const asked = start.isPending ? start.variables : undefined;
  return (
    <>
      <Row
        title="Ring to find it"
        detail="At alarm volume, also when it is silent"
        icon={BellRing}
        busy={asked === 'sound'}
        disabled={asked === 'light'}
        trailing={null}
        onPress={() => start.mutate('sound')}
      />
      <Row
        title="Blink without a sound"
        icon={Flashlight}
        busy={asked === 'light'}
        disabled={asked === 'sound'}
        trailing={null}
        onPress={() => start.mutate('light')}
      />
    </>
  );
}

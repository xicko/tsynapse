import { useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';
import { tsynapseNative, type CameraChoice, type CameraPhotos } from 'tsynapse-native';

import { PageIsShown } from '@/events/shown-age';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { openScreen } from '../open-screen';

const stateKey = ['camera'];

export function useCamera(camera: CameraPhotos) {
  const queryClient = useQueryClient();
  const { data: state } = useQuery({
    queryKey: stateKey,
    queryFn: () => camera.read(),
    networkMode: 'always',
    enabled: use(PageIsShown),
    staleTime: 0,
    refetchInterval: 5_000,
    refetchOnWindowFocus: 'always',
  });
  const onSettled = () => queryClient.invalidateQueries({ queryKey: stateKey });

  const askForAccess = async () => {
    const { canAskAgain } = await camera.askForAccess();
    const { access } = await camera.read();
    const { services } = tsynapseNative;
    if (access === 'none' && !canAskAgain && services) openScreen(services.openAppInfo);
    return access !== 'none';
  };

  const choosing = useSingleMutation({
    mutationKey: ['camera-choose'],
    mutationFn: async (choice: CameraChoice) => {
      if (state?.plan ?? (await askForAccess())) await camera.choose(choice);
    },
    onSettled,
  });
  const allowing = useSingleMutation({
    mutationKey: ['camera-access'],
    mutationFn: (_: undefined) => askForAccess(),
    onSettled,
  });
  const stopping = useSingleMutation({
    mutationKey: ['camera-off'],
    mutationFn: (_: undefined) => camera.turnOff(),
    onSettled,
  });
  return {
    state,
    choose: choosing.mutate,
    allowAll: () => allowing.mutate(undefined),
    stop: () => stopping.mutate(undefined),
    isPending: choosing.isPending || stopping.isPending,
  };
}

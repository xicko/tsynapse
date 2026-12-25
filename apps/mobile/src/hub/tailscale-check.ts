import expoTailscaleCheck, { type TailscaleStateType } from 'expo-tailscale-check';

export type TailscaleCheck = {
  readonly read: () => TailscaleStateType;
  readonly onChanged: (listener: () => void) => () => void;
};

export const tailscaleCheck: TailscaleCheck | null = {
  read: () => expoTailscaleCheck.getState(),
  onChanged: (listener) => {
    const subscription = expoTailscaleCheck.addListener('onStateChange', listener);
    return () => subscription.remove();
  },
};

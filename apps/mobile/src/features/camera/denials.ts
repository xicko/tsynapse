import { ApiError } from '@tsynapse/api';
import { create } from 'zustand';

const denied = 'urn:tsynapse:consents:denied';
const aMinute = 60_000;
const holdsFor = 10 * aMinute;

const useDenialStore = create<Readonly<Record<string, number>>>(() => ({}));
const keyOf = (deviceId: string, cameraId: string) => JSON.stringify([deviceId, cameraId]);

export const isDenied = (error: unknown): boolean =>
  error instanceof ApiError && error.problem?.type === denied;

export function keepDenial(deviceId: string, cameraId: string, askedAt: number): void {
  useDenialStore.setState({
    [keyOf(deviceId, cameraId)]: Math.ceil((askedAt + holdsFor) / aMinute) * aMinute,
  });
}

export function useDeniedUntil(
  deviceId: string,
  cameraId: string | undefined,
  now: number,
): number | undefined {
  const until = useDenialStore((all) => all[keyOf(deviceId, cameraId ?? '')]);
  return until !== undefined && until > now ? until : undefined;
}

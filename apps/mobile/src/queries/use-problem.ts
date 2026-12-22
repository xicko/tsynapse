import { failureMessage } from '@/hub/failure';
import { useOffline } from '@/hub/use-offline';

export function useProblem(error: unknown): string | undefined {
  const offline = useOffline();
  if (offline) return 'This device is offline.';
  return error ? failureMessage(error) : undefined;
}

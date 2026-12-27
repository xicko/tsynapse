import { t } from '@lingui/core/macro';
import { failureMessage, isUnreachable } from '@/hub/failure';
import { noAnswer } from '@/hub/hub-fetch';
import { useOffline } from '@/hub/use-offline';

export function useProblem(error: unknown): string | undefined {
  const offline = useOffline();
  if (offline) return t`This device is offline.`;
  if (isUnreachable(error)) return noAnswer;
  return error ? failureMessage(error) : undefined;
}

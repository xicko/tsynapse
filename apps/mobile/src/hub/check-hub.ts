import { ApiError, createApi } from '@tsynapse/api';
import { Platform } from 'react-native';

import { isUnreachable } from './failure';
import { hubFetch } from './hub-fetch';

const checkTimeout = 8_000;
const notAHub = 'Something answered, but it is not a tsynapse hub.';

function isSettings(value: unknown): boolean {
  return typeof value === 'object' && value !== null && 'alertsEnabled' in value;
}

function unreachableMessage(hubUrl: string): string {
  const message = 'The hub did not answer. Check the address and your tailnet connection.';
  if (Platform.OS !== 'web' || window.location.origin === hubUrl) return message;
  return `${message} A hub on another address must list ${window.location.origin} in TSYN_ALLOWED_ORIGINS.`;
}

function refusal({ status, problem, message }: ApiError): string {
  if (status >= 500) return `The hub has a problem: ${message}.`;
  if (!problem || status === 404) return notAHub;
  if (status === 421) return 'The hub does not answer to this name. Use its Tailscale name.';
  if (status === 401 || status === 403) return `The hub refused this device: ${message}.`;
  return `The hub refused the request: ${message}.`;
}

export async function findHubProblem(
  hubUrl: string,
  signal: AbortSignal,
): Promise<string | undefined> {
  const api = createApi({ hubUrl, fetch: hubFetch });
  const controller = new AbortController();
  const abort = () => controller.abort();
  signal.addEventListener('abort', abort);
  const timer = setTimeout(abort, checkTimeout);
  try {
    const { data } = await api.GET('/settings', { signal: controller.signal });
    return isSettings(data) ? undefined : notAHub;
  } catch (error) {
    if (signal.aborted) throw error;
    if (error instanceof ApiError) return refusal(error);
    return isUnreachable(error) ? unreachableMessage(hubUrl) : notAHub;
  } finally {
    clearTimeout(timer);
    signal.removeEventListener('abort', abort);
  }
}

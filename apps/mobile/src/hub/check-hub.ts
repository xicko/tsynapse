import { t } from '@lingui/core/macro';
import { ApiError, createApi } from '@tsynapse/api';
import { Platform } from 'react-native';

import { chosenLanguage } from '@/language/language';

import { isUnreachable, refusedLogin } from './failure';
import { hubFetchWithin } from './hub-fetch';

const checkLimit = 8_000;
const notAHub = t`Something answered, but it is not a tsynapse hub.`;

function isSettings(value: unknown): boolean {
  return typeof value === 'object' && value !== null && 'alertsEnabled' in value;
}

function unreachableMessage(hubUrl: string): string {
  if (Platform.OS !== 'web' || window.location.origin === hubUrl) {
    return t`The hub did not answer. Check the address and your tailnet connection.`;
  }
  return t`The hub did not answer. Check the address and your tailnet connection. Or open ${hubUrl} in a browser.`;
}

function refusal({ status, problem, message }: ApiError): string {
  if (status >= 500) return t`The hub has a problem: ${message}.`;
  if (!problem || status === 404) return notAHub;
  if (status === 421) return t`The hub does not answer to this name. Use its Tailscale name.`;
  if (status === 401 || status === 403) return t`The hub refused this device: ${message}.`;
  return t`The hub refused the request: ${message}.`;
}

const apiOf = (hubUrl: string) =>
  createApi({ hubUrl, fetch: hubFetchWithin(checkLimit), language: chosenLanguage });

function problemOf(error: unknown, hubUrl: string, signal: AbortSignal): string {
  if (signal.aborted) throw error;
  if (error instanceof ApiError) return refusedLogin(error) ?? refusal(error);
  return isUnreachable(error) ? unreachableMessage(hubUrl) : notAHub;
}

export async function findHubProblem(
  hubUrl: string,
  signal: AbortSignal,
): Promise<string | undefined> {
  try {
    const { data } = await apiOf(hubUrl).GET('/settings', { signal });
    return isSettings(data) ? undefined : notAHub;
  } catch (error) {
    return problemOf(error, hubUrl, signal);
  }
}

type Found =
  | { readonly hubId: string | undefined; readonly problem?: undefined }
  | { readonly problem: string };

export async function findHub(hubUrl: string, signal: AbortSignal): Promise<Found> {
  const problem = await findHubProblem(hubUrl, signal);
  if (problem !== undefined) return { problem };
  try {
    const { data } = await apiOf(hubUrl).GET('/me', { signal });
    return { hubId: data?.hubId };
  } catch (error) {
    return { problem: problemOf(error, hubUrl, signal) };
  }
}

import { useMemo } from 'react';
import { useMMKVString } from 'react-native-mmkv';

import { storage, storageKeys } from '@/storage/storage';

import { isLoopback, parseHubAddress } from './address';

const tailnetHost =
  /^(100\.(6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d+\.\d+|\[fd7a:115c:a1e0:[\da-f:]+\])$/;

export type Route = {
  readonly hubId: string;
  readonly others: readonly string[];
  readonly present: string;
};

function isPlainHttp(address: string): boolean {
  return new URL(address).protocol === 'http:';
}

export function othersFor(hubUrl: string, named: readonly unknown[]): readonly string[] {
  if (!isPlainHttp(hubUrl) || isLoopback(hubUrl)) return [];
  const addresses = named.flatMap((address) => {
    const { url } = parseHubAddress(typeof address === 'string' ? address : '');
    const isInTailnet = url && isPlainHttp(url) && tailnetHost.test(new URL(url).hostname);
    return isInTailnet && url !== hubUrl ? [url] : [];
  });
  return [...new Set(addresses)];
}

function routeIn(text: string | undefined, hubUrl: string): Route | undefined {
  try {
    const kept = JSON.parse(text ?? '') as Partial<Record<string, unknown>>;
    if (kept.hubUrl !== hubUrl || typeof kept.hubId !== 'string') return undefined;
    const others = othersFor(hubUrl, Array.isArray(kept.others) ? kept.others : []);
    const present = others.find((address) => address === kept.present) ?? hubUrl;
    return { hubId: kept.hubId, others, present };
  } catch {
    return undefined;
  }
}

export function savedRoute(hubUrl: string): Route | undefined {
  return routeIn(storage.getString(storageKeys.hubRoute), hubUrl);
}

export function useOtherAddresses(hubUrl: string | null): readonly string[] {
  const [text] = useMMKVString(storageKeys.hubRoute, storage);
  return useMemo(
    () => (hubUrl === null ? [] : (routeIn(text, hubUrl)?.others ?? [])),
    [text, hubUrl],
  );
}

export function saveRoute(hubUrl: string, route: Route): void {
  storage.set(storageKeys.hubRoute, JSON.stringify({ hubUrl, ...route }));
}

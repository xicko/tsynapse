import { useEffect, useId, useSyncExternalStore } from 'react';

type ToastTone = 'info' | 'error';

export type ToastRequest = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: ToastTone;
  readonly action?: { readonly label: string; readonly onPress: () => void };
};

export type ShownToast = ToastRequest & { readonly id: number; readonly moved: boolean };

export const timeToAct = 5_000;
const shownFor = { info: 2_500, error: 6_000 } as const;

const listeners = new Set<() => void>();
let hosts: readonly string[] = [];
let current: ShownToast | undefined;
let shownSoFar = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

function change(next: ShownToast | undefined): void {
  current = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function hideToast(): void {
  clearTimeout(timer);
  change(undefined);
}

function moveTo(next: readonly string[]): void {
  hosts = next;
  if (hosts.length === 0) hideToast();
  else change(current && { ...current, moved: true });
}

export function showToast(request: ToastRequest): () => void {
  clearTimeout(timer);
  timer = setTimeout(hideToast, request.action ? timeToAct : shownFor[request.tone ?? 'info']);
  shownSoFar += 1;
  const id = shownSoFar;
  change({ ...request, id, moved: false });
  return () => {
    if (current?.id === id) hideToast();
  };
}

export function useToastOnTop(): ShownToast | undefined {
  const host = useId();
  useEffect(() => {
    moveTo([...hosts, host]);
    return () => moveTo(hosts.filter((other) => other !== host));
  }, [host]);
  return useSyncExternalStore(
    subscribe,
    () => (hosts.at(-1) === host ? current : undefined),
    () => undefined,
  );
}

import type { X } from '@tamagui/lucide-icons';
import { useSyncExternalStore } from 'react';

export type MenuItem = {
  readonly name: string;
  readonly label: string;
  readonly detail?: string | undefined;
  readonly icon?: typeof X;
  readonly danger?: boolean;
  readonly blocked?: string | undefined;
  readonly chosen?: boolean;
  readonly part?: string | undefined;
  readonly ways?: readonly (readonly string[])[];
  readonly run: () => void;
};

export type MenuPlace = { readonly atEnd?: boolean };

export type OpenedMenu = {
  readonly title: string;
  readonly items: readonly MenuItem[];
  readonly x: number;
  readonly y: number;
  readonly above?: boolean;
  readonly endsAt?: boolean;
  readonly leave: () => void;
};

const listeners = new Set<() => void>();
let current: OpenedMenu | undefined;

function change(next: OpenedMenu | undefined): void {
  current = next;
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export const openMenu = (menu: OpenedMenu): void => change(menu);
export const closeMenu = (): void => change(undefined);

export function useOpenedMenu(): OpenedMenu | undefined {
  return useSyncExternalStore(
    subscribe,
    () => current,
    () => undefined,
  );
}

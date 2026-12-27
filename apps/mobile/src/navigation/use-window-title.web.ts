import { useIsFocused } from 'expo-router';
import { useEffect } from 'react';

type Named = { readonly title: string; readonly isInside: boolean };

const shown: Named[] = [];
let isDue = false;

function tell() {
  isDue = false;
  const named = shown.findLast(({ isInside }) => isInside) ?? shown.at(-1);
  if (named) document.title = `${named.title} · tsynapse`;
}

function tellOnce() {
  if (!isDue) queueMicrotask(tell);
  isDue = true;
}

function useShown(title: string | undefined, isShown: boolean, isInside: boolean) {
  useEffect(() => {
    if (!isShown || !title) return undefined;
    const named = { title, isInside };
    shown.push(named);
    tellOnce();
    return () => {
      shown.splice(shown.indexOf(named), 1);
      tellOnce();
    };
  }, [title, isShown, isInside]);
}

export function useWindowTitle(title: string | undefined, isShown: boolean) {
  useShown(title, isShown, false);
}

export function useTitleInPage(title: string | undefined) {
  useShown(title, useIsFocused(), true);
}

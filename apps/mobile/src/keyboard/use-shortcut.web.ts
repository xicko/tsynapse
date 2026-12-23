import { useEffect } from 'react';

const onApple = () => /mac|iphone|ipad/i.test(navigator.userAgent);

const inTerminal = (target: EventTarget | null) =>
  target instanceof Element && target.closest('.xterm') !== null;

function isShortcut(event: KeyboardEvent): boolean {
  const { key, metaKey, ctrlKey, altKey, shiftKey, target } = event;
  if (altKey || shiftKey || key.toLowerCase() !== 'b') return false;
  if (onApple()) return metaKey && !ctrlKey;
  return ctrlKey && !metaKey && !inTerminal(target);
}

export function useSidebarShortcut(toggle: () => void, enabled: boolean): string | undefined {
  useEffect(() => {
    if (!enabled) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isShortcut(event)) return;
      event.preventDefault();
      if (!event.repeat) toggle();
    };
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [toggle, enabled]);

  return onApple() ? '⌘B' : 'Ctrl+B';
}

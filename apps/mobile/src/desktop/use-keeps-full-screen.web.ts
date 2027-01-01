import { useEffect } from 'react';

const handled = (event: Event) => event.preventDefault();

function keepFullScreen(event: KeyboardEvent): void {
  if (event.key !== 'Escape' || event.isComposing) return;
  const stop = event.stopPropagation.bind(event);
  event.stopPropagation = () => {
    handled(event);
    stop();
  };
  window.addEventListener('keydown', handled, { once: true });
  setTimeout(() => window.removeEventListener('keydown', handled));
}

export function useKeepsFullScreen(enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return undefined;
    window.addEventListener('keydown', keepFullScreen, { capture: true });
    return () => window.removeEventListener('keydown', keepFullScreen, { capture: true });
  }, [enabled]);
}

const isCalm = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

export function fadeOver(change: () => void) {
  if (!('startViewTransition' in document) || isCalm()) change();
  else document.startViewTransition(change);
}

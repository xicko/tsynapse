import { rememberNeighbor } from './list-keys';
import { showNothing } from './shown-item';

export function leaveShown(): () => void {
  const showNext = rememberNeighbor();
  return () => {
    if (!showNext()) showNothing();
  };
}

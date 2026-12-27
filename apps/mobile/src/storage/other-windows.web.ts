import { storageId } from './storage';

const ours = `${storageId}\\`;

export function whenChangedElsewhere(heard: (key: string) => void): void {
  window.addEventListener('storage', ({ key }) => {
    if (key?.startsWith(ours)) heard(key.slice(ours.length));
  });
}

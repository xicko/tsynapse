import { openAddress } from '@/features/notes/open-address';

export type NewTab = {
  readonly show: (address: string) => Promise<void>;
  readonly close: () => void;
};

export function newTab(): NewTab {
  return { show: openAddress, close: () => undefined };
}

import { showFailure } from '@/hub/show-failure';

import { useSheetOpen } from './use-sheet-open';

export function useLateFailure(title: string): (error: unknown) => void {
  const open = useSheetOpen();
  return (error) => {
    if (!open.current) showFailure(title, error);
  };
}

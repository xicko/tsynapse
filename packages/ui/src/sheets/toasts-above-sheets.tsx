import { TrueSheetOverlay } from '@lodev09/react-native-true-sheet';

import { ToastHost } from '../toast/toast';
import { useShownSheets } from './shown-sheets';

export function ToastsAboveSheets() {
  const isBelowSheet = useShownSheets().some(({ isClosing }) => !isClosing);
  return (
    <TrueSheetOverlay>
      <ToastHost coversButtons={isBelowSheet} />
    </TrueSheetOverlay>
  );
}

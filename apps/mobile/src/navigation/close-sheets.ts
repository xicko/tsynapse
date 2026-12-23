import { getSheetStack, SheetManager } from 'react-native-actions-sheet';

const longestClose = 1_000;

export async function closeSheets(): Promise<void> {
  const open = getSheetStack().map(({ id }) => SheetManager.hide(id));
  if (open.length === 0) return;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const longEnough = new Promise((resolve) => {
    timer = setTimeout(resolve, longestClose);
  });
  await Promise.race([Promise.all(open), longEnough]);
  clearTimeout(timer);
}

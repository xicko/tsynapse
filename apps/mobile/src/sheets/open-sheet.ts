import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { getSheetStack, SheetManager, type Sheets } from '@tsynapse/ui/sheets';

import { closeSheets } from '@/navigation/close-sheets';
import { tellMissing } from '@/page/tell-missing';

const noticed = 400;
let latest = 0;

async function isHere(coming: Promise<unknown>): Promise<boolean> {
  latest += 1;
  const own = latest;
  const { pathname } = window.location;
  const isWanted = () => own === latest && pathname === window.location.pathname;
  let done: () => void = () => undefined;
  const timer = setTimeout(() => {
    if (isWanted()) done = showToast({ title: t`Loading…`, tone: 'info' });
  }, noticed);
  try {
    await coming;
    return isWanted();
  } catch {
    if (isWanted()) void tellMissing();
    return false;
  } finally {
    clearTimeout(timer);
    done();
  }
}

export async function openSheet<Id extends keyof Sheets>(
  id: Id,
  payload?: Sheets[Id]['payload'],
): Promise<Sheets[Id]['returnValue']> {
  const coming = SheetManager.bring(id);
  if (coming && !(await isHere(coming))) return undefined;
  if (getSheetStack().length > 0) await closeSheets();
  return SheetManager.show(id, payload === undefined ? {} : { payload });
}

import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import type { DesktopShell, Errand } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';
import { screenFor } from '@/features/services/opened-message';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

import { useActionEntries, usePageEntries } from './page-entries';
import { usePaletteStore } from './palette-store';

function report() {
  showToast({
    title: 'Desktop app',
    message: 'The menu does not reach this window. Open the app again.',
    tone: 'error',
  });
}

function TakeErrands({ shell }: { readonly shell: DesktopShell }) {
  const pages = usePageEntries();
  const actions = useActionEntries();
  const run = useEffectEvent(async (errand: Errand) => {
    const { show, hide } = usePaletteStore.getState();
    if (typeof errand !== 'string') {
      const screen = screenFor(errand);
      if (!screen) return;
      hide();
      await closeSheets();
      openPage(screen);
      return;
    }
    if (errand === 'search') {
      show();
      return;
    }
    const entry = [...pages, ...actions].find((known) => known.id === errand);
    if (!entry) return;
    hide();
    if (!entry.staysHere) await closeSheets();
    entry.run();
  });

  useEffect(() => {
    shell.listen((errand) => void run(errand)).catch(report);
  }, [shell]);

  return null;
}

export function Errands() {
  const shell = findShell();
  return shell ? <TakeErrands shell={shell} /> : null;
}

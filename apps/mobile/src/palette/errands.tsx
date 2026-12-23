import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';
import { closeSheets } from '@/navigation/close-sheets';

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
  const run = useEffectEvent(async (id: string) => {
    const { show, hide } = usePaletteStore.getState();
    if (id === 'search') {
      show();
      return;
    }
    const entry = [...pages, ...actions].find((known) => known.id === id);
    if (!entry) return;
    hide();
    if (!entry.staysHere) await closeSheets();
    entry.run();
  });

  useEffect(() => {
    shell.listen((id) => void run(id)).catch(report);
  }, [shell]);

  return null;
}

export function Errands() {
  const shell = findShell();
  return shell ? <TakeErrands shell={shell} /> : null;
}

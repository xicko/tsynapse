import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import type { DesktopShell, Errand } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';
import { offerFilesToSend } from '@/features/files/offer-files-to-send';
import { screenFor } from '@/features/services/opened-message';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

import { useActionEntries, usePageEntries } from './page-entries';
import { usePaletteStore } from './palette-store';

const filesToSend = 'files to send';

const moved: Readonly<Record<string, string>> = { 'page nodes': 'page devices' };

function report() {
  showToast({
    title: t`Desktop app`,
    message: t`The menu does not reach this window. Open the app again.`,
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
    if (errand === filesToSend) {
      hide();
      await offerFilesToSend(shell);
      return;
    }
    if (errand === 'search') {
      show();
      return;
    }
    if (errand === 'back') {
      hide();
      await closeSheets();
      window.history.back();
      return;
    }
    const wanted = moved[errand] ?? errand;
    const entry = [...pages, ...actions].find((known) => known.id === wanted);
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

import { showToast } from '@tsynapse/ui';
import { useEffect } from 'react';

import { useHubStore } from '@/hub/hub-store';
import { useThemeStore } from '@/theme/theme-store';

import type { DesktopShell } from './desktop-shell';
import { useDesktopStore } from './desktop-store';
import { findShell } from './shell';
import { useKeepUnfinishedWork } from './unfinished-work';

function report(error: unknown) {
  const message = error instanceof Error ? error.message : 'Try to open the app again.';
  showToast({ title: 'Desktop app', message, tone: 'error' });
}

function ShellLink({ shell }: { readonly shell: DesktopShell }) {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const theme = useThemeStore((state) => state.choice);
  useKeepUnfinishedWork();

  useEffect(() => {
    shell.watch((state) => useDesktopStore.setState({ state })).catch(report);
  }, [shell]);

  useEffect(() => {
    shell.setHub(hubUrl).catch(report);
  }, [shell, hubUrl]);

  useEffect(() => {
    shell.setTheme(theme).catch(report);
  }, [shell, theme]);

  return null;
}

export function DesktopLink() {
  const shell = findShell();
  return shell ? <ShellLink shell={shell} /> : null;
}

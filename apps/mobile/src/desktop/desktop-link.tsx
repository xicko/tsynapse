import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';

import { useHubStore } from '@/hub/hub-store';
import { useOtherAddresses } from '@/hub/saved-route';
import { chosenLanguage } from '@/language/language';
import { isOwnWindow } from '@/navigation/own-window';
import { useThemeStore } from '@/theme/theme-store';

import type { DesktopShell } from './desktop-shell';
import { useDesktopStore } from './desktop-store';
import { findShell } from './shell';
import { holdsUnsentWork, useKeepUnfinishedWork, useTellLostWork } from './unfinished-work';

export const panelPath = '/panel';

function report(error: unknown) {
  const message = error instanceof Error ? error.message : t`Try to open the app again.`;
  showToast({ title: t`Desktop app`, message, tone: 'error' });
}

type LinkProps = { readonly shell: DesktopShell };

function WatchState({ shell }: LinkProps) {
  useEffect(() => {
    shell.watch((state) => useDesktopStore.setState({ state })).catch(report);
  }, [shell]);

  return null;
}

function TellHub({ shell }: LinkProps) {
  const hubUrl = useHubStore((state) => state.hubUrl);
  const others = useOtherAddresses(hubUrl);
  useKeepUnfinishedWork();

  useEffect(() => {
    shell.setHub(hubUrl, others).catch(report);
  }, [shell, hubUrl, others]);

  return null;
}

function KeepUnsentWork() {
  useKeepUnfinishedWork(holdsUnsentWork);
  return null;
}

function TellLostWork() {
  useTellLostWork();
  return null;
}

function TellLook({ shell }: LinkProps) {
  const theme = useThemeStore((state) => state.choice);
  const color = useThemeStore((state) => state.color);
  const known = useDesktopStore(({ state }) => state?.language);

  useEffect(() => {
    shell.setTheme(theme).catch(report);
  }, [shell, theme]);

  useEffect(() => {
    shell.setColor(color).catch(report);
  }, [shell, color]);

  useEffect(() => {
    const language = chosenLanguage();
    if (known && known !== language) shell.setLanguage(language).catch(report);
  }, [shell, known]);

  return null;
}

function FollowTheme() {
  const theme = useDesktopStore(({ state }) => state?.theme);
  const color = useDesktopStore(({ state }) => state?.color);
  useEffect(() => {
    if (theme) useThemeStore.getState().choose(theme);
  }, [theme]);
  useEffect(() => {
    if (color) useThemeStore.getState().chooseColor(color);
  }, [color]);

  return null;
}

export function DesktopLink() {
  const shell = findShell();
  const inPanel = usePathname() === panelPath;
  if (!shell) return null;
  return (
    <>
      <WatchState shell={shell} />
      {inPanel ? (
        <FollowTheme />
      ) : (
        <>
          {isOwnWindow() ? <KeepUnsentWork /> : <TellHub shell={shell} />}
          <TellLostWork />
          <TellLook shell={shell} />
        </>
      )}
    </>
  );
}

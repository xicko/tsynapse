import { t } from '@lingui/core/macro';
import { Settings } from '@tamagui/lucide-icons';
import { router, type Href } from 'expo-router';

import { tabs, type TabName } from './tabs';

export const settingsPage = { name: 'settings', title: t`Settings`, icon: Settings } as const;
export const ownPages = [settingsPage] as const;

export type PageName = (typeof ownPages)[number]['name'];
export type PlaceName = TabName | PageName;

const parts: Readonly<Record<string, PlaceName>> = {
  find: 'storage',
  folders: 'storage',
  hub: 'settings',
  jobs: 'crons',
  rules: 'crons',
  services: 'settings',
  shell: 'devices',
};

const isTab = (name: string): name is TabName => tabs.some((tab) => tab.name === name);
const isOwnPage = (name: string) => ownPages.some((page) => page.name === name);

export function placeOf(pathname: string): PlaceName | undefined {
  const [, first = ''] = pathname.split('/');
  const page = ownPages.find(({ name }) => name === first)?.name;
  return parts[first] ?? page ?? (isTab(first) ? first : undefined);
}

export function openOnTab(href: Href): void {
  if (router.canDismiss()) router.dismissAll();
  router.navigate(href);
}

export function openPage(href: Href): void {
  const pathname = typeof href === 'string' ? href : href.pathname;
  if (tabs.some(({ name }) => pathname === `/${name}`)) openOnTab(href);
  else router.navigate(href);
}

export function goTo(name: PlaceName, pathname: string): void {
  const href = `/${name}` as const;
  const current = pathname.slice(1);
  if (current === name) return;
  if (isTab(name)) {
    if (isTab(current)) router.navigate(href);
    else router.dismissTo(href);
  } else if (isOwnPage(current)) {
    router.replace(href);
  } else {
    router.push(href);
  }
}

import { Bot, Moon, PanelLeftClose, Plus, Sun, Upload } from '@tamagui/lucide-icons';
import { router, usePathname } from 'expo-router';
import { SheetManager } from 'react-native-actions-sheet';

import { startHref } from '@/features/agents/agent-routes';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { shortcutLabel } from '@/keyboard/use-shortcut';
import { useLayoutStore, useSidebar } from '@/navigation/layout-store';
import { goTo, ownPages } from '@/navigation/places';
import { tabs } from '@/navigation/tabs';
import { useThemeStore } from '@/theme/theme-store';

import type { Entry } from './entry';

export function usePageEntries(): readonly Entry[] {
  const pathname = usePathname();
  return [...tabs, ...ownPages].map(({ name, title, icon }) => ({
    id: `page ${name}`,
    kind: 'Page',
    label: title,
    words: name,
    icon,
    run: () => goTo(name, pathname),
  }));
}

export function useActionEntries(): readonly Entry[] {
  const pathname = usePathname();
  const { theme, toggleTheme } = useThemeStore();
  const { canOpen, open } = useSidebar();
  const toggleSidebar = useLayoutStore((state) => state.toggleSidebar);
  const otherTheme = theme === 'dark' ? 'light' : 'dark';
  const actions: Entry[] = [
    {
      id: 'start agent',
      kind: 'Action',
      label: 'Start an agent',
      words: 'new claude codex session',
      icon: Bot,
      run: () => router.push(startHref()),
    },
    {
      id: 'upload',
      kind: 'Action',
      label: 'Upload files',
      words: 'send new',
      icon: Upload,
      run: () => {
        goTo('storage', pathname);
        openUploadSheet();
      },
    },
    {
      id: 'new job',
      kind: 'Action',
      label: 'New job',
      words: 'schedule reminder add cron',
      icon: Plus,
      run: () => {
        goTo('crons', pathname);
        void SheetManager.show('job-sheet');
      },
    },
    {
      id: 'theme',
      kind: 'Action',
      label: `Use the ${otherTheme} theme`,
      words: 'mode colors appearance',
      icon: otherTheme === 'dark' ? Moon : Sun,
      staysHere: true,
      run: toggleTheme,
    },
  ];
  if (!canOpen) return actions;
  const sidebar: Entry = {
    id: 'sidebar',
    kind: 'Action',
    label: open ? 'Collapse the sidebar' : 'Show names in the sidebar',
    words: 'toggle menu',
    keys: shortcutLabel('b'),
    icon: PanelLeftClose,
    staysHere: true,
    run: toggleSidebar,
  };
  return [...actions, sidebar];
}

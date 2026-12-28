import { t } from '@lingui/core/macro';
import {
  Bot,
  FileSearch,
  FolderSync,
  GitBranch,
  Keyboard,
  ListTodo,
  MessageCircleQuestion,
  MonitorUp,
  Moon,
  PanelLeftClose,
  Plus,
  Settings,
  Shapes,
  Smartphone,
  SquareTerminal,
  Sun,
  SunMoon,
  Upload,
  Workflow,
} from '@tamagui/lucide-icons';
import { pictures } from '@tsynapse/ui';
import { router, usePathname } from 'expo-router';

import { addToDraft } from '@/drafts/use-draft';
import { libraryPlace, partOfAgents, reviewPlace, startHref } from '@/features/agents/agent-routes';
import { openAskBox, questionDraft } from '@/features/agents/questions/ask-box-store';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { openFileSearch } from '@/features/files/search/open-search';
import { openFolders } from '@/features/folders/open-folders';
import { thisDevice } from '@/features/settings/this-device/this-device';
import { useNextTerminal } from '@/features/terminals/use-next-terminal';
import { useOneKeyStore } from '@/keyboard/one-key-store';
import { hasPageKeys, pageKeyLabel } from '@/keyboard/page-keys';
import { shortcutLabel } from '@/keyboard/use-shortcut';
import { useLayoutStore, useSidebar } from '@/navigation/layout-store';
import { goTo, openOnTab, ownPages, type PlaceName } from '@/navigation/places';
import { tabs } from '@/navigation/tabs';
import { openSheet } from '@/sheets/open-sheet';
import { type ThemeChoice, themeChoices, useThemeStore } from '@/theme/theme-store';

import type { Entry } from './entry';
import { sizeEntries } from './size-entries';
import {
  wordsOfAbout,
  wordsOfAgents,
  wordsOfAgentSettings,
  wordsOfCopied,
  wordsOfHub,
  wordsOfMessages,
  wordsOfSecurity,
  wordsOfThisDevice,
} from './words-of-settings';

const searchedAs: Partial<Record<PlaceName, string>> = {
  agents: wordsOfAgents,
  copied: `copied ${wordsOfCopied}`,
  devices: 'devices computers',
};

export function usePageEntries(): readonly Entry[] {
  const pathname = usePathname();
  const places = [...tabs, ...ownPages].map(({ name, title, icon }): Entry => ({
    id: `page ${name}`,
    kind: 'Page',
    label: title,
    words: searchedAs[name] ?? name,
    keys: pageKeyLabel(name),
    icon,
    run: () => goTo(name, pathname),
  }));
  return [
    ...places,
    {
      id: 'page shell',
      kind: 'Page',
      label: t`Phone control`,
      words: 'shell adb android',
      icon: Smartphone,
      run: () => router.navigate('/shell'),
    },
  ];
}

const themeIcons = { system: SunMoon, light: Sun, dark: Moon } as const;

const themeLabels: Readonly<Record<ThemeChoice, string>> = {
  system: t`Use the theme of the system`,
  light: t`Use the light theme`,
  dark: t`Use the dark theme`,
};

export function askEntry(words: string, hubUrl: string): Entry {
  return {
    id: 'ask',
    kind: 'Action',
    label: words ? t`Ask “${words}”` : t`Ask anything`,
    detail: words ? t`You see who answers before it is sent` : undefined,
    words: 'question claude codex',
    icon: MessageCircleQuestion,
    run: () => {
      if (words) addToDraft(hubUrl, questionDraft, words);
      openAskBox();
    },
  };
}

export function searchEntry(words: string): Entry {
  return {
    id: 'search computers',
    kind: 'Action',
    label: words ? t`Search “${words}” on all computers` : t`Search files on all computers`,
    icon: FileSearch,
    run: () => openFileSearch(words),
  };
}

export function useActionEntries(): readonly Entry[] {
  const pathname = usePathname();
  const choice = useThemeStore((state) => state.choice);
  const choose = useThemeStore((state) => state.choose);
  const { canOpen, open } = useSidebar();
  const toggleSidebar = useLayoutStore((state) => state.toggleSidebar);
  const openTerminal = useNextTerminal();
  const withOneKey = useOneKeyStore((state) => state.isOn);
  const actions: Entry[] = [
    {
      id: 'start agent',
      kind: 'Action',
      label: t`Start an agent`,
      words: 'new claude codex session',
      icon: Bot,
      run: () => router.push(startHref()),
    },
    {
      id: 'agent settings',
      kind: 'Action',
      label: t`Settings for agents`,
      words: wordsOfAgentSettings,
      icon: Settings,
      run: () => router.push('/settings/agents'),
    },
    {
      id: 'this device',
      kind: 'Action',
      label: thisDevice().title,
      words: wordsOfThisDevice,
      icon: pictures[thisDevice().icon],
      run: () => router.push('/settings/this-device'),
    },
    {
      id: 'about',
      kind: 'Action',
      label: t`About`,
      words: wordsOfAbout,
      icon: pictures.version,
      run: () => router.push('/settings/about'),
    },
    {
      id: 'message settings',
      kind: 'Action',
      label: t`Messages`,
      words: wordsOfMessages,
      icon: pictures.notifications,
      run: () => router.push('/settings/messages'),
    },
    {
      id: 'hub',
      kind: 'Action',
      label: t`Hub`,
      words: wordsOfHub,
      icon: pictures.hub,
      run: () => router.push('/hub'),
    },
    {
      id: 'security',
      kind: 'Action',
      label: t`Security`,
      words: wordsOfSecurity,
      icon: pictures.security,
      run: () => router.push('/settings/security'),
    },
    {
      id: 'new terminal',
      kind: 'Action',
      label: t`New terminal`,
      detail: t`On the computer that had the last one`,
      words: 'open shell console',
      keys: hasPageKeys() ? shortcutLabel('t') : undefined,
      icon: SquareTerminal,
      run: () => void openTerminal(),
    },
    {
      id: 'left for you',
      kind: 'Action',
      label: t`Show what is left for you`,
      words: 'todo questions answer try open agents',
      icon: ListTodo,
      run: () => openOnTab(partOfAgents('left')),
    },
    {
      id: 'to review',
      kind: 'Action',
      label: t`Show what is to review`,
      words: 'artifacts pages documents markdown html pictures files not opened agents',
      icon: Shapes,
      run: () => openOnTab(reviewPlace),
    },
    {
      id: 'library',
      kind: 'Action',
      label: t`Show everything that agents made`,
      words: 'library artifacts pages documents markdown html pictures files star favorites',
      icon: Shapes,
      run: () => openOnTab(libraryPlace),
    },
    {
      id: 'not pushed',
      kind: 'Action',
      label: t`Show code that was never pushed`,
      words: 'git commit uncommitted branch lost only here unfinished',
      icon: GitBranch,
      run: () => openOnTab(partOfAgents('unpushed')),
    },
    {
      id: 'add computer',
      kind: 'Action',
      label: t`Add a computer`,
      words: 'new connect install command',
      icon: MonitorUp,
      run: () => void openSheet('add-computer-sheet'),
    },
    {
      id: 'upload',
      kind: 'Action',
      label: t`Upload files`,
      words: 'send new',
      icon: Upload,
      run: () => {
        goTo('storage', pathname);
        openUploadSheet();
      },
    },
    {
      id: 'folders',
      kind: 'Action',
      label: t`Synced folders`,
      words: 'sync syncthing equal same keep computers',
      icon: FolderSync,
      run: openFolders,
    },
    {
      id: 'components',
      kind: 'Action',
      label: t`Components`,
      words: 'gallery design buttons theme break ui',
      icon: Shapes,
      run: () => router.push('/settings/components'),
    },
    {
      id: 'new job',
      kind: 'Action',
      label: t`New job`,
      words: 'schedule reminder add cron',
      icon: Plus,
      run: () => {
        goTo('crons', pathname);
        void openSheet('job-sheet');
      },
    },
    {
      id: 'new rule',
      kind: 'Action',
      label: t`New rule`,
      words: 'when then automation automatic trigger event home',
      icon: Workflow,
      run: () => {
        goTo('crons', pathname);
        void openSheet('rule-sheet');
      },
    },
    ...(shortcutLabel('k')
      ? [
          {
            id: 'shortcuts',
            kind: 'Action' as const,
            label: t`Keyboard shortcuts`,
            words: 'keys help list',
            keys: withOneKey ? '?' : undefined,
            icon: Keyboard,
            run: () => void openSheet('shortcuts-sheet'),
          },
        ]
      : []),
    ...themeChoices
      .filter((other) => other !== choice)
      .map((other): Entry => ({
        id: `theme ${other}`,
        kind: 'Action',
        label: themeLabels[other],
        words: 'mode colors appearance',
        icon: themeIcons[other],
        staysHere: true,
        run: () => choose(other),
      })),
    ...sizeEntries(),
  ];
  if (!canOpen) return actions;
  const sidebar: Entry = {
    id: 'sidebar',
    kind: 'Action',
    label: open ? t`Collapse the sidebar` : t`Show names in the sidebar`,
    words: 'toggle menu',
    keys: shortcutLabel('b'),
    icon: PanelLeftClose,
    staysHere: true,
    run: toggleSidebar,
  };
  return [...actions, sidebar];
}

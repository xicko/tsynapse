import { RovingFocusGroup } from '@tamagui/roving-focus';
import { createContext, use, type ReactElement } from 'react';
import { Platform } from 'react-native';

export const InToolbar = createContext(false);

type ToolbarStopProps = { readonly reachable: boolean; readonly children: ReactElement };

export function ToolbarStop({ reachable, children }: ToolbarStopProps) {
  const isInToolbar = use(InToolbar);
  if (!isInToolbar || Platform.OS !== 'web') return children;
  const stop = { asChild: 'except-style', focusable: reachable } as const;
  return <RovingFocusGroup.Item {...stop}>{children}</RovingFocusGroup.Item>;
}

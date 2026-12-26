import { View, YStack } from 'tamagui';

import { useRemoveOnLeaving } from '@/changes/removals';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useSettings } from '@/features/settings/settings-queries';
import { HubSessionProvider } from '@/hub/hub-session';

import { PanelList } from './panel-list.web';
import { PanelNotice } from './panel-notice';
import { usePanelLeaves } from './use-panel-leaves.web';

const unready = {
  old: {
    title: 'The hub needs an update',
    message: 'It runs an older version of tsynapse, which cannot share a clipboard.',
    errand: 'page settings',
  },
  off: {
    title: 'One clipboard for your devices',
    message: 'What you copy on one device is here on all of them. It is off until you turn it on.',
    errand: 'page copied',
  },
} as const;

function PanelOfHub() {
  const shell = findShell();
  const state = useDesktopStore((store) => store.state);
  const { query, settings } = useSettings();
  useRemoveOnLeaving();
  if (!shell || !state) return null;
  if (!settings) {
    return query.error ? (
      <PanelNotice
        title="No connection to the hub"
        message="What you copied shows here again when it answers."
      />
    ) : null;
  }
  const reason = settings.clipboardShared === undefined ? 'old' : 'off';
  if (settings.clipboardShared) return <PanelList shell={shell} state={state} />;
  const { errand, ...notice } = unready[reason];
  return (
    <PanelNotice
      {...notice}
      action={{ label: 'Open tsynapse', run: () => void shell.openFromPanel(errand) }}
    />
  );
}

export function ClipboardPanel() {
  const state = useDesktopStore((store) => store.state);
  usePanelLeaves();
  return (
    <View flex={1} bg="$raised">
      <YStack
        flex={1}
        minH={0}
        borderWidth={state?.system === 'linux' ? 1 : 0}
        borderColor="$borderColor"
      >
        {state?.hub ? (
          <HubSessionProvider key={state.hub} hubUrl={state.hub} saves={false}>
            <PanelOfHub />
          </HubSessionProvider>
        ) : null}
      </YStack>
    </View>
  );
}

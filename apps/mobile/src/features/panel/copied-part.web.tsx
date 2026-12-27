import { useRemoveOnLeaving } from '@/changes/removals';
import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useSettings } from '@/features/settings/settings-queries';
import { hubNeedsUpdate } from '@/hub/needs-update';

import { PanelList } from './panel-list.web';
import { PanelNotice } from './panel-notice';

const unready = {
  old: {
    ...hubNeedsUpdate,
    errand: 'page settings',
  },
  off: {
    title: 'One clipboard for your devices',
    message: 'What you copy on one device is here on all of them.',
    errand: 'page copied',
  },
} as const;

type CopiedPartProps = { readonly shell: DesktopShell; readonly state: DesktopState };

export function CopiedPart({ shell, state }: CopiedPartProps) {
  const { query, settings } = useSettings();
  useRemoveOnLeaving();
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
        borderWidth={state?.system === 'linux' ? '$line.hairline' : 0}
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

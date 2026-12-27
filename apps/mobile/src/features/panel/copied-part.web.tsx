import { useRemoveOnLeaving } from '@/changes/removals';
import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useSettings } from '@/features/settings/settings-queries';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { QueryView } from '@/queries/query-view';
import { withData } from '@/queries/with-data';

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
  return (
    <QueryView
      query={withData(query, settings)}
      loading="Looking at your clipboard…"
      failed="Could not load your clipboard"
    >
      {({ clipboardShared, clipboardPictures }) => {
        if (clipboardShared) {
          const withPictures = clipboardPictures !== undefined;
          return <PanelList shell={shell} state={state} withPictures={withPictures} />;
        }
        const { errand, ...notice } = unready[clipboardShared === undefined ? 'old' : 'off'];
        return (
          <PanelNotice
            {...notice}
            action={{ label: 'Open tsynapse', run: () => void shell.openFromPanel(errand) }}
          />
        );
      }}
    </QueryView>
  );
}

import type { Device, DeviceApp } from '@tsynapse/api';
import { LayoutGrid } from '@tamagui/lucide-icons';
import { confirm, Group, SearchField } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { Text, View, YStack } from 'tamagui';

import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { AppEntry } from './app-entry';
import { findApps, nameOf, useActOnApp, useApps, type AppAction } from './apps';
import { ObstacleLine } from './obstacle-line';
import { explain, kindOf, wayOutOf } from './obstacles';
import { ToolCard } from './tool-card';

const atFirst = 20;
const more = 40;

function askToUninstall(app: DeviceApp, phone: string): Promise<boolean> {
  return confirm({
    title: `Uninstall ${nameOf(app)}?`,
    message: `${nameOf(app)} and its data are removed from ${phone}. This cannot be undone.`,
    confirmLabel: 'Uninstall',
    destroys: true,
  });
}

type AppListProps = { readonly device: Device; readonly apps: readonly DeviceApp[] };

function AppList({ device, apps }: AppListProps) {
  const { act, running } = useActOnApp(device);
  const [search, setSearch] = useState('');
  const [shown, setShown] = useState(atFirst);
  const [expanded, setExpanded] = useState<string>();
  const found = findApps(apps, search);
  const hidden = found.length - shown;

  const start = async (app: DeviceApp, action: AppAction) => {
    if (action === 'uninstall' && !(await askToUninstall(app, device.displayName))) return;
    act(app, action);
  };

  return (
    <YStack gap="$3">
      <SearchField
        label="Search apps"
        value={search}
        onChange={(text) => {
          setSearch(text);
          setShown(atFirst);
        }}
      />
      {found.length > 0 ? (
        <Group>
          {found.slice(0, shown).map((app) => (
            <AppEntry
              key={app.package}
              app={app}
              expanded={app.package === expanded}
              running={running?.app.package === app.package ? running.action : undefined}
              onToggle={() => setExpanded(app.package === expanded ? undefined : app.package)}
              onAct={(action) => void start(app, action)}
            />
          ))}
        </Group>
      ) : (
        <Text role="status" text="center" py="$3" color="$textMuted">
          {apps.length === 0 ? 'The phone has no apps to show.' : 'No app has this name.'}
        </Text>
      )}
      {hidden > 0 ? (
        <ShowMore more={hidden} step={more} onPress={() => setShown(shown + more)} />
      ) : null}
    </YStack>
  );
}

export function AppsCard({ device }: { readonly device: Device }) {
  const query = useApps(device.id);
  const { data, error, refetch } = query;
  const now = useNow();
  const blocked = data === undefined && kindOf(error) !== undefined;
  return (
    <ToolCard
      title="Apps"
      icon={LayoutGrid}
      description="The app that was used last comes first. An app without a known name shows its package."
    >
      {blocked ? (
        <ObstacleLine
          text={explain(error, device, now)}
          wayOut={wayOutOf(error, device, () => void refetch())}
        />
      ) : (
        <View minH={data ? undefined : 160}>
          <QueryView
            query={query}
            loading="Asking the phone for its apps…"
            failed="Could not list the apps"
            fits="content"
          >
            {(apps) => <AppList device={device} apps={apps} />}
          </QueryView>
        </View>
      )}
    </ToolCard>
  );
}

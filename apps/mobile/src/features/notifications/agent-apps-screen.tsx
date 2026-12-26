import { Group, Section, SwitchRow } from '@tsynapse/ui';
import { ScrollView, Text } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';

import { platforms } from './notification-filter';
import { useChooseSummaryApp, useSummaryApps, type ShownSummaryApp } from './summary-apps-queries';

const nameOf = ({ appName, appId }: ShownSummaryApp) => appName || appId;

function hintOf({ leftOutFor, platform }: ShownSummaryApp): string | undefined {
  if (leftOutFor === 'unlisted') return 'Not found in Google Play, so it could be a bank';
  if (platform === 'android') return undefined;
  return platforms.find(({ value }) => value === platform)?.label;
}

function AppChoices({ apps }: { readonly apps: readonly ShownSummaryApp[] }) {
  const { mutate } = useChooseSummaryApp();
  return (
    <Group>
      {apps.map((app) => (
        <SwitchRow
          key={app.key}
          label={nameOf(app)}
          hint={hintOf(app)}
          value={app.sent}
          {...switchState(app.unsaved, app.waits)}
          onChange={(sent) => mutate({ platform: app.platform, appId: app.appId, sent })}
        />
      ))}
    </Group>
  );
}

export function AgentAppsScreen() {
  return (
    <QueryView query={useSummaryApps()} loading="Loading apps…" failed="Could not load the apps">
      {(all) => {
        const apps = [...all].sort((one, other) => nameOf(one).localeCompare(nameOf(other)));
        const banks = apps.filter(({ leftOutFor }) => leftOutFor === 'money');
        const others = apps.filter(({ leftOutFor }) => leftOutFor !== 'money');
        return (
          <ScrollView bg="$background">
            <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
              <Text color="$textMuted">
                A text that looks like a code, a password or news about money is left out, whatever
                the app. In all others, long numbers and links are taken out first.
              </Text>
              {others.length > 0 ? (
                <AppChoices apps={others} />
              ) : (
                <Text color="$textMuted">No app has sent a notification yet.</Text>
              )}
              {banks.length > 0 ? (
                <Section label="Banks and payments, never sent">
                  <Text>{banks.map(nameOf).join(', ')}</Text>
                </Section>
              ) : null}
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}

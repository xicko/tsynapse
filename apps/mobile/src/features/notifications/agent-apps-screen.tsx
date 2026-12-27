import { Group, Section, SwitchRow, Text } from '@tsynapse/ui';
import { ScrollView } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';

import { AgentAppsShape } from './agent-apps-shape';
import { platforms } from './notification-filter';
import { useChooseSummaryApp, useSummaryApps, type ShownSummaryApp } from './summary-apps-queries';

const nameOf = ({ appName, appId }: ShownSummaryApp) => appName || appId;

const isKnownByName = ({ appName, sent }: ShownSummaryApp) => Boolean(appName) || sent;

function hintOf({ platform }: ShownSummaryApp): string | undefined {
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
    <QueryView
      query={useSummaryApps()}
      loading="Loading apps…"
      shape={<AgentAppsShape />}
      failed="Could not load the apps"
    >
      {(all) => {
        const apps = [...all].sort((one, other) => nameOf(one).localeCompare(nameOf(other)));
        const banks = apps.filter(({ leftOutFor }) => leftOutFor === 'money');
        const unlisted = apps.filter((app) => app.leftOutFor === 'unlisted' && isKnownByName(app));
        const others = apps.filter(({ leftOutFor }) => !leftOutFor);
        return (
          <ScrollView bg="$background">
            <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
              <Text color="$textMuted">Codes, passwords and news about money are left out.</Text>
              {others.length > 0 ? <AppChoices apps={others} /> : null}
              {others.length + unlisted.length === 0 ? (
                <Text color="$textMuted">No apps to choose yet.</Text>
              ) : null}
              {unlisted.length > 0 ? (
                <Section label="Not in Google Play, off at first">
                  <Text px="$1" fontSize="$2" color="$textMuted">
                    The hub cannot tell whether one of these is a bank.
                  </Text>
                  <AppChoices apps={unlisted} />
                </Section>
              ) : null}
              {banks.length > 0 ? (
                <Section label="Banks and payments, never sent">
                  <Text px="$1">{banks.map(nameOf).join(', ')}</Text>
                  <Text px="$1" fontSize="$2" color="$textMuted">
                    Known by the name, the publisher or the category in Google Play.
                  </Text>
                </Section>
              ) : null}
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}

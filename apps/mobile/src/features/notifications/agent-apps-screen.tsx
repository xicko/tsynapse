import { t } from '@lingui/core/macro';
import { EmptyState, Group, Section, SwitchRow, Text, withoutPicture } from '@tsynapse/ui';
import { ScrollView } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';

import { AgentAppsShape } from './agent-apps-shape';
import { platforms } from './notification-filter';
import { useChooseSummaryApp, useSummaryApps, type ShownSummaryApp } from './summary-apps-queries';

const nameOf = ({ appName, appId }: ShownSummaryApp) => appName || appId;

const hasName = ({ appName, leftOutFor, sent }: ShownSummaryApp) =>
  Boolean(appName) || !leftOutFor || sent;

function hintOf({ leftOutFor, platform }: ShownSummaryApp): string | undefined {
  if (leftOutFor === 'unchecked') return t`Off until its kind is known`;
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
          icon={withoutPicture('a list of apps, all the same')}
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
      loading={t`Loading apps…`}
      shape={<AgentAppsShape />}
      failed={t`Could not load the apps`}
    >
      {(all) => {
        if (all.length === 0) {
          return (
            <EmptyState
              title={t`No apps yet`}
              message={t`An app appears here when it has sent its first notification to this hub.`}
            />
          );
        }
        const apps = [...all].sort((one, other) => nameOf(one).localeCompare(nameOf(other)));
        const banks = apps.filter(({ leftOutFor }) => leftOutFor === 'money');
        const named = apps.filter((app) => app.leftOutFor !== 'money' && hasName(app));
        const unlisted = named.filter(({ leftOutFor }) => leftOutFor === 'unlisted');
        const others = named.filter(({ leftOutFor }) => leftOutFor !== 'unlisted');
        return (
          <ScrollView bg="$background">
            <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
              <Text color="$textMuted">{t`Codes, passwords and news about money are left out.`}</Text>
              {others.length > 0 ? <AppChoices apps={others} /> : null}
              {others.length + unlisted.length === 0 ? (
                <Text color="$textMuted">{t`No apps to choose yet.`}</Text>
              ) : null}
              {unlisted.length > 0 ? (
                <Section label={t`Not in Google Play, off at first`}>
                  <Text px="$1" fontSize="$2" color="$textMuted">
                    {t`The hub does not know whether one of these is a bank.`}
                  </Text>
                  <AppChoices apps={unlisted} />
                </Section>
              ) : null}
              {banks.length > 0 ? (
                <Section label={t`Banks and payments, never sent`}>
                  <Text px="$1">{banks.map(nameOf).join(', ')}</Text>
                  <Text px="$1" fontSize="$2" color="$textMuted">
                    {t`Known by the name, the publisher or the category in Google Play.`}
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

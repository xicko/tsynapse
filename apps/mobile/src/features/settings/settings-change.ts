import type { Settings, UpdateSettingsInputBody } from '@tsynapse/api';

export type SettingsChange = Pick<
  UpdateSettingsInputBody,
  | 'agentAnswerMinutes'
  | 'agentHistoryDays'
  | 'agentPolicies'
  | 'agentPolicyExceptions'
  | 'agentsGoOn'
  | 'agentsReadNotifications'
  | 'agentsSuggestMessages'
  | 'alertsEnabled'
  | 'clipboardPictures'
  | 'clipboardPicturesByThemselves'
  | 'clipboardShared'
  | 'computersApprove'
  | 'morningAt'
  | 'quietWhileInUse'
  | 'ringsOnPhoneInUse'
  | 'removeDoneWorktrees'
  | 'sumUpNotifications'
  | 'wakeEnabled'
>;

type Policies = NonNullable<Settings['agentPolicies']>;
type WantedPolicies = NonNullable<SettingsChange['agentPolicies']>;

function withPolicies(before: Policies = {}, wanted: WantedPolicies = {}): Policies {
  const policies: WantedPolicies = { ...before, ...wanted };
  return Object.fromEntries(
    Object.entries(policies).flatMap(([name, policy]) =>
      policy === 'default' ? [] : [[name, policy] as const],
    ),
  );
}

export function withChange(settings: Settings, change: SettingsChange): Settings {
  const { agentPolicies, agentPolicyExceptions, ...others } = change;
  return {
    ...settings,
    ...others,
    ...(agentPolicies
      ? { agentPolicies: withPolicies(settings.agentPolicies, agentPolicies) }
      : {}),
    ...(agentPolicyExceptions
      ? {
          agentPolicyExceptions: withPolicies(
            settings.agentPolicyExceptions,
            agentPolicyExceptions,
          ),
        }
      : {}),
  };
}

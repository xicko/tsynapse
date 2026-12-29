import type { MutationOptions } from '@tanstack/react-query';
import { useEffect, useState, type ReactNode } from 'react';

import { laterMessage } from '@/features/agents/sessions/later-queries';
import { serverChoice } from '@/features/agents/servers/server-queries';
import { skillChoice } from '@/features/agents/skills/skill-queries';
import { configChange } from '@/features/devices/device-config';
import { jobSwitch } from '@/features/jobs/jobs-queries';
import { noteRemoval } from '@/features/notes/notes-queries';
import { ruleRemoval } from '@/features/notifications/rules-queries';
import { summaryAppChoice } from '@/features/notifications/summary-apps-queries';
import { unopenedChoice } from '@/features/notifications/unopened-queries';
import { notificationRemoval } from '@/features/notifications/notification-removal';
import { muteChange } from '@/features/problems/problems-queries';
import { securityChoice } from '@/features/security/security-queries';
import { settingsChange } from '@/features/settings/settings-queries';
import { useHub, type HubSession } from '@/hub/hub-session';

import { useRemoveOnLeaving } from './removals';
import { keepChanges, restoreChanges } from './saved-changes';

function restore(session: HubSession): void {
  const { queryClient, hubUrl } = session;
  const register = <Data, Variables>({
    mutationKey,
    ...options
  }: MutationOptions<Data, Error, Variables>) => {
    if (mutationKey) queryClient.setMutationDefaults(mutationKey, options);
  };
  register(settingsChange(session));
  register(skillChoice(session));
  register(serverChoice(session));
  register(laterMessage(session));
  register(configChange(session));
  register(jobSwitch(session));
  register(noteRemoval(session));
  register(notificationRemoval(session));
  register(ruleRemoval(session));
  register(summaryAppChoice(session));
  register(unopenedChoice(session, 'block'));
  register(unopenedChoice(session, 'collect'));
  register(unopenedChoice(session, 'keep'));
  register(muteChange(session));
  register(securityChoice(session));
  restoreChanges(queryClient, hubUrl);
}

export function WaitingChanges({ children }: { readonly children: ReactNode }) {
  const session = useHub();
  useState(() => restore(session));
  useRemoveOnLeaving();

  useEffect(() => {
    const { queryClient, hubUrl } = session;
    const stop = keepChanges(queryClient, hubUrl);
    void queryClient.resumePausedMutations();
    return stop;
  }, [session]);

  return children;
}

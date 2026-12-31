import type { HubEvent } from '@tsynapse/api';
import type { QueryClient, QueryKey } from '@tanstack/react-query';

import { agentKeys } from '@/features/agents/keys';
import { approverKeys } from '@/features/approvers/keys';
import { clipKeys } from '@/features/clipboard/keys';
import { consentKeys } from '@/features/consents/keys';
import { deviceKeys } from '@/features/devices/keys';
import { explorerKeys } from '@/features/explorer/keys';
import { forgetFiles, groupEntryId } from '@/features/files/file-entries';
import { fileKeys } from '@/features/files/keys';
import { folderKeys } from '@/features/folders/keys';
import { hubStatusKeys } from '@/features/hub-status/keys';
import { jobKeys } from '@/features/jobs/keys';
import { mockLocationKeys } from '@/features/mock-location/keys';
import { nodeKeys } from '@/features/nodes/keys';
import { noteKeys } from '@/features/notes/keys';
import { notificationKeys } from '@/features/notifications/keys';
import { problemKeys } from '@/features/problems/keys';
import { remoteKeys } from '@/features/remote/keys';
import { securityKeys } from '@/features/security/keys';
import { settingsKeys } from '@/features/settings/keys';
import { terminalKeys } from '@/features/terminals/keys';
import { ruleKeys } from '@/features/rules/keys';
import { tagKeys } from '@/features/tags/keys';
import { testPhoneKeys } from '@/features/test-phones/keys';
import { withoutItem } from '@/queries/pages';

const crowdRest = 2_000;
const crowds: ReadonlySet<HubEvent['type']> = new Set([
  'device.updated',
  'devices.synced',
  'node.updated',
  'notification.created',
  'notification.deleted',
  'notification.dismissed',
  'agent.session.deleted',
  'agent.project.updated',
  'agent.limits.updated',
]);

export const restAfter = ({ type }: HubEvent) => (crowds.has(type) ? crowdRest : undefined);

const projects = [agentKeys.projectList, agentKeys.hiddenProjects, agentKeys.openProjects];

const listsOfFiles = [fileKeys.lists, fileKeys.groups, fileKeys.contents];

type AboutANote = Extract<HubEvent, { readonly type: 'note.created' }>['data'];

function notesAbout(
  { deviceId, recipientId }: AboutANote,
  ownId: string | undefined,
): readonly QueryKey[] {
  if (recipientId === undefined) return [noteKeys.list, noteKeys.newest];
  const both = [deviceId, recipientId].flatMap((id) => (id === undefined ? [] : [id]));
  if (ownId !== undefined && !both.includes(ownId)) return [];
  return [noteKeys.chats, ...both.filter((id) => id !== ownId).map(noteKeys.with)];
}

export function staleQueries(event: HubEvent, ownId?: string): readonly QueryKey[] {
  switch (event.type) {
    case 'ready':
    case 'heartbeat':
    case 'message.announced':
    case 'message.withdrawn':
      return [];
    case 'explorer.job.updated':
      return [explorerKeys.jobs(event.data.deviceId)];
    case 'device.updated':
      return [
        deviceKeys.list,
        deviceKeys.detail(event.data.deviceId),
        notificationKeys.senders,
        nodeKeys.list,
        agentKeys.deviceNames,
      ];
    case 'devices.synced':
      return [deviceKeys.list, deviceKeys.details, approverKeys.all];
    case 'node.updated':
      return [
        nodeKeys.list,
        deviceKeys.list,
        deviceKeys.details,
        remoteKeys.connections,
        agentKeys.providers,
        agentKeys.questionChoices,
        terminalKeys.list,
        settingsKeys.backups,
      ];
    case 'presence.updated':
      return [deviceKeys.presence];
    case 'notification.created':
      return [notificationKeys.lists, notificationKeys.senders, notificationKeys.chats];
    case 'notification.dismissed':
      return [notificationKeys.lists, notificationKeys.details];
    case 'notification.deleted':
      return [
        notificationKeys.lists,
        notificationKeys.detail(event.data.notificationId),
        notificationKeys.chats,
      ];
    case 'note.created':
    case 'note.deleted':
    case 'note.delivered':
      return notesAbout(event.data, ownId);
    case 'job.updated':
      return [
        jobKeys.list,
        jobKeys.detail(event.data.jobId),
        jobKeys.runs(event.data.jobId),
        tagKeys.list,
      ];
    case 'consents.updated':
      return [consentKeys.all];
    case 'settings.updated':
      return [
        settingsKeys.current,
        approverKeys.all,
        settingsKeys.lookout,
        agentKeys.handOvers,
        agentKeys.skills,
        notificationKeys.summaryApps,
      ];
    case 'file.created':
      return [...listsOfFiles, fileKeys.space];
    case 'file.arrived':
    case 'file.arrivals.cleared':
      return [fileKeys.arrivals];
    case 'file.updated':
      return [...listsOfFiles, fileKeys.detail(event.data.fileId)];
    case 'file.deleted':
      return [...listsOfFiles, fileKeys.space, fileKeys.detail(event.data.fileId)];
    case 'file.group.updated':
      return [fileKeys.lists, fileKeys.group(event.data.groupId)];
    case 'file.group.deleted': {
      const { groupId } = event.data;
      return [
        fileKeys.lists,
        fileKeys.space,
        fileKeys.group(groupId),
        fileKeys.contentsOf(groupId),
      ];
    }
    case 'agent.session.updated':
      return [agentKeys.sessions, agentKeys.session(event.data.sessionId), agentKeys.tokenUses];
    case 'agent.session.deleted':
      return [
        agentKeys.sessions,
        agentKeys.session(event.data.sessionId),
        agentKeys.tokenUses,
        agentKeys.todos,
        agentKeys.allArtifacts,
      ];
    case 'agent.event.created':
      return [agentKeys.events(event.data.sessionId)];
    case 'agent.helper.updated':
      return [agentKeys.helpers(event.data.sessionId)];
    case 'agent.approval.updated':
      return [agentKeys.approvals, ...projects];
    case 'agent.project.updated':
      return [agentKeys.sessions, agentKeys.openSessions, agentKeys.tokenUses];
    case 'agent.clones.updated':
      return [agentKeys.clones];
    case 'agent.todos.updated':
      return [agentKeys.todos, ...projects];
    case 'agent.artifacts.updated':
      return [agentKeys.allArtifacts];
    case 'agent.accounts.updated':
      return [agentKeys.accounts, agentKeys.questionChoices];
    case 'agent.limits.updated':
      return [agentKeys.loadLimits, agentKeys.load, agentKeys.questionChoices];
    case 'test-phones.updated':
      return [testPhoneKeys.list, approverKeys.all];
    case 'mock-location.updated':
      return [mockLocationKeys.list, mockLocationKeys.one(event.data.deviceId)];
    case 'app-trial.updated':
      return [hubStatusKeys.appTrial];
    case 'tags.updated':
      return [tagKeys.list];
    case 'rules.updated':
      return [ruleKeys.all];
    case 'backups.updated':
      return [settingsKeys.backups];
    case 'folders.updated':
      return [folderKeys.list];
    case 'problem.updated':
      return [problemKeys.list];
    case 'security.updated':
      return [securityKeys.events, securityKeys.kinds, securityKeys.watchers];
    case 'clipboard.updated':
      return [clipKeys.lists, clipKeys.pins];
    case 'terminals.updated':
      return [terminalKeys.list];
  }
}

export function forgetDeleted(queryClient: QueryClient, event: HubEvent): void {
  if (event.type === 'note.deleted') {
    for (const queryKey of [noteKeys.list, noteKeys.direct]) {
      queryClient.setQueriesData({ queryKey }, withoutItem(event.data.noteId));
    }
  } else if (event.type === 'notification.deleted') {
    queryClient.setQueriesData(
      { queryKey: notificationKeys.lists },
      withoutItem(event.data.notificationId),
    );
  } else if (event.type === 'agent.session.deleted') {
    queryClient.setQueriesData(
      { queryKey: agentKeys.recentSessions },
      withoutItem(event.data.sessionId),
    );
  } else if (event.type === 'file.deleted') {
    forgetFiles(queryClient, [event.data.fileId]);
  } else if (event.type === 'file.group.deleted') {
    forgetFiles(queryClient, [groupEntryId(event.data.groupId)]);
  }
}

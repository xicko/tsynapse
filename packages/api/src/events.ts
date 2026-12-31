import type { AgentRoom, AgentTokens } from './schema.ts';

export type SessionNumbers = {
  readonly lastSequence?: number;
  readonly updatedAt?: string;
  readonly room?: AgentRoom;
  readonly tokens?: AgentTokens;
};

type AboutANote = {
  readonly noteId: string;
  readonly deviceId?: string;
  readonly recipientId?: string;
};

type EventPayloads = {
  ready:
    | {
        readonly release?: string;
        readonly hubId?: string;
        readonly heartbeatSeconds?: number;
      }
    | undefined;
  heartbeat: undefined;
  'device.updated': { readonly deviceId: string };
  'devices.synced': undefined;
  'node.updated': { readonly nodeId: string };
  'presence.updated': undefined;
  'notification.created': { readonly notificationId: string; readonly deviceId: string };
  'notification.deleted': { readonly notificationId: string };
  'notification.dismissed': { readonly deviceId: string };
  'note.created': AboutANote;
  'note.deleted': AboutANote;
  'note.delivered': AboutANote;
  'job.updated': { readonly jobId: string };
  'settings.updated': undefined;
  'consents.updated': undefined;
  'file.created': { readonly fileId: string };
  'file.updated': { readonly fileId: string };
  'file.deleted': { readonly fileId: string };
  'file.group.updated': { readonly groupId: string };
  'file.group.deleted': { readonly groupId: string };
  'file.arrived': { readonly deviceId: string };
  'file.arrivals.cleared': undefined;
  'agent.session.updated': { readonly sessionId: string; readonly numbers?: SessionNumbers };
  'agent.session.deleted': { readonly sessionId: string };
  'agent.event.created': { readonly sessionId: string; readonly sequence: number };
  'agent.helper.updated': { readonly sessionId: string; readonly revision: number };
  'agent.approval.updated': { readonly approvalId: string; readonly sessionId: string };
  'agent.accounts.updated': undefined;
  'agent.limits.updated': undefined;
  'agent.project.updated': { readonly projectId: string };
  'agent.clones.updated': undefined;
  'agent.todos.updated': { readonly sessionId: string };
  'agent.artifacts.updated': { readonly sessionId: string };
  'test-phones.updated': undefined;
  'mock-location.updated': { readonly deviceId: string };
  'app-trial.updated': undefined;
  'tags.updated': undefined;
  'rules.updated': undefined;
  'backups.updated': undefined;
  'folders.updated': undefined;
  'explorer.job.updated': {
    readonly deviceId: string;
    readonly jobId: string;
    readonly isNews?: boolean;
  };
  'problem.updated': undefined;
  'security.updated': undefined;
  'terminals.updated': undefined;
  'clipboard.updated': undefined;
  'message.announced': undefined;
  'message.withdrawn': undefined;
};

export type HubEventType = keyof EventPayloads;

export type HubEvent = {
  [Type in HubEventType]: {
    readonly id: string;
    readonly type: Type;
    readonly at: string;
    readonly data: EventPayloads[Type];
  };
}[HubEventType];

const eventTypes: Record<HubEventType, true> = {
  ready: true,
  heartbeat: true,
  'device.updated': true,
  'devices.synced': true,
  'node.updated': true,
  'presence.updated': true,
  'notification.created': true,
  'notification.deleted': true,
  'notification.dismissed': true,
  'note.created': true,
  'note.deleted': true,
  'note.delivered': true,
  'job.updated': true,
  'settings.updated': true,
  'consents.updated': true,
  'file.created': true,
  'file.updated': true,
  'file.deleted': true,
  'file.group.updated': true,
  'file.group.deleted': true,
  'file.arrived': true,
  'file.arrivals.cleared': true,
  'agent.session.updated': true,
  'agent.session.deleted': true,
  'agent.event.created': true,
  'agent.helper.updated': true,
  'agent.approval.updated': true,
  'agent.accounts.updated': true,
  'agent.limits.updated': true,
  'agent.project.updated': true,
  'agent.clones.updated': true,
  'agent.todos.updated': true,
  'agent.artifacts.updated': true,
  'test-phones.updated': true,
  'mock-location.updated': true,
  'app-trial.updated': true,
  'tags.updated': true,
  'rules.updated': true,
  'backups.updated': true,
  'folders.updated': true,
  'explorer.job.updated': true,
  'problem.updated': true,
  'security.updated': true,
  'terminals.updated': true,
  'clipboard.updated': true,
  'message.announced': true,
  'message.withdrawn': true,
};

export const hubEventTypes = Object.keys(eventTypes) as readonly HubEventType[];

export function parseHubEvent(message: string): HubEvent | undefined {
  let value: unknown;
  try {
    value = JSON.parse(message);
  } catch {
    return undefined;
  }
  if (typeof value !== 'object' || value === null || !('type' in value)) return undefined;
  if (typeof value.type !== 'string' || !Object.hasOwn(eventTypes, value.type)) return undefined;
  return value as HubEvent;
}

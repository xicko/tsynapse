import type { Href } from 'expo-router';
import type { OpenedMessage } from 'tsynapse-native';

import { isUuid } from '@/components/is-uuid';
import { agentPushHref, awayHref } from '@/features/agents/agent-routes';
import { folderPage, spotOfKey } from '@/features/explorer/spot';
import { filePageHref } from '@/features/files/page/open-file-page';

const tailnetId = /^[\da-z]{1,64}$/i;

function openedIn(pathname: '/notifications' | '/storage', itemId: string | undefined): Href {
  return isUuid(itemId) ? { pathname, params: { open: itemId } } : pathname;
}

export function screenFor(message: OpenedMessage): Href | undefined {
  const { approvalId, chatWith, deviceId, fileId, groupId, jobId, notificationId, ruleId, shows } =
    message;
  switch (message.category) {
    case 'computers':
    case 'devices': {
      if (shows === 'security') return '/settings/security';
      if (!deviceId || !tailnetId.test(deviceId)) return '/devices';
      const tab = message.category === 'computers' ? { tab: 'settings' } : {};
      return { pathname: '/devices/[deviceId]', params: { deviceId, ...tab } };
    }
    case 'clipboard':
      return '/copied';
    case 'consents':
      if (!isUuid(approvalId)) return '/settings/security';
      return { pathname: '/consents/[consentId]', params: { consentId: approvalId } };
    case 'files': {
      const folder = message.folder === undefined ? undefined : spotOfKey(message.folder);
      if (folder) return folderPage(folder);
      if (isUuid(groupId)) return { pathname: '/storage', params: { open: `group-${groupId}` } };
      if (shows === 'page' && isUuid(fileId)) return filePageHref(fileId);
      return openedIn('/storage', fileId);
    }
    case 'jobs':
      if (!isUuid(jobId)) return '/crons';
      return { pathname: '/jobs/[jobId]', params: { jobId } };
    case 'morning':
      return awayHref;
    case 'note':
      if (!chatWith || !tailnetId.test(chatWith)) return '/message';
      return { pathname: '/message', params: { show: chatWith } };
    case 'notification':
      return openedIn('/notifications', notificationId);
    case 'hub-back':
    case 'problems':
      return '/hub';
    case 'rules':
      if (!isUuid(ruleId)) return { pathname: '/crons', params: { tab: 'rules' } };
      return { pathname: '/rules/[ruleId]', params: { ruleId } };
    case 'test':
      return '/services';
    default:
      return agentPushHref(message);
  }
}

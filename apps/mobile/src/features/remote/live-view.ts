import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';

import { likelySize } from '@/features/terminals/terminal-store';
import { useOpenTerminal, useTerminals } from '@/features/terminals/terminals-queries';
import { useContentSize } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { useHub } from '@/hub/hub-session';
import { failureLook } from '@/hub/show-failure';
import { useItemsOf } from '@/queries/items-of';

import { kindOf, showObstacle } from './obstacles';

export function showLiveView(terminalId: string): void {
  openOnTab({ pathname: '/terminal', params: { id: terminalId } });
}

export function useLiveViews(deviceId: string) {
  const terminals = useItemsOf(useTerminals(useIsFocused()), t`open terminals`);
  return terminals.filter((terminal) => terminal.deviceId === deviceId);
}

export function useStartLiveView(device: Device) {
  const space = useContentSize();
  const { api } = useHub();
  const { mutate, isPending } = useOpenTerminal();
  const start = (words: readonly string[], onOlderNode?: () => void) =>
    mutate(
      { deviceId: device.id, words, ...likelySize(space) },
      {
        onSuccess: ({ id }) => showLiveView(id),
        onError: (error) => {
          if (onOlderNode && kindOf(error) === 'older-node') onOlderNode();
          else showObstacle(failureLook(t`Could not open a live view`, error), error, device, api);
        },
      },
    );
  return { start, starting: isPending };
}

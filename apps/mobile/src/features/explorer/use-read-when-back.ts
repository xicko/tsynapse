import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { useNode } from '@/features/nodes/nodes-queries';

import { readAgain } from './explorer-queries';

export function useReadWhenBack(deviceId: string): void {
  const queryClient = useQueryClient();
  const isConnected = useNode(deviceId)?.connected;
  const wasAway = useRef(false);
  useEffect(() => {
    if (isConnected && wasAway.current) void readAgain(queryClient, deviceId);
    wasAway.current = isConnected === false;
  }, [isConnected, queryClient, deviceId]);
}

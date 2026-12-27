import { useEffect, useRef, useState } from 'react';

import { parseHubAddress } from '@/hub/address';
import type { CheckedHub } from '@/hub/change-hub';
import { findHub } from '@/hub/check-hub';

type HubCheck = {
  readonly checking: boolean;
  readonly problem: string | undefined;
  readonly check: (input: string) => Promise<CheckedHub | undefined>;
  readonly cancel: () => void;
};

export function useHubCheck(): HubCheck {
  const running = useRef<AbortController | undefined>(undefined);
  const [checking, setChecking] = useState(false);
  const [problem, setProblem] = useState<string>();

  const cancel = () => {
    running.current?.abort();
    running.current = undefined;
    setChecking(false);
    setProblem(undefined);
  };

  const check = async (input: string) => {
    cancel();
    const { url: hubUrl, problem: invalid } = parseHubAddress(input);
    if (invalid !== undefined) {
      setProblem(invalid);
      return undefined;
    }
    const controller = new AbortController();
    running.current = controller;
    setChecking(true);
    try {
      const found = await findHub(hubUrl, controller.signal);
      if (controller.signal.aborted) return undefined;
      setProblem(found.problem);
      setChecking(false);
      return found.problem === undefined ? { hubUrl, hubId: found.hubId } : undefined;
    } catch (error) {
      if (controller.signal.aborted) return undefined;
      throw error;
    }
  };

  useEffect(() => () => running.current?.abort(), []);

  return { checking, problem, check, cancel };
}

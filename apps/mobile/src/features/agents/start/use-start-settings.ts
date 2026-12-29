import { useState } from 'react';

import type { ApprovalPolicy } from '../names';

import { withoutChoice, type ComputerChoice } from './choices';
import type { LastStart } from './last-start-store';

export function useStartSettings(initial: LastStart) {
  const [settings, setSettings] = useState(initial);
  return {
    settings,
    replaceAll: setSettings,
    choose: (nodeId: string, choice: ComputerChoice | undefined) =>
      setSettings((before) => ({
        ...before,
        choices: choice
          ? { ...before.choices, [nodeId]: choice }
          : withoutChoice(before.choices, nodeId),
      })),
    chooseAll: (choices: LastStart['choices']) => setSettings((before) => ({ ...before, choices })),
    choosePolicy: (policy: ApprovalPolicy | undefined) =>
      setSettings(({ planFirst = false, choices }) => ({
        ...(policy ? { policy } : {}),
        planFirst,
        choices,
      })),
    wishForPlan: (planFirst: boolean) => setSettings((before) => ({ ...before, planFirst })),
  };
}

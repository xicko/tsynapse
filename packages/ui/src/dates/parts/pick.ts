import { t } from '@lingui/core/macro';
import type { ComponentType } from 'react';

import { SheetManager } from '../../sheets';
import { showToast } from '../../toast/current-toast';
import type { Writing } from './typed-value';
import type { DayLimits } from './writings';

export type PickRequest = DayLimits & {
  readonly title: string;
  readonly value: string | undefined;
  readonly writing: Writing;
  readonly isTyped: boolean;
  readonly canBeEmpty: boolean;
  readonly closesAtOnce: boolean;
  readonly problemOf?: (value: string) => string | undefined;
  readonly noteOf?: (value: string | undefined) => string;
};

export type ChoosingProps = {
  readonly label: string;
  readonly value: string | undefined;
  readonly request: PickRequest;
  readonly onChange: (value: string | undefined) => void;
  readonly onFinish: (value: string) => void;
};

export type Opened = {
  readonly request: PickRequest;
  readonly Choosing: ComponentType<ChoosingProps>;
};

export type Picked = { readonly value: string | undefined };

export type LoadChoosing = () => Promise<ComponentType<ChoosingProps>>;

export async function pick(
  request: PickRequest,
  loadChoosing: LoadChoosing,
): Promise<Picked | undefined> {
  const Choosing = await loadChoosing().catch(() => undefined);
  if (Choosing) return SheetManager.show('picker-sheet', { payload: { request, Choosing } });
  showToast({ title: t`This needs the hub. Try again when it is there`, tone: 'error' });
  return undefined;
}

import type { X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';

type Leads = { readonly opened: ReactNode } | { readonly onPress: () => void };

export type Glance = Leads & {
  readonly name:
    'sites' | 'phone' | 'later' | 'waiting' | 'queued' | 'planned' | 'changes' | 'switched';
  readonly icon: typeof X;
  readonly words: string;
  readonly inShort?: string;
  readonly count?: number | string;
  readonly failed?: boolean;
  readonly busy?: boolean;
};

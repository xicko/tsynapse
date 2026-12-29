import { t } from '@lingui/core/macro';

import type { Host } from './hosts';

export const nameOfHost = ({ name }: Pick<Host, 'name'>): string => name ?? t`This phone`;

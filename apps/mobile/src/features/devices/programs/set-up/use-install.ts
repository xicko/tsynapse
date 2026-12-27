import { t } from '@lingui/core/macro';
import { ApiError, type ChosenList, type Node } from '@tsynapse/api';
import { useState } from 'react';

import { sentence } from '@/features/nodes/capabilities';
import { useNewTerminal } from '@/features/terminals/use-new-terminal';
import { showFailure } from '@/hub/show-failure';

import { useWriteList } from '../programs-queries';

const noManager = 'urn:tsynapse:packages:no-manager';
const homebrewInstaller =
  '/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"';

export type Lack = { readonly message: string; readonly isHomebrew: boolean };

const usesHomebrew = ({ manager }: ChosenList) => manager === 'homebrew' || manager === 'app_store';

export function useInstall(node: Node) {
  const { mutateAsync, isPending } = useWriteList(node.id);
  const { openOn, openingOn } = useNewTerminal();
  const [lack, setLack] = useState<Lack>();

  const install = async (lists: readonly ChosenList[]) => {
    try {
      const { command } = await mutateAsync(lists);
      setLack(undefined);
      await openOn(node, { typed: command });
    } catch (error) {
      if (error instanceof ApiError && error.problem?.type === noManager) {
        setLack({ message: sentence(error.message), isHomebrew: lists.some(usesHomebrew) });
        return;
      }
      showFailure(t`Could not write the list`, error);
    }
  };

  return {
    install,
    lack,
    installHomebrew: () => openOn(node, { typed: homebrewInstaller }),
    busy: isPending || openingOn === node.id,
  };
}

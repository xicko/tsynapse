import { t } from '@lingui/core/macro';
import { confirm } from '@tsynapse/ui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useSettings } from '@/features/settings/settings-queries';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';
import { useItemsOf } from '@/queries/items-of';

import { agentKeys } from '../keys';
import { policyForNew } from '../policies-for-new';
import { choiceIn } from '../start/choices';
import { useLastStartStore } from '../start/last-start-store';
import { startOptions } from '../start/start-options';
import { useComputers } from '../use-computers';
import { useProviders } from '../use-providers';

import { useLookAgain, type PullPlace } from './pull-changes';
import { repairText } from './repair-words';

const offersLastFor = 5 * 60_000;

function useAgentHere(place: PullPlace) {
  const { hubUrl } = useHub();
  const nodes = useItemsOf(useNodes(), t`computers`);
  const { data: offers = { items: [], problems: [] } } = useProviders(offersLastFor);
  const remembered = useLastStartStore((state) => state.byHub[hubUrl]?.choices) ?? {};
  return choiceIn(place, remembered, startOptions(nodes, offers))[place.nodeId];
}

export function useRepairByItself(place: PullPlace, most: number) {
  const { api } = useHub();
  const { nameOf } = useComputers();
  const { settings = {} } = useSettings();
  const { projectId, number, nodeId, directory } = place;
  const lookAgain = useLookAgain(place);
  const { provider = '', model = '', effort } = useAgentHere(place) ?? {};
  const params = { path: { projectId, number } };
  const path = '/agent-projects/{projectId}/pull-requests/{number}/repair-by-itself';
  const { mutate, isPending } = useSingleMutation({
    mutationKey: agentKeys.repairByItself(projectId, number),
    mutationFn: (on: boolean) =>
      on
        ? api.PUT(path, {
            params,
            body: {
              nodeId,
              directory,
              provider,
              ...(model.trim() ? { model: model.trim() } : {}),
              ...(effort ? { effort } : {}),
            },
          })
        : api.DELETE(path, { params }),
    onError: (error, on) => showFailure(on ? t`It was not turned on` : t`It is still on`, error),
    onSettled: lookAgain,
  });
  const turn = async (on: boolean) => {
    const wanted = policyForNew(settings, { nodeId, provider });
    const policy = wanted === 'read_only' ? 'ask' : wanted;
    const sure =
      !on ||
      (await confirm({
        title: t`Repair #${number} by itself?`,
        message: repairText({ provider, policy }, nameOf(nodeId), most),
        confirmLabel: t`Turn on`,
        icon: 'agents',
        because: 'access',
      }));
    if (sure) mutate(on);
  };
  return { turn, isPending, canStart: provider !== '' };
}

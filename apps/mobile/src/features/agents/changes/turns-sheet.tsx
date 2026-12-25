import type { AgentSession, AgentTurn } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';
import { useNow } from '@/time/use-now';

import { revealHidden } from '../text/plain-text';

import { useTurns } from './change-queries';
import { detailOfTurn } from './range-text';
import { everything, keyOf, nameOfTurn, type Range } from './ranges';

const sheetId = 'turns-sheet';

type TurnsRequest = {
  readonly session: AgentSession;
  readonly range: Range;
  readonly lastLook: number | undefined;
  readonly onChoose: (range: Range) => void;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'turns-sheet': SheetDefinition<{ payload: TurnsRequest }>;
  }
}

export function openTurns(request: TurnsRequest) {
  void SheetManager.show(sheetId, { payload: request });
}

type RangeRowProps = {
  readonly title: string;
  readonly detail: string;
  readonly isShown: boolean;
  readonly onPress: () => void;
};

function RangeRow({ title, detail, isShown, onPress }: RangeRowProps) {
  return (
    <Row
      title={title}
      titleLines={2}
      detail={detail}
      shown={isShown}
      trailing={isShown ? <Check size={18} color="$accentText" /> : null}
      onPress={onPress}
    />
  );
}

function titleOf(turn: AgentTurn): string {
  const prompt = revealHidden(turn.prompt);
  return prompt ? `${nameOfTurn(turn)}: ${prompt}` : nameOfTurn(turn);
}

function TurnList({ session, range, lastLook, onChoose }: TurnsRequest) {
  const now = useNow();
  const { data } = useTurns(session);
  const turns = [...(data?.items ?? [])].reverse();
  const shown = keyOf(range);
  const choose = (chosen: Range) => {
    void SheetManager.hide(sheetId);
    onChoose(chosen);
  };
  const row = (title: string, detail: string, offered: Range) => (
    <RangeRow
      key={keyOf(offered)}
      title={title}
      detail={detail}
      isShown={keyOf(offered) === shown}
      onPress={() => choose(offered)}
    />
  );
  return (
    <SheetScroll>
      <Group>
        {row('Everything', 'Since the session began', everything)}
        {lastLook === undefined
          ? null
          : row('Since you last looked', `Everything after turn ${lastLook}`, {
              name: 'after',
              turn: lastLook,
            })}
      </Group>
      <Group>
        {turns.map((turn) =>
          row(titleOf(turn), detailOfTurn(turn, now), { name: 'turn', turn: turn.number }),
        )}
      </Group>
    </SheetScroll>
  );
}

export function TurnsSheet({ payload }: SheetProps<'turns-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="Which changes to show">
      {payload ? <TurnList {...payload} /> : null}
    </BottomSheet>
  );
}

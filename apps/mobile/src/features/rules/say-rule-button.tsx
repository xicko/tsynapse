import { t } from '@lingui/core/macro';
import { MessageCircleQuestion } from '@tamagui/lucide-icons';

import { QuietButton } from '@/components/quiet-button';
import { addToDraft, useDraft } from '@/drafts/use-draft';
import { openAskBox, questionDraft } from '@/features/agents/questions/ask-box-store';
import { useHub } from '@/hub/hub-session';
import { closeSheets } from '@/navigation/close-sheets';

const beginning = `${t`Make a rule: when`} `;

export function SayRuleButton() {
  const { hubUrl } = useHub();
  const { text } = useDraft(questionDraft);
  const say = async () => {
    await closeSheets();
    if (!text.includes(beginning)) addToDraft(hubUrl, questionDraft, beginning);
    openAskBox();
  };
  return (
    <QuietButton icon={MessageCircleQuestion} onPress={() => void say()}>
      {t`Say it in a sentence`}
    </QuietButton>
  );
}

import { t } from '@lingui/core/macro';
import { ChoiceGroup } from '@tsynapse/ui';

import { languageChoice, saveLanguage, type LanguageChoice } from '@/language/language';

import { reload } from '../reload';

const choices = [
  { value: 'device', label: t`System` },
  { value: 'en', label: 'English' },
  { value: 'mn', label: 'Монгол' },
] as const;

function choose(choice: LanguageChoice) {
  if (choice === languageChoice()) return;
  saveLanguage(choice);
  reload();
}

export function LanguageSetting() {
  return (
    <ChoiceGroup
      label={t`Language`}
      hint={t`Nobody has checked the Mongolian yet`}
      choices={choices}
      selected={languageChoice()}
      onSelect={choose}
    />
  );
}

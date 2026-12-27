import { i18n, type Messages } from '@lingui/core';
import { compileMessage } from '@lingui/message-utils/compileMessage';

import type { Language } from './language';

const compiled = new Map<string, ReturnType<typeof compileMessage>>();

i18n.setMessagesCompiler((message) => {
  if (!message.includes('{')) return [message];
  const tokens = compiled.get(message) ?? compileMessage(message);
  compiled.set(message, tokens);
  return tokens;
});

export function speak(language: Language, messages: Messages = {}): void {
  i18n.loadAndActivate({ locale: language, messages });
}

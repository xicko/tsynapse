import { i18n } from '@lingui/core';
import { compileMessage } from '@lingui/message-utils/compileMessage';

const compiled = new Map<string, ReturnType<typeof compileMessage>>();

i18n.setMessagesCompiler((message) => {
  if (!message.includes('{')) return [message];
  const tokens = compiled.get(message) ?? compileMessage(message);
  compiled.set(message, tokens);
  return tokens;
});

i18n.loadAndActivate({ locale: 'en', messages: {} });

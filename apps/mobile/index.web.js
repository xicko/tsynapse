import './src/desktop/older-webkit';

import { chosenLanguage } from './src/language/language';
import { speak } from './src/language/speak';

process.env.TAMAGUI_DISABLE_SLIDER_INTERVAL = '1';

const inEnglish = { language: 'en', messages: {} };

async function texts() {
  if (chosenLanguage() !== 'mn') return inEnglish;
  const { messages } = await import('./src/language/mn.po');
  return { language: 'mn', messages };
}

async function start() {
  const [{ language, messages }, { open }] = await Promise.all([
    texts().catch(() => inEnglish),
    import('./src/start/app'),
    import('./src/start/drawing'),
    import('./src/start/moving'),
    import('./src/start/routing'),
  ]);
  document.documentElement.lang = language;
  speak(language, messages);
  open();
}

start().catch((error) => {
  window.dispatchEvent(new Event('start-failed'));
  throw error;
});

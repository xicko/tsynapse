import { chosenLanguage } from './src/language/language';
import { speak } from './src/language/speak';

function start(language, messages) {
  document.documentElement.lang = language;
  speak(language, messages);
  require('expo-router/entry');
}

if (chosenLanguage() === 'mn') {
  import('./src/language/mn.po').then(
    ({ messages }) => start('mn', messages),
    () => start('en'),
  );
} else {
  start('en');
}

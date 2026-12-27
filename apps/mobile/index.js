import 'intl-pluralrules';

import { chosenLanguage, tellPhoneAtFirst } from './src/language/language';
import { speak } from './src/language/speak';

tellPhoneAtFirst();
const language = chosenLanguage();

speak(language, language === 'mn' ? require('./src/language/mn.po').messages : {});

require('expo-router/entry');

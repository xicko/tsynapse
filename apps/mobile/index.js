import 'intl-pluralrules';

import { chosenLanguage } from './src/language/language';
import { speak } from './src/language/speak';

const language = chosenLanguage();

speak(language, language === 'mn' ? require('./src/language/mn.po').messages : {});

require('expo-router/entry');

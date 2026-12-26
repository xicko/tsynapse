import { writeFileSync } from 'node:fs';
import { text } from 'node:stream/consumers';
import { fileURLToPath } from 'node:url';

import { licensesOfApp } from '../../../scripts/licenses/app.mjs';
import { worksInIphone } from '../../../scripts/licenses/pods.mjs';
import { worksInReactNative } from '../../../scripts/licenses/react-native.mjs';

const root = fileURLToPath(new URL('../../..', import.meta.url));
const inApp = fileURLToPath(new URL('../ios/tsynapse/licenses.txt', import.meta.url));
const works = worksInIphone(JSON.parse(await text(process.stdin)));
writeFileSync(inApp, licensesOfApp(root, [...works, ...worksInReactNative(root)]));

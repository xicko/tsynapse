import { copyFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const pathOf = (path) => fileURLToPath(new URL(path, import.meta.url));
const ofThisApp = pathOf('../src-tauri/binaries/licenses.txt');
copyFileSync(ofThisApp, pathOf('../../mobile/dist/licenses.txt'));

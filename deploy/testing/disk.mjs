import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const folder = process.env.FAKE_DOCKER;
const { free } = JSON.parse(readFileSync(join(folder, 'state.json'), 'utf8'));
const files = readdirSync(join(folder, 'home', 'tsynapse', 'backups'));
const megabytes = free === null ? 1_000_000 : free - 100 * files.length;
console.log(megabytes * 1024);

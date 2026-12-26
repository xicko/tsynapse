import { createHash, sign } from 'node:crypto';

const kind = 'ssh-ed25519';
const magic = Buffer.from('SSHSIG');
const formatVersion = Buffer.from([0, 0, 0, 1]);
const digest = 'sha512';
const lineLength = /.{1,70}/g;

function field(content) {
  const bytes = Buffer.from(content);
  const length = Buffer.alloc(4);
  length.writeUInt32BE(bytes.length);
  return Buffer.concat([length, bytes]);
}

function keyBytes(publicKey) {
  return Buffer.concat([field(kind), field(Buffer.from(publicKey, 'base64'))]);
}

export function sshKey(publicKey) {
  return `${kind} ${keyBytes(publicKey).toString('base64')}`;
}

export function sshSignature(content, { key, publicKey, purpose }) {
  const about = Buffer.concat([field(purpose), field(''), field(digest)]);
  const hash = createHash(digest).update(content).digest();
  const signature = sign(null, Buffer.concat([magic, about, field(hash)]), key);
  const whole = Buffer.concat([
    ...[magic, formatVersion, field(keyBytes(publicKey)), about],
    field(Buffer.concat([field(kind), field(signature)])),
  ]);
  const lines = whole.toString('base64').match(lineLength);
  return ['-----BEGIN SSH SIGNATURE-----', ...lines, '-----END SSH SIGNATURE-----', ''].join('\n');
}

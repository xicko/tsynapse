const magic64 = 0xfeedfacf;
const headerSize = 32;
const minimumMacOS = 0x24;
const buildVersion = 0x32;

export function minimumMacOSOf(program) {
  if (program.length < headerSize || program.readUInt32LE(0) !== magic64) {
    throw new Error('this is not a program for macOS');
  }
  const commands = program.readUInt32LE(16);
  let offset = headerSize;
  for (let index = 0; index < commands; index += 1) {
    const command = program.readUInt32LE(offset);
    if (command === minimumMacOS) return format(program.readUInt32LE(offset + 8));
    if (command === buildVersion) return format(program.readUInt32LE(offset + 12));
    offset += program.readUInt32LE(offset + 4);
  }
  throw new Error('the program does not name the macOS it needs');
}

function format(version) {
  return `${version >>> 16}.${(version >>> 8) & 0xff}`;
}

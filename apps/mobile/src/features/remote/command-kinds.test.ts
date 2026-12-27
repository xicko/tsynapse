import { isLive, riskOf, starterCommands } from './command-kinds';
import { parseCommand } from './parse-command';
import { mayHoldSecret } from './recent-commands';

const wordsOf = (text: string) => parseCommand(text).words ?? [];

test.each([
  'logcat',
  'logcat -v time *:E',
  'shell',
  'shell top',
  'shell "top -m 5"',
  'shell ping example.com',
  'shell logcat',
  'shell getevent',
  'shell tail -f /sdcard/log.txt',
])('%s runs until it is stopped', (text) => {
  expect(isLive(wordsOf(text))).toBe(true);
});

test.each([
  'logcat -d',
  'logcat -t 200',
  'logcat -c',
  'shell top -n 1',
  'shell "top -b -n1 | head"',
  'shell ping -c 3 example.com',
  'shell "logcat -d | tail"',
  'shell getprop',
  'shell stop',
  'shell desktop',
  'devices',
])('%s ends by itself', (text) => {
  expect(isLive(wordsOf(text))).toBe(false);
});

test.each(['reboot', 'reboot recovery', 'shell reboot', 'shell "svc power shutdown"'])(
  '%s asks before the phone restarts',
  (text) => expect(riskOf(wordsOf(text), 'pixel')?.title).toBe('Restart or turn off pixel?'),
);

test.each([
  'uninstall com.example.app',
  'shell pm uninstall --user 0 com.example.app',
  'shell pm clear com.example.app',
])('%s asks before something is removed', (text) =>
  expect(riskOf(wordsOf(text), 'pixel')?.title).toBe('Remove something from pixel?'),
);

test.each([
  'shell rm -rf /sdcard/DCIM',
  'shell "cd /sdcard && rm notes.txt"',
  'shell su -c "rm /data/local/tmp/x"',
  'shell /system/bin/rm /sdcard/notes.txt',
  'shell "find /sdcard -name x -exec rm {} +"',
  'shell "find /sdcard/DCIM -delete"',
  'shell "ls /sdcard/old | xargs rm"',
  'shell "echo 1 > /sdcard/notes.txt"',
  'shell "ls 2>/sdcard/notes.txt"',
])('%s asks before files are deleted or overwritten', (text) =>
  expect(riskOf(wordsOf(text), 'pixel')?.title).toBe('Delete or overwrite files on pixel?'),
);

test.each([
  'shell getprop ro.boot.bootreason',
  'shell pm list packages',
  'logcat -t 200',
  'shell ls /sdcard/rm',
  'shell "ls | xargs ls /sdcard/alarm"',
  'shell pm list permissions',
  'shell "echo 1 >> /sdcard/notes.txt"',
  'shell "ls /data 2>/dev/null"',
  'shell "ls /data > /dev/null 2>&1"',
  `shell "ps -A | awk '$2 > 100'"`,
])('%s does not ask', (text) => expect(riskOf(wordsOf(text), 'pixel')).toBeUndefined());

test('the offered commands can be read, end by themselves and are remembered', () => {
  expect(starterCommands).toHaveLength(8);
  for (const { text } of starterCommands) {
    expect(parseCommand(text).problem).toBeUndefined();
    expect(isLive(wordsOf(text))).toBe(false);
    expect(mayHoldSecret(text)).toBe(false);
  }
});

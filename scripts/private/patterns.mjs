const people =
  /^(me|you|user|name|someone|somebody|ada|ann|app|root|admin|guest|runner|ubuntu|linuxbrew|shared|public|default|[a-z])$/i;
const invented = /(^|\.)(example(\.(com|net|org))?|test|invalid|localhost|example\.ts\.net)$/i;
const robots = /^(git|noreply|support)@github\.com$|@users\.noreply\.git(hub|lab)\.com$/i;

export const patterns = [
  {
    what: 'a mail address',
    instead: 'me@example.com',
    form: /(?<![\w/.:+-])[\w.+-]+@((?:[a-z][\w-]*\.)+[a-z]{2,})\b/gi,
    allows: ([address, domain]) =>
      invented.test(domain) || robots.test(address) || /^(this|super|return)@/.test(address),
  },
  {
    what: 'a home folder',
    instead: '/home/me',
    form: /(?:(?<![\w.@~-])\/(?:home|Users)\/|\b[a-z]:\\+Users\\+)([a-z][\w.-]*)/gi,
    allows: ([, name]) => people.test(name),
  },
  {
    what: 'a name of a tailnet',
    instead: 'laptop.example.ts.net',
    form: /\b(?:[\w-]+\.)*([\w-]+)\.ts\.net\b/gi,
    allows: ([, tailnet]) => /^(example|sample|mullvad)$/i.test(tailnet),
  },
  {
    what: 'an address in a tailnet',
    instead: '100.64.0.7',
    form: /(?<![\d.])100\.(?:6[4-9]|[7-9]\d|1[01]\d|12[0-7])\.\d{1,3}\.\d{1,3}(?![\d.]*\d)/g,
    allows: ([address]) =>
      /^100\.(64\.0\.\d+|100\.100\.\d+|\d+\.\d\.\d|127\.255\.\d+)$/.test(address),
  },
  {
    what: 'an address in a tailnet',
    instead: 'fd7a:115c:a1e0::7',
    form: /\bfd7a:115c:a1e0:(?!b1a:)[\da-f:]*?[\da-f]{3,4}:[\da-f]{3,4}\b/gi,
    allows: () => false,
  },
  {
    what: 'the id of a device in a tailnet',
    instead: 'nLAPTOP1CNTRL',
    form: /\bn[a-z\d]{10,}CNTRL\b/gi,
    allows: () => false,
  },
  {
    what: 'the address of a network card',
    instead: '00:00:5e:00:53:01',
    form: /(?<![\da-f][:-])\b[\da-f]{2}([:-])(?:[\da-f]{2}\1){4}[\da-f]{2}\b(?![:-][\da-f])/gi,
    allows: ([address]) =>
      /^(00.00.5e.00.53|01.00.5e|00.00.00|00.11.22|52.54.00|00.15.5d|ff.ff|.[26ae])/i.test(address),
  },
  {
    what: 'the serial number of a device',
    instead: '0123456789ABCDEF',
    form: /\bserial\w*\W{1,6}(?=\w*\d\w*\d\w*\d)(?=\w*[A-Z]\w*[A-Z])([A-Z\d]{8,20})\b|\b(R[\dF][\dA-Z][A-Z][\dA-Z]{7}|\d[\dA-Z]\d{3}[A-Z]{2,3}[\dA-Z]{6,7})\b/g,
    allows: ([, named, shaped]) =>
      /^(0123456789ABCDEF|FEDCBA9876543210)$/.test(named ?? shaped) ||
      (shaped !== undefined && shaped.replace(/\D/g, '').length < 4),
  },
];

// The command lines the screens echo. They are what the embrr CLI takes, so a reader can type them.

const DAY = 86400;

// goDuration writes a duration the way Go prints one, without the zero units at its end: 1h, 1h30m.
const goDuration = (seconds: number): string => {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;

  if (h > 0) {
    return `${h}h${m > 0 || s > 0 ? `${m}m` : ""}${s > 0 ? `${s}s` : ""}`;
  }

  if (m > 0) {
    return `${m}m${s > 0 ? `${s}s` : ""}`;
  }

  return `${s}s`;
};

// formatTTL is a lifetime as --ttl takes it and as the CLI prints it: 90 minutes is 1h30m, 72
// hours is 3d.
export const formatTTL = (seconds: number): string => {
  if (seconds % DAY === 0) {
    return `${seconds / DAY}d`;
  }

  if (seconds >= DAY) {
    return `${Math.floor(seconds / DAY)}d${goDuration(seconds % DAY)}`;
  }

  return goDuration(seconds);
};

const shellQuote = (word: string): string => (/^[\w.+\-/]+$/.test(word) ? word : `'${word.replaceAll("'", "'\\''")}'`);

// createCommand is the call that makes the secret the form holds. It never carries the text: with
// a file the CLI reads the text from stdin for --text -, and without one it reads stdin anyway.
export const createCommand = (ttl: number, fileName: string | null, hasText: boolean): string => {
  const words = ["embrr", "create", "--ttl", formatTTL(ttl)];

  if (fileName !== null) {
    words.push("--file", shellQuote(fileName));

    if (hasText) {
      words.push("--text", "-");
    }
  }

  return words.join(" ");
};

// viewCommand opens a link. Without a link it shows where one goes, with the key left out, for a
// screen that has no business repeating it.
export const viewCommand = (server: string, id: string, link?: string): string =>
  `embrr view '${link ?? `${server}/s/${id}#…`}'`;

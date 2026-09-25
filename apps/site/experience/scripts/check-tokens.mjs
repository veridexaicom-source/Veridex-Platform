// Fails if raw design values or layout-property animations appear outside the
// token file (experience/src/tokens.css). Run from apps/site:
//   npm run check:tokens:website
import console from 'node:console';
import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { URL, fileURLToPath } from 'node:url';

const SRC = fileURLToPath(new URL('../src', import.meta.url));
const EXTENSIONS = new Set(['.tsx', '.jsx', '.ts', '.js', '.css']);
// The token file, matched on the FILE NAME only (never on line content).
const TOKEN_FILE = /^tokens\.css$/;
const HREF = /href=["'][^"']*["']/g;
const CONTEXT = 50; // characters shown around a match (styles.css is minified)

// [title, pattern, text to test]. Hex colors skip link targets like href="#main".
const rules = [
  ['Raw hex colors (use tokens):', /#[0-9a-fA-F]{3,8}\b/g, (line) => line.replace(HREF, '')],
  ['Raw rgb/hsl/oklch colors (use tokens):', /\b(rgba?|hsla?|oklch|oklab)\(/g],
  ['Raw px font sizes (use the type scale):', /font-size:\s*[0-9.]+px|text-\[[0-9.]+(px|rem)\]/g],
  ['Ad-hoc spacing (use the spacing scale):',
    /(margin|padding|gap)[a-z-]*:\s*[0-9.]+px|\b-?(m|p|gap)[xytrblse]?-\[[0-9.]+(px|rem)\]/g],
  ['Animating layout properties (use transform/opacity):',
    /transition(-property)?:[^;}]*\b(all|width|height|margin|padding|top|left|right|bottom)\b|\btransition-(all|\[(width|height|margin|padding))/g],
];

// The first match with some text around it, and how many more are on the line.
function describe(text, pattern) {
  const found = [...text.matchAll(pattern)];
  if (!found.length) return null;
  const at = found[0].index;
  const from = Math.max(0, at - CONTEXT);
  const to = Math.min(text.length, at + found[0][0].length + CONTEXT);
  const snippet = `${from > 0 ? '...' : ''}${text.slice(from, to)}${to < text.length ? '...' : ''}`;
  return found.length > 1 ? `${snippet}  (+${found.length - 1} more on this line)` : snippet;
}

function* files(dir) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, e.name);
    if (e.isDirectory()) yield* files(full);
    else if (e.isFile() && EXTENSIONS.has(path.extname(e.name)) && !TOKEN_FILE.test(e.name)) yield full;
  }
}

if (!fs.statSync(SRC, { throwIfNoEntry: false })?.isDirectory()) {
  console.log(`check-tokens: source folder not found: ${SRC}`);
  process.exit(1);
}

const hits = rules.map(() => []);
for (const file of files(SRC)) {
  const shown = path.relative(process.cwd(), file).split(path.sep).join('/');
  fs.readFileSync(file, 'utf8').split(/\r?\n/).forEach((line, i) => {
    rules.forEach(([, pattern, prep = (l) => l], r) => {
      const found = describe(prep(line), pattern);
      if (found) hits[r].push(`${shown}:${i + 1}: ${found}`);
    });
  });
}

let fail = false;
rules.forEach(([title], r) => {
  if (hits[r].length) { console.log(title); console.log(hits[r].join('\n')); fail = true; }
});
if (!fail) console.log('check-tokens: pass');
process.exit(fail ? 1 : 0);

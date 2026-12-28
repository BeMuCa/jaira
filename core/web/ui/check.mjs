// Type-checks the page: 'vite build' drops the types without reading them.
// The sources import from core/mod, which is written against other types and is
// not this check's to judge, and svelte-check cannot leave an imported file out:
// so only what it finds outside core/mod counts.
import { spawnSync } from 'node:child_process';

const { stdout, stderr } = spawnSync('svelte-check', ['--tsconfig', './tsconfig.json', '--threshold', 'error', '--output', 'machine'], { encoding: 'utf8', shell: true });
const lines = (stdout ?? '').split('\n');
// Without its last line it did not get through, and found nothing for that reason.
if (!lines.some((l) => / COMPLETED [1-9]\d* FILES /.test(l))) {
  console.error(`svelte-check did not finish:\n${stdout}${stderr}`);
  process.exit(1);
}
const errors = lines.filter((l) => / ERROR /.test(l) && !/ ERROR "[^"]*\bmod[\\/]+builtin[\\/]/.test(l)).map((l) => l.replace(/^\d+ ERROR /, ''));
if (errors.length) {
  console.error(errors.join('\n'));
  process.exit(1);
}
console.log('no type errors');

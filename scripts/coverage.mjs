import { execute, output } from './core.mjs'
import { writeFileSync } from 'node:fs'
execute('go', [
  'test',
  '-count=1',
  '-timeout=180s',
  '-covermode=atomic',
  '-coverprofile=build/core.cover',
  './internal/harbor',
])
const report = output('go', 'tool', 'cover', '-func=build/core.cover')
writeFileSync('build/coverage.txt', report + '\n')
execute('go', ['tool', 'cover', '-html=build/core.cover', '-o', 'build/coverage.html'])
const match = report.match(/total:.+?([\d.]+)%$/)
console.log(match?.[0])
if (!match || Number(match[1]) < 80) throw Error('Core statement coverage below 80%')

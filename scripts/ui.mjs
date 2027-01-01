import { execute, buildUI, win, script } from './core.mjs'
buildUI()
execute('go', ['build', '-tags', 'harness', '-o', win ? 'build/harness.exe' : 'build/harness', '.'])
script('exec', 'playwright', 'test', ...process.argv.slice(2))

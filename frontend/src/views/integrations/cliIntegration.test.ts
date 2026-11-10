import assert from 'node:assert/strict'
import test from 'node:test'
import { spawnSync } from 'node:child_process'
import {
  buildCLIConnectCommand,
  buildCLIInstallCommand,
  cliDownloadUrl,
  detectCLIPlatform,
} from './cliIntegration'

test('CLI hosts preserve proxy prefixes and omit the SDK API suffix', () => {
  for (const [base, origin, host] of [
    ['https://kb.example.com/api/v1', 'https://ui.example.com', 'https://kb.example.com'],
    ['/app/weknora/api/v1', 'https://kb.example.com', 'https://kb.example.com/app/weknora'],
    ['http://127.0.0.1:19321/api/v1/', 'wails://wails.localhost', 'http://127.0.0.1:19321'],
    ['http://127.0.0.1:19321/api/v1', 'null', 'http://127.0.0.1:19321'],
  ]) {
    const command = buildCLIConnectCommand(base!, origin!)
    assert.ok(command.includes(`--host '${host}' --use &&\nweknora auth login`))
  }
})

test('unresolved desktop URLs use an explicit server placeholder', () => {
  assert.ok(buildCLIConnectCommand('/api/v1', 'null').includes("--host 'https://your-server.com'"))
  assert.ok(buildCLIConnectCommand('/api/v1', 'wails://wails.localhost').includes("--host 'https://your-server.com'"))
})

test('copyable host arguments remain literal in a POSIX shell', () => {
  const host = "https://kb.example.com/team'/$HOME/`printf-injected`/$(printf-injected)"
  const command = buildCLIConnectCommand(`${host}/api/v1`, 'https://kb.example.com')
  const argument = command.split(' --host ')[1]!.split(' --use')[0]!
  const result = spawnSync('/bin/sh', ['-c', `printf '%s' ${argument}`], { encoding: 'utf8' })
  assert.equal(result.status, 0)
  assert.equal(result.stderr, '')
  assert.equal(result.stdout, "https://kb.example.com/team'/$HOME/%60printf-injected%60/$(printf-injected)")
})

test('the visitor platform is guessed from the browser', () => {
  assert.equal(detectCLIPlatform('Mozilla/5.0 (Windows NT 10.0; Win64; x64)'), 'windows-amd64')
  assert.equal(detectCLIPlatform('Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5)'), 'darwin-arm64')
  assert.equal(detectCLIPlatform('Mozilla/5.0 (X11; Linux aarch64)'), 'linux-arm64')
  assert.equal(detectCLIPlatform('Mozilla/5.0 (X11; Linux x86_64)'), 'linux-amd64')
})

test('downloads come from this server and install with the native shell', () => {
  const api = 'https://app.global-it-ss.com/api/v1/'
  assert.equal(cliDownloadUrl(api, 'linux-amd64'), 'https://app.global-it-ss.com/api/v1/cli/download?platform=linux-amd64')
  const posix = buildCLIInstallCommand(api, 'darwin-arm64')
  assert.match(posix, /^curl -fL 'https:\/\/app\.global-it-ss\.com\/api\/v1\/cli\/download\?platform=darwin-arm64' -o weknora/)
  assert.match(posix, /chmod \+x weknora/)
  const windows = buildCLIInstallCommand(api, 'windows-amd64')
  assert.match(windows, /^Invoke-WebRequest "https:\/\/app\.global-it-ss\.com\/api\/v1\/cli\/download\?platform=windows-amd64" -OutFile weknora\.exe/)
  assert.doesNotMatch(posix + windows, /github\.com\/Tencent/)
})

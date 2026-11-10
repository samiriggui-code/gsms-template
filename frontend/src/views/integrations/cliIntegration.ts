/** The CLI appends /api/v1 itself; retain any reverse-proxy path prefix. */
export function buildCLIConnectCommand(apiBaseUrl: string, origin: string): string {
  let host = 'https://your-server.com'
  try {
    const url = new URL(apiBaseUrl, origin && origin !== 'null' ? origin : undefined)
    if (url.protocol === 'https:' || url.protocol === 'http:') {
      const path = url.pathname.replace(/\/+$/, '').replace(/\/api\/v1$/, '')
      host = `${url.origin}${path}`
    }
  } catch {
    // Desktop bindings can still be loading when the page first renders.
  }
  // POSIX shell quoting prevents URL characters from becoming shell syntax.
  const quotedHost = `'${host.replace(/'/g, `'"'"'`)}'`
  return `weknora profile add weknora --host ${quotedHost} --use &&\nweknora auth login`
}

/** Platforms the server image builds the CLI for (internal/handler/cli_download.go). */
export const CLI_PLATFORMS = ['windows-amd64', 'darwin-arm64', 'darwin-amd64', 'linux-amd64', 'linux-arm64'] as const
export type CLIPlatform = (typeof CLI_PLATFORMS)[number]

/** Guesses the visitor's platform; Apple Silicon is the default on macOS. */
export function detectCLIPlatform(userAgent: string): CLIPlatform {
  const ua = userAgent.toLowerCase()
  if (ua.includes('windows')) return 'windows-amd64'
  if (ua.includes('mac os') || ua.includes('macintosh')) return 'darwin-arm64'
  if (ua.includes('aarch64') || ua.includes('arm64')) return 'linux-arm64'
  return 'linux-amd64'
}

/** Download address of one platform's binary on this server. */
export function cliDownloadUrl(apiBaseUrl: string, platform: CLIPlatform): string {
  return `${apiBaseUrl.replace(/\/+$/, '')}/cli/download?platform=${platform}`
}

/** Copy-paste install command for one platform: PowerShell on Windows, a POSIX shell elsewhere. */
export function buildCLIInstallCommand(apiBaseUrl: string, platform: CLIPlatform): string {
  const url = cliDownloadUrl(apiBaseUrl, platform)
  if (platform.startsWith('windows')) {
    return `Invoke-WebRequest "${url}" -OutFile weknora.exe\n.\weknora.exe version`
  }
  const quoted = `'${url.replace(/'/g, `'"'"'`)}'`
  return `curl -fL ${quoted} -o weknora\nchmod +x weknora\nsudo mv weknora /usr/local/bin/weknora\nweknora version`
}

import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { spawnSync } from 'node:child_process'

const repoRoot = path.resolve(import.meta.dirname, '..')
const desktopEnvPath = path.join(repoRoot, 'web', '.env.desktop')
const GITHUB_LATEST_URL = 'https://github.com/chaochaoxia/maja/releases/latest/download/latest.json'

function readEnvFile(filePath) {
  const vars = {}
  if (!fs.existsSync(filePath)) {
    return vars
  }
  const lines = fs.readFileSync(filePath, 'utf8').split(/\r?\n/)
  for (const rawLine of lines) {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) {
      continue
    }
    const eq = line.indexOf('=')
    if (eq <= 0) {
      continue
    }
    const key = line.slice(0, eq).trim()
    let value = line.slice(eq + 1).trim()
    if ((value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))) {
      value = value.slice(1, -1)
    }
    vars[key] = value
  }
  return vars
}

export function derivePrimaryUpdaterEndpoint(env) {
  const explicitDownloadBase = (env.DESKTOP_DOWNLOAD_BASE_URL || env.VITE_DOWNLOAD_BASE_URL || '').trim()
  if (explicitDownloadBase) {
    const clean = explicitDownloadBase.replace(/\/+$/, '')
    return clean.endsWith('/latest.json') ? clean : `${clean}/latest.json`
  }

  const apiBase = (env.DESKTOP_API_BASE_URL || env.VITE_API_BASE_URL || '').trim()
  if (!apiBase) {
    return ''
  }

  try {
    const parsed = new URL(apiBase)
    // Nginx serves /downloads/ on the default web port (80/443), whereas Go API defaults to :1127.
    const hostPort = parsed.port === '1127' ? parsed.hostname : parsed.host
    return `${parsed.protocol}//${hostPort}/downloads/latest.json`
  } catch {
    return ''
  }
}

export function buildUpdaterEndpoints(env) {
  const primary = derivePrimaryUpdaterEndpoint(env)
  if (!primary || primary === GITHUB_LATEST_URL) {
    return [GITHUB_LATEST_URL]
  }
  return [primary, GITHUB_LATEST_URL]
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === path.resolve(import.meta.filename)

if (isMain) {
  const fileEnv = readEnvFile(desktopEnvPath)
  const mergedEnv = { ...fileEnv, ...process.env }
  const endpoints = buildUpdaterEndpoints(mergedEnv)
  const usesHttpEndpoint = endpoints.some((url) => url.startsWith('http://'))
  const overridePath = path.join(os.tmpdir(), `maja-tauri-updater-${process.pid}.json`)

  fs.writeFileSync(
    overridePath,
    JSON.stringify({
      plugins: {
        updater: {
          endpoints,
          ...(usesHttpEndpoint ? { dangerousInsecureTransportProtocol: true } : {}),
        },
      },
    }),
    'utf8',
  )

  const tauriBin = path.join(
    repoRoot,
    'web',
    'node_modules',
    '.bin',
    process.platform === 'win32' ? 'tauri.cmd' : 'tauri',
  )
  const userArgs = process.argv.slice(2)
  const args = ['build', '--config', overridePath, ...userArgs]

  console.log(
    `Tauri updater endpoints count: ${endpoints.length} (primary=${endpoints.length > 1 ? 'private-server' : 'github-releases'})`,
  )

  try {
    const result = spawnSync(tauriBin, args, {
      cwd: repoRoot,
      stdio: 'inherit',
      shell: process.platform === 'win32',
      env: mergedEnv,
    })

    if (result.error) {
      console.error(result.error)
      process.exit(1)
    }
    process.exit(result.status ?? 0)
  } finally {
    try {
      fs.rmSync(overridePath, { force: true })
    } catch {
      // ignore temp cleanup failure
    }
  }
}

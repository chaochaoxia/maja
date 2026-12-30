import fs from 'node:fs'
import path from 'node:path'

function parseArg(flag, fallback = '') {
  const index = process.argv.indexOf(flag)
  if (index === -1 || index + 1 >= process.argv.length) {
    return fallback
  }
  return process.argv[index + 1]
}

const dir = path.resolve(parseArg('--dir', 'release-assets'))
const tag = parseArg('--tag', '').trim()
const repo = parseArg('--repo', 'chaochaoxia/maja').trim()
const customBaseUrl = parseArg('--base-url', '').trim().replace(/\/+$/, '')
const notesArg = parseArg('--notes', '').trim()
const notesFileArg = parseArg('--notes-file', '').trim()

function loadReleaseNotes() {
  if (notesArg) return notesArg
  const candidate = notesFileArg
    ? path.resolve(notesFileArg)
    : path.resolve(path.dirname(new URL(import.meta.url).pathname), '..', 'RELEASE_NOTES.md')
  if (!fs.existsSync(candidate)) return ''
  return fs
    .readFileSync(candidate, 'utf8')
    .replace(/^#+\s*/gm, '')
    .replace(/\*\*(.*?)\*\*/g, '$1')
    .trim()
}

const notes = loadReleaseNotes()

if (!tag) {
  console.error(
    'Usage: node scripts/generate-latest-json.mjs --dir <dir> --tag <vX.Y.Z> [--repo owner/name] [--base-url https://host/downloads]',
  )
  process.exit(1)
}

const version = tag.replace(/^v/i, '')
const baseDownloadUrl = customBaseUrl || `https://github.com/${repo}/releases/download/${tag}`

const platformSpecs = [
  {
    key: 'darwin-aarch64',
    asset: 'Maja-macOS-arm64.app.tar.gz',
    sig: 'Maja-macOS-arm64.app.tar.gz.sig',
  },
  {
    key: 'windows-x86_64',
    asset: 'Maja-Windows-x64.exe',
    sig: 'Maja-Windows-x64.exe.sig',
  },
]

const platforms = {}

for (const spec of platformSpecs) {
  const assetPath = path.join(dir, spec.asset)
  const sigPath = path.join(dir, spec.sig)
  if (fs.existsSync(assetPath) && fs.existsSync(sigPath)) {
    const signature = fs.readFileSync(sigPath, 'utf8').trim()
    if (signature) {
      platforms[spec.key] = {
        signature,
        url: `${baseDownloadUrl}/${spec.asset}`,
      }
    }
  }
}

if (Object.keys(platforms).length === 0) {
  console.log('No signed updater artifacts (.sig) found; skipping latest.json generation.')
  process.exit(0)
}

const androidApkPath = path.join(dir, 'Maja-Android-arm64.apk')
const androidInfo = fs.existsSync(androidApkPath)
  ? {
      version,
      url: `${baseDownloadUrl}/Maja-Android-arm64.apk`,
    }
  : undefined

const manifest = {
  version,
  notes: notes || `Maja · 塞狗红中 ${tag} 更新包`,
  pub_date: new Date().toISOString(),
  platforms,
  ...(androidInfo ? { android: androidInfo } : {}),
}

const outPath = path.join(dir, 'latest.json')
fs.writeFileSync(outPath, `${JSON.stringify(manifest, null, 2)}\n`, 'utf8')
console.log(`Generated ${outPath} for platforms: ${Object.keys(platforms).join(', ')}`)

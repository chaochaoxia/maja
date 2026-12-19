import fs from 'node:fs'
import path from 'node:path'

const repoRoot = path.resolve(import.meta.dirname, '..')
const androidMainDir = path.join(repoRoot, 'src-tauri', 'gen', 'android', 'app', 'src', 'main')
const manifestPath = path.join(androidMainDir, 'AndroidManifest.xml')
const stringsPath = path.join(androidMainDir, 'res', 'values', 'strings.xml')

if (!fs.existsSync(manifestPath)) {
  console.error(`AndroidManifest.xml not found at ${manifestPath}. Run "tauri android init" first.`)
  process.exit(1)
}

// 1. Allow cleartext HTTP/WS connections so non-HTTPS LAN/IP game servers work on Android 9+.
let manifest = fs.readFileSync(manifestPath, 'utf8')
if (!manifest.includes('android:usesCleartextTraffic')) {
  manifest = manifest.replace('<application', '<application\n        android:usesCleartextTraffic="true"')
  fs.writeFileSync(manifestPath, manifest, 'utf8')
  console.log('Patched AndroidManifest.xml with android:usesCleartextTraffic="true"')
} else {
  console.log('AndroidManifest.xml already configures android:usesCleartextTraffic')
}

// 2. Set Chinese launcher name ("塞狗红中") while keeping ASCII Gradle/project identifiers.
if (fs.existsSync(stringsPath)) {
  let stringsXml = fs.readFileSync(stringsPath, 'utf8')
  const updated = stringsXml.replace(
    /<string name="app_name">[^<]*<\/string>/,
    '<string name="app_name">塞狗红中</string>',
  )
  if (updated !== stringsXml) {
    fs.writeFileSync(stringsPath, updated, 'utf8')
    console.log('Updated Android app_name to 塞狗红中')
  }
}

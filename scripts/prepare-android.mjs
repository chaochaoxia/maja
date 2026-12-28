import fs from 'node:fs'
import path from 'node:path'

const repoRoot = path.resolve(import.meta.dirname, '..')
const androidAppDir = path.join(repoRoot, 'src-tauri', 'gen', 'android', 'app')
const androidMainDir = path.join(androidAppDir, 'src', 'main')
const manifestPath = path.join(androidMainDir, 'AndroidManifest.xml')
const stringsPath = path.join(androidMainDir, 'res', 'values', 'strings.xml')
const xmlDir = path.join(androidMainDir, 'res', 'xml')
const networkSecurityConfigPath = path.join(xmlDir, 'network_security_config.xml')
const buildGradlePath = path.join(androidAppDir, 'build.gradle.kts')

if (!fs.existsSync(manifestPath)) {
  console.error(`AndroidManifest.xml not found at ${manifestPath}. Run "tauri android init" first.`)
  process.exit(1)
}

// 1. Write explicit network_security_config.xml permitting cleartext HTTP/WS while keeping system CAs.
fs.mkdirSync(xmlDir, { recursive: true })
const networkSecurityXml = `<?xml version="1.0" encoding="utf-8"?>
<network-security-config>
    <base-config cleartextTrafficPermitted="true">
        <trust-anchors>
            <certificates src="system" />
        </trust-anchors>
    </base-config>
</network-security-config>
`
fs.writeFileSync(networkSecurityConfigPath, networkSecurityXml, 'utf8')
console.log('Wrote Android res/xml/network_security_config.xml (cleartextTrafficPermitted="true")')

// 2. Force android:usesCleartextTraffic="true" and attach networkSecurityConfig in AndroidManifest.xml.
// Note: Tauri 2 templates already emit android:usesCleartextTraffic="${usesCleartextTraffic}" which
// defaults to "false" in release builds, so we must replace any existing attribute rather than skip it.
let manifest = fs.readFileSync(manifestPath, 'utf8')
if (/android:usesCleartextTraffic="[^"]*"/.test(manifest)) {
  manifest = manifest.replace(/android:usesCleartextTraffic="[^"]*"/g, 'android:usesCleartextTraffic="true"')
} else {
  manifest = manifest.replace('<application', '<application\n        android:usesCleartextTraffic="true"')
}

if (/android:networkSecurityConfig="[^"]*"/.test(manifest)) {
  manifest = manifest.replace(
    /android:networkSecurityConfig="[^"]*"/g,
    'android:networkSecurityConfig="@xml/network_security_config"',
  )
} else {
  manifest = manifest.replace(
    '<application',
    '<application\n        android:networkSecurityConfig="@xml/network_security_config"',
  )
}

if (
  !manifest.includes('android:usesCleartextTraffic="true"') ||
  !manifest.includes('android:networkSecurityConfig="@xml/network_security_config"')
) {
  console.error('Failed to patch AndroidManifest.xml with cleartext network policy.')
  process.exit(1)
}

// 2b. Ensure microphone permissions for push-to-talk voice chat.
for (const perm of ['android.permission.RECORD_AUDIO', 'android.permission.MODIFY_AUDIO_SETTINGS']) {
  if (!manifest.includes(perm)) {
    manifest = manifest.replace(
      '<application',
      `<uses-permission android:name="${perm}" />\n    <application`,
    )
  }
}

fs.writeFileSync(manifestPath, manifest, 'utf8')
console.log('Patched AndroidManifest.xml with cleartext policy, networkSecurityConfig, and audio permissions')

// 3. Also flip release manifestPlaceholders["usesCleartextTraffic"] in build.gradle.kts as a safeguard.
if (fs.existsSync(buildGradlePath)) {
  const gradle = fs.readFileSync(buildGradlePath, 'utf8')
  const updatedGradle = gradle.replace(
    /manifestPlaceholders\["usesCleartextTraffic"\]\s*=\s*"false"/g,
    'manifestPlaceholders["usesCleartextTraffic"] = "true"',
  )
  if (updatedGradle !== gradle) {
    fs.writeFileSync(buildGradlePath, updatedGradle, 'utf8')
    console.log('Patched build.gradle.kts release usesCleartextTraffic placeholder to "true"')
  }
}

// 4. Set Chinese launcher name ("塞狗红中") while keeping ASCII Gradle/project identifiers.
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

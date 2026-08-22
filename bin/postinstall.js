#!/usr/bin/env node
// Postinstall: downloads the correct platform Go binary from GitHub releases.
// This keeps `npm install -g openpeach` working for existing users.
// Falls back silently — user can always run the install.sh / install.ps1 manually.

const { execSync } = require('child_process');
const os = process.platform;

let script = '';
if (os === 'darwin' || os === 'linux') {
  script = 'bash install.sh';
} else if (os === 'win32') {
  script = 'powershell -Command "irm https://raw.githubusercontent.com/svanikhansh/OpenPeach/main/install.ps1 | iex"';
}

if (script) {
  try {
    execSync(script, { stdio: 'inherit' });
  } catch {
    // Silent — user can install manually
  }
}
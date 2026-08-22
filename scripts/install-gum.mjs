#!/usr/bin/env node
// Optional gum fetch for global npm installs of openpeach.
//
// - Skips when this is not a global install (local dev + CI never download).
// - Skips when gum is already on PATH, or OPENPEACH_NO_GUM is set.
// - Installs the gum binary into the npm global bin directory, next to
//   `peach`/`openpeach`, so the CLI's styled output finds it on PATH.
// - Never fails the npm install: every failure degrades to a warning.
import { execFileSync, spawnSync } from 'child_process';
import { createWriteStream } from 'fs';
import { chmod } from 'fs/promises';
import { tmpdir } from 'os';
import { platform, arch } from 'process';
import path from 'path';
import { fileURLToPath } from 'url';

function log(message) {
  console.error(`[openpeach] ${message}`);
}

function gumOnPath() {
  try {
    execFileSync('gum', ['--version'], { stdio: 'ignore', timeout: 1500 });
    return true;
  } catch {
    return false;
  }
}

async function main() {
  if (process.env.OPENPEACH_NO_GUM) return;
  if (process.env.npm_config_global !== 'true') return; // local/CI installs skip
  if (gumOnPath()) return;

  const osMap = { darwin: 'Darwin', linux: 'Linux', win32: 'Windows' };
  const archMap = { x64: 'x86_64', arm64: 'arm64' };
  const osName = osMap[platform];
  const archName = archMap[arch];
  if (!osName || !archName) {
    log(`Skipping gum: unsupported platform ${platform}/${arch}`);
    return;
  }

  const prefix = process.env.npm_config_prefix;
  if (!prefix) {
    log('Skipping gum: npm global prefix not available');
    return;
  }
  const binDir = platform === 'win32' ? prefix : path.join(prefix, 'bin');
  const gumName = platform === 'win32' ? 'gum.exe' : 'gum';
  const gumPath = path.join(binDir, gumName);

  let release;
  try {
    const response = await fetch('https://api.github.com/repos/charmbracelet/gum/releases/latest', {
      headers: { 'User-Agent': 'openpeach-installer', Accept: 'application/vnd.github+json' },
    });
    if (!response.ok) throw new Error(`GitHub API responded ${response.status}`);
    release = await response.json();
  } catch (error) {
    log(`Skipping gum: ${error instanceof Error ? error.message : 'could not query GitHub'}`);
    return;
  }

  const tag = String(release.tag_name ?? '').replace(/^v/, '');
  if (!tag) {
    log('Skipping gum: could not determine the latest release');
    return;
  }

  const assetName = platform === 'win32'
    ? `gum_${tag}_${osName}_${archName}.zip`
    : `gum_${tag}_${osName}_${archName}.tar.gz`;
  const asset = (release.assets ?? []).find((candidate) => candidate.name === assetName);
  if (!asset?.browser_download_url) {
    log(`Skipping gum: release asset ${assetName} not found`);
    return;
  }

  const tempRoot = await (await import('fs/promises')).mkdtemp(path.join(tmpdir(), 'openpeach-gum-'));
  try {
    log(`Fetching gum ${tag} (optional CLI styling)...`);
    const archivePath = path.join(tempRoot, assetName);
    const response = await fetch(asset.browser_download_url);
    if (!response.ok) throw new Error(`download responded ${response.status}`);
    const reader = response.body.getReader();
    const writer = createWriteStream(archivePath);
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      writer.write(value);
    }
    await new Promise((resolve, reject) => {
      writer.end((error) => (error ? reject(error) : resolve()));
    });

    if (platform === 'win32') {
      const expand = spawnSync('powershell', ['-NoProfile', '-Command', `Expand-Archive -Path '${archivePath}' -DestinationPath '${tempRoot}' -Force`], { timeout: 60000 });
      if (expand.status !== 0) throw new Error('could not expand the gum archive');
    } else {
      const extract = spawnSync('tar', ['-xzf', archivePath, '-C', tempRoot], { timeout: 60000 });
      if (extract.status !== 0) throw new Error('could not extract the gum archive');
    }

    const binary = path.join(tempRoot, gumName);
    const { stat } = await import('fs/promises');
    await stat(binary); // throws if the binary is missing
    const { copyFile, mkdir } = await import('fs/promises');
    await mkdir(binDir, { recursive: true });
    await copyFile(binary, gumPath);
    if (platform !== 'win32') await chmod(gumPath, 0o755);
    log(`gum ${tag} installed to ${gumPath}`);
  } catch (error) {
    log(`Skipping gum: ${error instanceof Error ? error.message : 'installation failed'} (CLI still works in plain text)`);
  } finally {
    const { rm } = await import('fs/promises');
    await rm(tempRoot, { recursive: true, force: true });
  }
}

main().catch((error) => {
  log(`Skipping gum: ${error instanceof Error ? error.message : 'unexpected error'}`);
});

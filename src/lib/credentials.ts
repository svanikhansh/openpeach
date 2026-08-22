// TODO: Local-only placeholder. Real auth against a backend is a separate, not-yet-built piece — do not treat this token as a security boundary.

import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';
import { randomBytes } from 'crypto';

export type LocalTier = 'free';

export interface LocalCredentials {
  token: string;
  tier: LocalTier;
  createdAt: string;
}

function getOpenPeachDir(homeDir = os.homedir()): string {
  return path.join(homeDir, '.openpeach');
}

export function getCredentialsPath(homeDir = os.homedir()): string {
  return path.join(getOpenPeachDir(homeDir), 'credentials.json');
}

export async function createLocalCredentials(homeDir = os.homedir()): Promise<LocalCredentials> {
  const credentials: LocalCredentials = {
    token: randomBytes(32).toString('hex'),
    tier: 'free',
    createdAt: new Date().toISOString(),
  };

  await fs.mkdir(getOpenPeachDir(homeDir), { recursive: true, mode: 0o700 });
  await fs.writeFile(getCredentialsPath(homeDir), `${JSON.stringify(credentials, null, 2)}\n`, { mode: 0o600 });
  await fs.chmod(getCredentialsPath(homeDir), 0o600);
  return credentials;
}

export async function readLocalCredentials(homeDir = os.homedir()): Promise<LocalCredentials | null> {
  try {
    const content = await fs.readFile(getCredentialsPath(homeDir), 'utf8');
    const parsed: unknown = JSON.parse(content);

    if (!isLocalCredentials(parsed)) {
      return null;
    }

    return parsed;
  } catch {
    return null;
  }
}

export async function readLocalTier(homeDir = os.homedir()): Promise<LocalTier> {
  const credentials = await readLocalCredentials(homeDir);
  return credentials?.tier ?? 'free';
}

export async function removeLocalCredentials(homeDir = os.homedir()): Promise<boolean> {
  try {
    await fs.unlink(getCredentialsPath(homeDir));
    return true;
  } catch (error) {
    const code = error && typeof error === 'object' && 'code' in error ? error.code : undefined;
    if (code === 'ENOENT') {
      return false;
    }
    throw error;
  }
}

function isLocalCredentials(value: unknown): value is LocalCredentials {
  if (!value || typeof value !== 'object') return false;

  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.token === 'string' &&
    candidate.token.length > 0 &&
    candidate.tier === 'free' &&
    typeof candidate.createdAt === 'string' &&
    !Number.isNaN(Date.parse(candidate.createdAt))
  );
}

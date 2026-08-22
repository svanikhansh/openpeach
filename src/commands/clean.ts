import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import { getSessionLogDir } from '../lib/session-stats.js';

export interface CleanCandidate {
  filePath: string;
  fileName: string;
  modifiedAt: number;
}

export async function findCleanCandidates(days: number, now = Date.now(), sessionLogDir = getSessionLogDir()): Promise<CleanCandidate[]> {
  if (!Number.isFinite(days) || days < 0) {
    throw new Error('--older-than must be a non-negative number of days');
  }

  const cutoff = now - days * 24 * 60 * 60 * 1000;
  let files: string[];
  try {
    files = (await fs.readdir(sessionLogDir)).filter((file) => file.endsWith('.jsonl'));
  } catch {
    return [];
  }

  const candidates: CleanCandidate[] = [];
  for (const fileName of files) {
    const filePath = path.join(sessionLogDir, fileName);
    try {
      const stat = await fs.stat(filePath);
      if (stat.mtimeMs < cutoff) {
        candidates.push({ filePath, fileName, modifiedAt: stat.mtimeMs });
      }
    } catch {
      // Ignore files that disappear while scanning.
    }
  }

  return candidates.sort((left, right) => left.modifiedAt - right.modifiedAt);
}

function formatDate(timestamp: number): string {
  return new Date(timestamp).toISOString();
}

export const cleanCommand = new Command('clean')
  .description('Delete old OpenPeach session logs')
  .requiredOption('--older-than <days>', 'Age threshold in days')
  .option('--yes', 'Delete candidates without asking for confirmation')
  .action(async (options: { olderThan: string; yes?: boolean }) => {
    const days = Number(options.olderThan);
    const candidates = await findCleanCandidates(days);

    if (candidates.length === 0) {
      console.log(`No session logs older than ${options.olderThan} days.`);
      return;
    }

    console.log(`Session logs older than ${options.olderThan} days:`);
    for (const candidate of candidates) {
      console.log(`  WOULD DELETE ${candidate.fileName} (${formatDate(candidate.modifiedAt)})`);
    }

    if (!options.yes) {
      console.log('Dry run only. Re-run with --yes to delete these files.');
      return;
    }

    let deleted = 0;
    for (const candidate of candidates) {
      try {
        await fs.unlink(candidate.filePath);
        deleted++;
      } catch {
        console.error(`Unable to delete ${candidate.fileName}.`);
      }
    }
    console.log(`Deleted ${deleted} session log${deleted === 1 ? '' : 's'}.`);
  });

import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import { brand, formatError, icons, palette } from '../brand.js';
import { getSessionLogDir } from '../lib/session-stats.js';
import { gumStyle } from '../lib/gum.js';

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

function isValidDayCount(value: number): boolean {
  return Number.isFinite(value) && value >= 0;
}

export const cleanCommand = new Command('clean')
  .description('Delete old OpenPeach session logs')
  .requiredOption('--older-than <days>', 'Age threshold in days')
  .option('--yes', 'Delete candidates without asking for confirmation')
  .action(async (options: { olderThan: string; yes?: boolean }) => {
    const days = Number(options.olderThan);
    if (!isValidDayCount(days)) {
      console.log(formatError('Invalid --older-than value.', 'Provide a non-negative number of days, e.g. --older-than 30.'));
      process.exitCode = 1;
      return;
    }

    const candidates = await findCleanCandidates(days);

    if (candidates.length === 0) {
      console.log(gumStyle(`No session logs older than ${options.olderThan} days.`, palette.muted));
      return;
    }

    console.log(gumStyle(`Session logs older than ${options.olderThan} days:`, palette.muted));
    for (const candidate of candidates) {
      console.log(gumStyle(`${icons.arrow} ${candidate.fileName} (last modified ${formatDate(candidate.modifiedAt)})`, palette.primary));
    }

    if (!options.yes) {
      console.log(gumStyle('Dry run only. Re-run with --yes to delete these files.', palette.muted));
      return;
    }

    let deleted = 0;
    for (const candidate of candidates) {
      try {
        await fs.unlink(candidate.filePath);
        deleted++;
      } catch {
        console.log(formatError(`Unable to delete ${candidate.fileName}.`, 'Check the file permissions and try again.'));
      }
    }
    console.log(gumStyle(`${icons.success} Deleted ${deleted} session log${deleted === 1 ? '' : 's'}.`, palette.success, { bold: true }));
  });

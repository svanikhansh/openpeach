import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';

export interface StatsPeriod {
  sessions: number;
  interventions: number;
  tokensSaved: number;
  averageTokensSavedPerIntervention: number;
}

export interface ToolStats {
  allTime: Omit<StatsPeriod, 'sessions' | 'averageTokensSavedPerIntervention'>;
  last7Days: Omit<StatsPeriod, 'sessions' | 'averageTokensSavedPerIntervention'>;
}

export interface SessionSummary {
  sessionId: string;
  displaySessionId: string;
  date: string;
  interventions: number;
  tokensSaved: number;
  latestTimestamp: string | null;
  filePath: string;
  modifiedAt: number;
}

export interface SessionStatsReport {
  allTime: StatsPeriod;
  today: StatsPeriod;
  last7Days: StatsPeriod;
  prior7Days: StatsPeriod;
  byTool: Record<string, ToolStats>;
  sessions: SessionSummary[];
}

interface SessionLogEntry {
  timestamp?: unknown;
  tool_name?: unknown;
  tokens_saved_estimate?: unknown;
}

export function getSessionLogDir(): string {
  return path.join(os.homedir(), '.openpeach', 'sessions');
}

export function formatSessionId(sessionId: string, length = 12): string {
  return sessionId.length > length ? `${sessionId.slice(0, length)}...` : sessionId;
}

export async function aggregateSessionStats(now = Date.now()): Promise<SessionStatsReport> {
  return aggregateSessionStatsFromDirectory(getSessionLogDir(), now);
}

export async function aggregateSessionStatsFromDirectory(
  sessionLogDir: string,
  now = Date.now()
): Promise<SessionStatsReport> {
  const allTime = createPeriod();
  const today = createPeriod();
  const last7Days = createPeriod();
  const prior7Days = createPeriod();
  const byTool = new Map<string, ToolStats>();
  const sessions: SessionSummary[] = [];
  const nowDate = new Date(now);
  const todayStart = new Date(nowDate.getFullYear(), nowDate.getMonth(), nowDate.getDate()).getTime();
  const sevenDaysAgo = now - 7 * 24 * 60 * 60 * 1000;
  const fourteenDaysAgo = now - 14 * 24 * 60 * 60 * 1000;
  let files: string[] = [];

  try {
    files = (await fs.readdir(sessionLogDir)).filter((file) => file.endsWith('.jsonl'));
  } catch {
    return buildReport(allTime, today, last7Days, prior7Days, byTool, sessions);
  }

  for (const file of files) {
    const filePath = path.join(sessionLogDir, file);
    let content = '';
    let modifiedAt = 0;

    try {
      const stat = await fs.stat(filePath);
      modifiedAt = stat.mtimeMs;
      content = await fs.readFile(filePath, 'utf8');
    } catch {
      continue;
    }

    const sessionId = file.slice(0, -'.jsonl'.length);
    const session = {
      sessionId,
      displaySessionId: formatSessionId(sessionId),
      date: new Date(modifiedAt || now).toISOString().slice(0, 10),
      interventions: 0,
      tokensSaved: 0,
      latestTimestamp: null as string | null,
      filePath,
      modifiedAt,
    } satisfies SessionSummary;
    let latestTimestampMs = Number.NEGATIVE_INFINITY;

    for (const line of content.split('\n')) {
      if (!line.trim()) continue;

      let entry: SessionLogEntry;
      try {
        entry = JSON.parse(line) as SessionLogEntry;
      } catch {
        continue;
      }

      const timestamp = typeof entry.timestamp === 'string' ? Date.parse(entry.timestamp) : Number.NaN;
      const toolName = typeof entry.tool_name === 'string' && entry.tool_name.length > 0 ? entry.tool_name : 'Unknown';
      const tokensSaved = typeof entry.tokens_saved_estimate === 'number' && Number.isFinite(entry.tokens_saved_estimate)
        ? entry.tokens_saved_estimate
        : 0;
      const toolStats = getOrCreateToolStats(byTool, toolName);

      allTime.interventions++;
      allTime.tokensSaved += tokensSaved;
      session.interventions++;
      session.tokensSaved += tokensSaved;

      if (Number.isFinite(timestamp)) {
        if (timestamp > latestTimestampMs) {
          latestTimestampMs = timestamp;
          session.latestTimestamp = entry.timestamp as string;
          session.date = new Date(timestamp).toISOString().slice(0, 10);
        }

        if (timestamp >= todayStart && timestamp <= now) {
          addToPeriod(today, tokensSaved);
        }
        if (timestamp >= sevenDaysAgo && timestamp <= now) {
          addToPeriod(last7Days, tokensSaved);
        } else if (timestamp >= fourteenDaysAgo && timestamp < sevenDaysAgo) {
          addToPeriod(prior7Days, tokensSaved);
        }
      }

      toolStats.allTime.interventions++;
      toolStats.allTime.tokensSaved += tokensSaved;
      if (Number.isFinite(timestamp) && timestamp >= sevenDaysAgo && timestamp <= now) {
        toolStats.last7Days.interventions++;
        toolStats.last7Days.tokensSaved += tokensSaved;
      }
    }

    if (modifiedAt > 0) {
      session.date = session.latestTimestamp
        ? session.date
        : new Date(modifiedAt).toISOString().slice(0, 10);
    }
    sessions.push(session);
  }

  allTime.sessions = files.length;
  today.sessions = countSessionsInPeriod(sessions, todayStart, now);
  last7Days.sessions = countSessionsInPeriod(sessions, sevenDaysAgo, now);
  prior7Days.sessions = countSessionsInPeriod(sessions, fourteenDaysAgo, sevenDaysAgo - 1);
  sessions.sort((left, right) => right.modifiedAt - left.modifiedAt || right.sessionId.localeCompare(left.sessionId));

  return buildReport(allTime, today, last7Days, prior7Days, byTool, sessions);
}

function createPeriod(): StatsPeriod {
  return {
    sessions: 0,
    interventions: 0,
    tokensSaved: 0,
    averageTokensSavedPerIntervention: 0,
  };
}

function addToPeriod(period: StatsPeriod, tokensSaved: number): void {
  period.interventions++;
  period.tokensSaved += tokensSaved;
}

function countSessionsInPeriod(sessions: SessionSummary[], start: number, end: number): number {
  return sessions.filter((session) => {
    const timestamp = session.latestTimestamp ? Date.parse(session.latestTimestamp) : session.modifiedAt;
    return Number.isFinite(timestamp) && timestamp >= start && timestamp <= end && session.interventions > 0;
  }).length;
}

function createToolStats(): ToolStats {
  return {
    allTime: { interventions: 0, tokensSaved: 0 },
    last7Days: { interventions: 0, tokensSaved: 0 },
  };
}

function getOrCreateToolStats(byTool: Map<string, ToolStats>, toolName: string): ToolStats {
  const existing = byTool.get(toolName);
  if (existing) return existing;

  const created = createToolStats();
  byTool.set(toolName, created);
  return created;
}

function buildReport(
  allTime: StatsPeriod,
  today: StatsPeriod,
  last7Days: StatsPeriod,
  prior7Days: StatsPeriod,
  byTool: Map<string, ToolStats>,
  sessions: SessionSummary[]
): SessionStatsReport {
  allTime.averageTokensSavedPerIntervention = average(allTime.tokensSaved, allTime.interventions);
  today.averageTokensSavedPerIntervention = average(today.tokensSaved, today.interventions);
  last7Days.averageTokensSavedPerIntervention = average(last7Days.tokensSaved, last7Days.interventions);
  prior7Days.averageTokensSavedPerIntervention = average(prior7Days.tokensSaved, prior7Days.interventions);

  return {
    allTime,
    today,
    last7Days,
    prior7Days,
    byTool: Object.fromEntries([...byTool.entries()].sort(([left], [right]) => left.localeCompare(right))),
    sessions,
  };
}

function average(total: number, count: number): number {
  return count === 0 ? 0 : Number((total / count).toFixed(2));
}

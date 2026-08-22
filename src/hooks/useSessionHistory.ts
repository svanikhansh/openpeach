import { useEffect, useState } from 'react';
import { aggregateSessionStats, SessionStatsReport } from '../lib/session-stats.js';

export interface SessionHistoryState {
  report: SessionStatsReport | null;
  loading: boolean;
}

export function useSessionHistory(refreshToken = 0): SessionHistoryState {
  const [report, setReport] = useState<SessionStatsReport | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);

    const load = async () => {
      const nextReport = await aggregateSessionStats();
      if (!cancelled) {
        setReport(nextReport);
        setLoading(false);
      }
    };

    void load();
    const interval = setInterval(() => void load(), 5000);
    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, [refreshToken]);

  return { report, loading };
}

import React from 'react';
import { Box, Text } from 'ink';
import { Banner } from './Banner.js';
import { StatusLines } from './StatusLines.js';
import { SavingsTrend, History } from './History.js';
import { HelpPanel } from './HelpPanel.js';
import { SessionStatsReport } from '../lib/session-stats.js';
import { palette } from '../brand.js';

export type TabId = 'overview' | 'history' | 'help';

const TABS: Array<{ id: TabId; label: string }> = [
  { id: 'overview', label: 'Overview' },
  { id: 'history', label: 'History' },
  { id: 'help', label: 'Help' },
];

export function TabBar({ active }: { active: TabId }) {
  return (
    <Box>
      {TABS.map((tab) => (
        <Box
          key={tab.id}
          borderStyle="round"
          borderColor={tab.id === active ? palette.primary : palette.muted}
          paddingX={1}
          marginRight={1}
        >
          <Text color={tab.id === active ? palette.accent : palette.muted}>{tab.label}</Text>
        </Box>
      ))}
    </Box>
  );
}

export function TabContent({
  tab,
  report,
  loading = false,
  reveal = null,
}: {
  tab: TabId;
  report: SessionStatsReport | null;
  loading?: boolean;
  reveal?: number | null;
}) {
  if (tab === 'overview') {
    return (
      <Box flexDirection="column">
        <Banner reveal={reveal} />
        <StatusLines />
        <SavingsTrend report={report} loading={loading} />
      </Box>
    );
  }

  if (tab === 'history') {
    return <History report={report} loading={loading} />;
  }

  return <HelpPanel />;
}

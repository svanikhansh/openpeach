import { Command } from 'commander';
import { brand, icons, palette } from '../brand.js';
import { gumStyle } from '../lib/gum.js';
import {
  createLocalCredentials,
  readLocalCredentials,
  removeLocalCredentials,
} from '../lib/credentials.js';

export const loginCommand = new Command('login')
  .description('Create local placeholder credentials')
  .action(async () => {
    const credentials = await createLocalCredentials();
    console.log(gumStyle(`${icons.success} Local-only placeholder credentials created.`, palette.success, { bold: true }));
    console.log(gumStyle('  This is not real authentication and the token is not a security boundary.', palette.muted));
    console.log(gumStyle(`  Tier: ${credentials.tier}`, palette.muted));
    console.log(gumStyle(`  Created: ${credentials.createdAt}`, palette.muted));
  });

export const logoutCommand = new Command('logout')
  .description('Remove local placeholder credentials')
  .action(async () => {
    const removed = await removeLocalCredentials();
    console.log(removed
      ? gumStyle(`${icons.success} Local credentials removed.`, palette.success, { bold: true })
      : gumStyle(`${icons.warning} No local credentials found.`, palette.warning));
  });

export const whoamiCommand = new Command('whoami')
  .description('Show local placeholder credential status')
  .action(async () => {
    const credentials = await readLocalCredentials();
    if (!credentials) {
      console.log(gumStyle(`${icons.disconnected} Not logged in`, palette.muted));
      return;
    }

    console.log(gumStyle(`  Tier: ${credentials.tier}`, palette.muted));
    console.log(gumStyle(`  Created: ${credentials.createdAt}`, palette.muted));
  });

export const authCommandList = [loginCommand, logoutCommand, whoamiCommand];

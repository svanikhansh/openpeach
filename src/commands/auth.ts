import { Command } from 'commander';
import { brand } from '../brand.js';
import {
  createLocalCredentials,
  readLocalCredentials,
  removeLocalCredentials,
} from '../lib/credentials.js';

export const loginCommand = new Command('login')
  .description('Create local placeholder credentials')
  .action(async () => {
    const credentials = await createLocalCredentials();
    console.log(brand.success('Local-only placeholder credentials created.'));
    console.log(brand.indent('This is not real authentication and the token is not a security boundary.'));
    console.log(brand.indent(`Tier: ${credentials.tier}`));
    console.log(brand.indent(`Created: ${credentials.createdAt}`));
  });

export const logoutCommand = new Command('logout')
  .description('Remove local placeholder credentials')
  .action(async () => {
    const removed = await removeLocalCredentials();
    console.log(removed ? brand.success('Local credentials removed.') : brand.warning('No local credentials found.'));
  });

export const whoamiCommand = new Command('whoami')
  .description('Show local placeholder credential status')
  .action(async () => {
    const credentials = await readLocalCredentials();
    if (!credentials) {
      console.log(brand.disconnected('Not logged in'));
      return;
    }

    console.log(brand.muted(`Tier: ${credentials.tier}`));
    console.log(brand.muted(`Created: ${credentials.createdAt}`));
  });

export const authCommandList = [loginCommand, logoutCommand, whoamiCommand];

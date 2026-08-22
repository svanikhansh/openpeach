import { Command } from 'commander';
import {
  createLocalCredentials,
  readLocalCredentials,
  removeLocalCredentials,
} from '../lib/credentials.js';

export const loginCommand = new Command('login')
  .description('Create local placeholder credentials')
  .action(async () => {
    const credentials = await createLocalCredentials();
    console.log('Local-only placeholder credentials created.');
    console.log('This is not real authentication and the token is not a security boundary.');
    console.log(`Tier: ${credentials.tier}`);
    console.log(`Created: ${credentials.createdAt}`);
  });

export const logoutCommand = new Command('logout')
  .description('Remove local placeholder credentials')
  .action(async () => {
    const removed = await removeLocalCredentials();
    console.log(removed ? 'Local credentials removed.' : 'No local credentials found.');
  });

export const whoamiCommand = new Command('whoami')
  .description('Show local placeholder credential status')
  .action(async () => {
    const credentials = await readLocalCredentials();
    if (!credentials) {
      console.log('Not logged in');
      return;
    }

    console.log(`Tier: ${credentials.tier}`);
    console.log(`Created: ${credentials.createdAt}`);
  });

export const authCommandList = [loginCommand, logoutCommand, whoamiCommand];

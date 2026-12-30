import * as migration_20261230_184414_initial from './20261230_184414_initial';

export const migrations = [
  {
    up: migration_20261230_184414_initial.up,
    down: migration_20261230_184414_initial.down,
    name: '20261230_184414_initial'
  },
];

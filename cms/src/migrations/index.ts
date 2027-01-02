import * as migration_20261230_184414_initial from './20261230_184414_initial';
import * as migration_20270102_105612_site_pages from './20270102_105612_site_pages';

export const migrations = [
  {
    up: migration_20261230_184414_initial.up,
    down: migration_20261230_184414_initial.down,
    name: '20261230_184414_initial',
  },
  {
    up: migration_20270102_105612_site_pages.up,
    down: migration_20270102_105612_site_pages.down,
    name: '20270102_105612_site_pages'
  },
];

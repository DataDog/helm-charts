// Unit tests for chart-release-notes.js
// Run with: node --test .github/scripts/chart-release-notes.test.js

const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { parseVersion } = require('./chart-version-utils');
const {
  compareVersions,
  isReleaseCandidateBump,
  findPreviousTag,
  changelogSections,
  pullNumbersFromSubjects,
  filterGeneratedNotes,
  releaseDescription,
  buildReleaseBody,
  updateChartReleaseNotes,
  updateReleaseNotes,
} = require('./chart-release-notes');

const cmp = (a, b) => compareVersions(parseVersion(a), parseVersion(b));

// ---------------------------------------------------------------------------
// compareVersions
// ---------------------------------------------------------------------------

test('compareVersions: orders core versions numerically', () => {
  assert.equal(cmp('2.10.0', '2.9.0'), 1);
  assert.equal(cmp('2.9.0', '2.10.0'), -1);
  assert.equal(cmp('2.9.0', '2.9.0'), 0);
});

test('compareVersions: pre-release sorts before its release', () => {
  assert.equal(cmp('2.33.0-dev.4', '2.33.0'), -1);
  assert.equal(cmp('2.33.0', '2.33.0-dev.4'), 1);
});

test('compareVersions: pre-release numbers compare numerically', () => {
  assert.equal(cmp('2.33.0-dev.10', '2.33.0-dev.9'), 1);
});

test('compareVersions: ignores v prefix', () => {
  assert.equal(cmp('v0.3.3', '0.3.2'), 1);
  assert.equal(cmp('v0.3.2', '0.3.2'), 0);
});

// ---------------------------------------------------------------------------
// isReleaseCandidateBump
// ---------------------------------------------------------------------------

test('isReleaseCandidateBump: release automation wording', () => {
  for (const text of [
    'Update Datadog Operator chart for 1.32.0-rc.3.',
    'Update Datadog Operator image tag to 1.26.0-rc.1.',
    'Update CRDs from Datadog Operator v1.32.0-rc.1 release candidate tag.',
    'Bump Operator image tag to 1.33.0-rc.1.',
    '[datadog-operator] Update for operator v1.32.0-rc.3',
    '[datadog/datadog-crds] Update from operator 1.20.0-rc1',
  ]) {
    assert.equal(isReleaseCandidateBump(text), true, text);
  }
});

test('isReleaseCandidateBump: final bumps and contributions are kept', () => {
  for (const text of [
    'Update Datadog Operator chart for 1.32.0.',
    '[datadog-operator] Update for operator v1.32.0',
    'Add `statePolling.enabled` on Operator 1.33.0-rc.1 and later.',
    'feat(datadog-operator): enable Linux ADP default for all sites',
  ]) {
    assert.equal(isReleaseCandidateBump(text), false, text);
  }
});

// ---------------------------------------------------------------------------
// findPreviousTag
// ---------------------------------------------------------------------------

const operatorTags = [
  'datadog-operator-2.31.0',
  'datadog-operator-2.32.0-dev.5',
  'datadog-operator-2.32.0-dev.6',
  'datadog-operator-2.32.0',
  'datadog-operator-2.33.0-dev.1',
  'datadog-operator-2.33.0-dev.4',
  'datadog-operator-2.33.0',
  'datadog-operator-2.34.0-dev.1',
  'datadog-crds-2.26.0',
  'datadog-3.275.1',
];

test('findPreviousTag: stable release skips its dev tags', () => {
  assert.equal(findPreviousTag(operatorTags, 'datadog-operator', '2.33.0'), 'datadog-operator-2.32.0');
});

test('findPreviousTag: dev release uses the previous tag of any kind', () => {
  assert.equal(findPreviousTag(operatorTags, 'datadog-operator', '2.33.0-dev.4'), 'datadog-operator-2.33.0-dev.1');
  assert.equal(findPreviousTag(operatorTags, 'datadog-operator', '2.33.0-dev.1'), 'datadog-operator-2.32.0');
});

test('findPreviousTag: ignores charts whose name extends the chart name', () => {
  const tags = ['datadog-3.275.0', 'datadog-operator-9.0.0', 'datadog-crds-9.0.0'];
  assert.equal(findPreviousTag(tags, 'datadog', '3.276.0'), 'datadog-3.275.0');
});

test('findPreviousTag: no earlier release', () => {
  assert.equal(findPreviousTag(operatorTags, 'datadog-operator', '2.31.0'), null);
  assert.equal(findPreviousTag([], 'cloudprem', '0.1.0'), null);
});

test('findPreviousTag: v-prefixed tags', () => {
  const tags = ['extendeddaemonset-v0.3.2', 'extendeddaemonset-0.3.1'];
  assert.equal(findPreviousTag(tags, 'extendeddaemonset', 'v0.3.3'), 'extendeddaemonset-v0.3.2');
});

// ---------------------------------------------------------------------------
// changelogSections
// ---------------------------------------------------------------------------

const operatorChangelog = `# Changelog

## 2.34.0-dev.1

* Update Datadog Operator chart for 1.33.0-rc.1.

## 2.33.0

* Update Datadog Operator chart for 1.32.0.

## 2.33.0-dev.4

* feat(datadog-operator): enable Linux ADP default for all sites.

## 2.33.0-dev.3

* Update Datadog Operator chart for 1.32.0-rc.4.

## 2.33.0-dev.1

Re-applies the \`2.32.0-dev.*\` changes:

* Update Datadog Operator chart for 1.32.0-rc.2.
* Remove duplicate rule.

## 2.32.0

* feat(datadog-operator): enable Linux ADP default for AP1 and AP2.

## 2.32.0-dev.6

* Temporarily revert.
`;

test('changelogSections: stable release rolls up its dev sections', () => {
  assert.equal(changelogSections(operatorChangelog, '2.32.0', '2.33.0'), `### 2.33.0

* Update Datadog Operator chart for 1.32.0.

### 2.33.0-dev.4

* feat(datadog-operator): enable Linux ADP default for all sites.

### 2.33.0-dev.1

Re-applies the \`2.32.0-dev.*\` changes:

* Remove duplicate rule.`);
});

test('changelogSections: dev release only gets its own section', () => {
  assert.equal(changelogSections(operatorChangelog, '2.33.0-dev.3', '2.33.0-dev.4'),
    '### 2.33.0-dev.4\n\n* feat(datadog-operator): enable Linux ADP default for all sites.');
});

test('changelogSections: a section with only a release-candidate bump is dropped', () => {
  assert.equal(changelogSections(operatorChangelog, '2.33.0', '2.34.0-dev.1'), '');
});

test('changelogSections: unparseable headings end a section and are skipped', () => {
  const changelog = '## 1.1.0\n\n* a\n\n## Unreleased\n\n* b\n\n## 1.0.0 (deprecated)\n\n* c\n';
  assert.equal(changelogSections(changelog, '0.9.0', '1.1.0'), '### 1.1.0\n\n* a\n\n### 1.0.0 (deprecated)\n\n* c');
});

test('changelogSections: no matching sections', () => {
  assert.equal(changelogSections(operatorChangelog, '2.40.0', '2.41.0'), '');
});

// ---------------------------------------------------------------------------
// pullNumbersFromSubjects
// ---------------------------------------------------------------------------

test('pullNumbersFromSubjects: squash and merge commits', () => {
  const numbers = pullNumbersFromSubjects([
    'chore(operator): release-operator.sh for v1.32.0 (#3094)',
    'Merge pull request #3001 from DataDog/branch',
    'fix: mention (#12) in the middle of a title',
    'direct push without PR',
  ]);
  assert.deepEqual([...numbers].sort(), [3001, 3094]);
});

// ---------------------------------------------------------------------------
// filterGeneratedNotes
// ---------------------------------------------------------------------------

const generated = `## What's Changed
* chore(datadog-operator): re-apply by @a in https://github.com/DataDog/helm-charts/pull/3054
* [datadog] Unrelated by @b in https://github.com/DataDog/helm-charts/pull/3050
* [datadog-operator] Update for operator v1.32.0-rc.4 by @bot in https://github.com/DataDog/helm-charts/pull/3075
* [datadog-operator] Update for operator v1.32.0 by @bot in https://github.com/DataDog/helm-charts/pull/3094

## New Contributors
* @c made their first contribution in https://github.com/DataDog/helm-charts/pull/3009

**Full Changelog**: https://github.com/DataDog/helm-charts/compare/datadog-operator-2.32.0...datadog-operator-2.33.0`;

test('filterGeneratedNotes: keeps only the chart PRs and the compare link', () => {
  assert.equal(filterGeneratedNotes(generated, new Set([3054, 3075, 3094])), `## What's Changed
* chore(datadog-operator): re-apply by @a in https://github.com/DataDog/helm-charts/pull/3054
* [datadog-operator] Update for operator v1.32.0 by @bot in https://github.com/DataDog/helm-charts/pull/3094

**Full Changelog**: https://github.com/DataDog/helm-charts/compare/datadog-operator-2.32.0...datadog-operator-2.33.0`);
});

test('filterGeneratedNotes: keeps new contributors whose PR touched the chart', () => {
  assert.match(filterGeneratedNotes(generated, new Set([3009])), /## New Contributors\n\* @c made/);
});

test('filterGeneratedNotes: no matching PRs leaves only the compare link', () => {
  assert.equal(filterGeneratedNotes(generated, new Set()),
    '**Full Changelog**: https://github.com/DataDog/helm-charts/compare/datadog-operator-2.32.0...datadog-operator-2.33.0');
});

// ---------------------------------------------------------------------------
// releaseDescription / buildReleaseBody
// ---------------------------------------------------------------------------

test('releaseDescription: text before the generated notes', () => {
  assert.equal(releaseDescription(`Datadog Operator\n\n${generated}`), 'Datadog Operator');
  assert.equal(releaseDescription('Datadog Operator\n\n## Changelog\n\n### 1.0.0'), 'Datadog Operator');
  assert.equal(releaseDescription('Datadog Operator'), 'Datadog Operator');
  assert.equal(releaseDescription(null), '');
});

test('buildReleaseBody: skips empty parts', () => {
  assert.equal(buildReleaseBody({ description: 'D', changelog: '### 1.0.0\n\n* a', notes: '' }),
    'D\n\n## Changelog\n\n### 1.0.0\n\n* a\n');
});

// ---------------------------------------------------------------------------
// updateChartReleaseNotes
// ---------------------------------------------------------------------------

function makeRepo() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'chart-release-notes-'));
  const run = (...args) => execFileSync('git', ['-c', 'tag.gpgSign=false', '-c', 'commit.gpgSign=false', ...args], { cwd: dir, encoding: 'utf8' }).trim();
  const commit = (subject, files) => {
    for (const [file, content] of Object.entries(files)) {
      fs.mkdirSync(path.dirname(path.join(dir, file)), { recursive: true });
      fs.writeFileSync(path.join(dir, file), content);
    }
    run('add', '-A');
    run('-c', 'user.name=t', '-c', 'user.email=t@t', 'commit', '-q', '-m', subject);
    return run('rev-parse', 'HEAD');
  };
  run('init', '-q');
  return { dir, run, commit };
}

function fakeGithub({ release, generatedBody }) {
  const calls = { generate: [], update: [] };
  return {
    calls,
    rest: {
      repos: {
        getReleaseByTag: async ({ tag }) => {
          if (!release || release.tag !== tag) {
            const err = new Error('Not Found');
            err.status = 404;
            throw err;
          }
          return { data: release };
        },
        generateReleaseNotes: async params => {
          calls.generate.push(params);
          return { data: { body: generatedBody } };
        },
        updateRelease: async params => {
          calls.update.push(params);
          return { data: {} };
        },
      },
    },
  };
}

const core = { info: () => {} };

test('updateChartReleaseNotes: rolls up dev changes since the previous stable release', async () => {
  const { dir, run, commit } = makeRepo();
  const chart = (version, changelog) => ({
    'charts/datadog-operator/Chart.yaml': `apiVersion: v2\nname: datadog-operator\nversion: ${version}\n`,
    'charts/datadog-operator/CHANGELOG.md': `# Changelog\n\n${changelog}`,
  });
  commit('[datadog-operator] 2.32.0 (#1)', chart('2.32.0', '## 2.32.0\n\n* old\n'));
  run('tag', 'datadog-operator-2.32.0');
  commit('[datadog-operator] dev.1 (#2)', chart('2.33.0-dev.1', '## 2.33.0-dev.1\n\n* rc\n\n## 2.32.0\n\n* old\n'));
  run('tag', 'datadog-operator-2.33.0-dev.1');
  commit('[datadog] unrelated (#3)', { 'charts/datadog/Chart.yaml': 'name: datadog\nversion: 3.0.0\n' });
  const sha = commit('[datadog-operator] 2.33.0 (#4)',
    chart('2.33.0', '## 2.33.0\n\n* final\n\n## 2.33.0-dev.1\n\n* rc\n\n## 2.32.0\n\n* old\n'));

  const github = fakeGithub({
    release: { id: 7, tag: 'datadog-operator-2.33.0', target_commitish: sha, body: 'Datadog Operator\n\n## What\'s Changed\n* x' },
    generatedBody: [
      '## What\'s Changed',
      '* dev.1 by @a in https://github.com/DataDog/helm-charts/pull/2',
      '* unrelated by @b in https://github.com/DataDog/helm-charts/pull/3',
      '* 2.33.0 by @c in https://github.com/DataDog/helm-charts/pull/4',
      '',
      '**Full Changelog**: https://github.com/DataDog/helm-charts/compare/datadog-operator-2.32.0...datadog-operator-2.33.0',
    ].join('\n'),
  });
  const context = { repo: { owner: 'DataDog', repo: 'helm-charts' }, sha };

  await updateChartReleaseNotes({ github, context, core, chartDir: 'charts/datadog-operator', cwd: dir });

  assert.deepEqual(github.calls.generate, [{
    owner: 'DataDog', repo: 'helm-charts', tag_name: 'datadog-operator-2.33.0', previous_tag_name: 'datadog-operator-2.32.0',
  }]);
  assert.equal(github.calls.update.length, 1);
  assert.equal(github.calls.update[0].release_id, 7);
  assert.equal(github.calls.update[0].body, `Datadog Operator

## Changelog

### 2.33.0

* final

### 2.33.0-dev.1

* rc

## What's Changed
* dev.1 by @a in https://github.com/DataDog/helm-charts/pull/2
* 2.33.0 by @c in https://github.com/DataDog/helm-charts/pull/4

**Full Changelog**: https://github.com/DataDog/helm-charts/compare/datadog-operator-2.32.0...datadog-operator-2.33.0
`);
});

test('updateChartReleaseNotes: leaves a release created by an earlier push unchanged', async () => {
  const { dir, commit } = makeRepo();
  const sha = commit('c (#1)', { 'charts/cloudprem/Chart.yaml': 'name: cloudprem\nversion: 0.2.0\n' });
  const github = fakeGithub({ release: { id: 1, tag: 'cloudprem-0.2.0', target_commitish: 'other', body: '' }, generatedBody: '' });
  await updateChartReleaseNotes({ github, context: { repo: { owner: 'o', repo: 'r' }, sha }, core, chartDir: 'charts/cloudprem', cwd: dir });
  assert.equal(github.calls.update.length, 0);
});

test('updateChartReleaseNotes: missing release or first release is a no-op', async () => {
  const { dir, commit } = makeRepo();
  const sha = commit('c (#1)', { 'charts/cloudprem/Chart.yaml': 'name: cloudprem\nversion: 0.2.0\n' });
  const context = { repo: { owner: 'o', repo: 'r' }, sha };

  const missing = fakeGithub({ release: null, generatedBody: '' });
  await updateChartReleaseNotes({ github: missing, context, core, chartDir: 'charts/cloudprem', cwd: dir });
  assert.equal(missing.calls.update.length, 0);

  const first = fakeGithub({ release: { id: 1, tag: 'cloudprem-0.2.0', target_commitish: sha, body: '' }, generatedBody: '' });
  await updateChartReleaseNotes({ github: first, context, core, chartDir: 'charts/cloudprem', cwd: dir });
  assert.equal(first.calls.update.length, 0);
});

test('updateReleaseNotes: reports every chart that failed', async () => {
  const warnings = [];
  let failedMessage = null;
  const reporter = { info: () => {}, warning: m => warnings.push(m), setFailed: m => { failedMessage = m; } };
  const github = fakeGithub({ release: null, generatedBody: '' });
  const context = { repo: { owner: 'o', repo: 'r' }, sha: 'abc' };

  await updateReleaseNotes({ github, context, core: reporter, changedCharts: '' });
  assert.equal(failedMessage, null);

  await updateReleaseNotes({ github, context, core: reporter, changedCharts: 'charts/missing-a,charts/missing-b' });
  assert.equal(warnings.length, 2);
  assert.equal(failedMessage, 'Release notes not updated for charts/missing-a, charts/missing-b');
});

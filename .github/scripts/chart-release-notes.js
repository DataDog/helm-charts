// Rewrites a chart's release notes after chart-releaser creates the release.
// GitHub's generated notes compare against the previous release of any chart in the
// repo, which drops a stable release's -dev.N changes and can list other charts' PRs.

const fs = require('node:fs');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const { parseVersion, extractVersionFromChart } = require('./chart-version-utils');

function tryParseVersion(str) {
  try {
    return parseVersion(str);
  } catch {
    return null;
  }
}

function comparePrerelease(a, b) {
  if (a === b) return 0;
  if (!a) return 1;
  if (!b) return -1;
  const ai = a.split('.');
  const bi = b.split('.');
  for (let i = 0; i < Math.max(ai.length, bi.length); i++) {
    if (ai[i] === undefined) return -1;
    if (bi[i] === undefined) return 1;
    const an = /^\d+$/.test(ai[i]);
    const bn = /^\d+$/.test(bi[i]);
    if (an && bn) {
      const diff = parseInt(ai[i], 10) - parseInt(bi[i], 10);
      if (diff !== 0) return Math.sign(diff);
    } else if (an !== bn) {
      return an ? -1 : 1;
    } else if (ai[i] !== bi[i]) {
      return ai[i] < bi[i] ? -1 : 1;
    }
  }
  return 0;
}

// Semver precedence of two parsed versions, ignoring any 'v' prefix.
function compareVersions(a, b) {
  return Math.sign(a.major - b.major) || Math.sign(a.minor - b.minor) ||
    Math.sign(a.patch - b.patch) || comparePrerelease(a.prerelease, b.prerelease);
}

// Previous release tag of the same chart. A stable release skips pre-release tags so
// that its notes cover the whole pre-release series.
function findPreviousTag(tags, chartName, version) {
  const current = parseVersion(version);
  const prefix = `${chartName}-`;
  let best = null;
  for (const tag of tags) {
    if (!tag.startsWith(prefix)) continue;
    // Anchored parse: 'datadog-operator-2.0.0' is not a 'datadog' tag.
    const parsed = tryParseVersion(tag.slice(prefix.length));
    if (!parsed) continue;
    if (!current.prerelease && parsed.prerelease) continue;
    if (compareVersions(parsed, current) >= 0) continue;
    if (!best || compareVersions(parsed, best.parsed) > 0) best = { tag, parsed };
  }
  return best ? best.tag : null;
}

// Operator release-candidate bumps made by the release automation, e.g. "Update Datadog
// Operator chart for 1.32.0-rc.3." or "[datadog-crds] Update for operator v1.32.0-rc.3".
function isReleaseCandidateBump(text) {
  return /^(\[[^\]]*\]\s*)*(update|bump)\b.*\bv?\d+\.\d+\.\d+-rc\.?\d+\b/i.test(text.trim());
}

// CHANGELOG.md sections for versions in (previous, current], in file order, without
// release-candidate bump bullets. Sections left empty are dropped.
function changelogSections(changelog, previousVersion, currentVersion) {
  const previous = parseVersion(previousVersion);
  const current = parseVersion(currentVersion);
  const sections = [];
  let section = null;
  for (const line of changelog.split('\n')) {
    const heading = line.match(/^## (v?\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?)\b/);
    if (heading || line.startsWith('## ')) {
      const parsed = heading ? tryParseVersion(heading[1]) : null;
      const included = parsed && compareVersions(parsed, previous) > 0 && compareVersions(parsed, current) <= 0;
      section = included ? { heading: line.slice(3).trim(), lines: [] } : null;
      if (section) sections.push(section);
    } else if (section) {
      section.lines.push(line);
    }
  }
  return sections
    .map(({ heading, lines }) => ({
      heading,
      text: lines.filter(line => !(line.startsWith('* ') && isReleaseCandidateBump(line.slice(2)))).join('\n').trim(),
    }))
    .filter(({ text }) => text)
    .map(({ heading, text }) => `### ${heading}\n\n${text}`)
    .join('\n\n');
}

// PR numbers referenced by squash-merge ("title (#123)") or merge-commit subjects.
function pullNumbersFromSubjects(subjects) {
  const numbers = new Set();
  for (const subject of subjects) {
    const m = subject.match(/\(#(\d+)\)\s*$/) || subject.match(/^Merge pull request #(\d+)\b/);
    if (m) numbers.add(Number(m[1]));
  }
  return numbers;
}

// Keep only the bullets of GitHub's generated notes that link to one of the given PRs
// and aren't release-candidate bumps, dropping headings left empty, but keep the
// "Full Changelog" compare link.
function filterGeneratedNotes(notes, pullNumbers) {
  const blocks = [];
  let block = { heading: null, lines: [] };
  for (const line of notes.split('\n')) {
    if (line.startsWith('## ')) {
      blocks.push(block);
      block = { heading: line, lines: [] };
    } else {
      block.lines.push(line);
    }
  }
  blocks.push(block);

  const out = [];
  let fullChangelog = null;
  for (const { heading, lines } of blocks) {
    const kept = [];
    for (const line of lines) {
      if (line.startsWith('**Full Changelog**')) {
        fullChangelog = line;
      } else if (line.startsWith('* ')) {
        const m = line.match(/\/pull\/(\d+)\s*$/);
        const title = line.slice(2).replace(/ by @\S+ in \S+\s*$/, '');
        if (m && pullNumbers.has(Number(m[1])) && !isReleaseCandidateBump(title)) kept.push(line);
      }
    }
    if (heading && kept.length > 0) out.push(`${heading}\n${kept.join('\n')}`);
  }
  if (fullChangelog) out.push(fullChangelog);
  return out.join('\n\n');
}

// The part of the release body chart-releaser takes from the chart description,
// i.e. everything before the generated notes (or before our own sections on a re-run).
function releaseDescription(body) {
  const lines = (body || '').split('\n');
  const end = lines.findIndex(line => line.startsWith('## ') || line.startsWith('**Full Changelog**'));
  return (end === -1 ? lines : lines.slice(0, end)).join('\n').trim();
}

function buildReleaseBody({ description, changelog, notes }) {
  const parts = [];
  if (description) parts.push(description);
  if (changelog) parts.push(`## Changelog\n\n${changelog}`);
  if (notes) parts.push(notes);
  return `${parts.join('\n\n')}\n`;
}

function git(args, cwd) {
  return execFileSync('git', args, { cwd, encoding: 'utf8' });
}

function readChart(chartDir, cwd) {
  const content = fs.readFileSync(path.join(cwd, chartDir, 'Chart.yaml'), 'utf8');
  const name = content.match(/^name:\s*["']?([^"'\s]+)/m)?.[1];
  const version = extractVersionFromChart(content);
  if (!name || !version) throw new Error(`Cannot read name and version from ${chartDir}/Chart.yaml`);
  return { name, version };
}

async function updateChartReleaseNotes({ github, context, core, chartDir, cwd = process.cwd() }) {
  const { owner, repo } = context.repo;
  const { name, version } = readChart(chartDir, cwd);
  const tag = `${name}-${version}`;

  let release;
  try {
    ({ data: release } = await github.rest.repos.getReleaseByTag({ owner, repo, tag }));
  } catch (err) {
    if (err.status === 404) {
      core.info(`No release ${tag}; nothing to update`);
      return;
    }
    throw err;
  }
  // chart-releaser skips existing releases, so only rewrite notes for a release this
  // push created; a later docs-only push must not overwrite them.
  if (release.target_commitish !== context.sha) {
    core.info(`Release ${tag} was created for ${release.target_commitish}, not ${context.sha}; leaving it unchanged`);
    return;
  }

  const tags = git(['tag', '--list', `${name}-*`], cwd).split('\n').filter(Boolean);
  const previousTag = findPreviousTag(tags, name, version);
  if (!previousTag) {
    core.info(`No previous release of ${name} before ${version}; keeping generated notes`);
    return;
  }
  const previousVersion = previousTag.slice(name.length + 1);

  const changelogPath = path.join(cwd, chartDir, 'CHANGELOG.md');
  const changelog = fs.existsSync(changelogPath)
    ? changelogSections(fs.readFileSync(changelogPath, 'utf8'), previousVersion, version)
    : '';

  const subjects = git(['log', '--format=%s', `${previousTag}..${context.sha}`, '--', chartDir], cwd)
    .split('\n').filter(Boolean);
  const { data: generated } = await github.rest.repos.generateReleaseNotes({
    owner,
    repo,
    tag_name: tag,
    previous_tag_name: previousTag,
  });
  const notes = filterGeneratedNotes(generated.body, pullNumbersFromSubjects(subjects));

  const body = buildReleaseBody({ description: releaseDescription(release.body), changelog, notes });
  await github.rest.repos.updateRelease({ owner, repo, release_id: release.id, body });
  core.info(`Updated release notes for ${tag} (compared against ${previousTag})`);
}

// changedCharts: the comma-separated changed_charts output of chart-releaser-action.
async function updateReleaseNotes({ github, context, core, changedCharts }) {
  const failed = [];
  for (const chartDir of (changedCharts || '').split(',').map(s => s.trim()).filter(Boolean)) {
    try {
      await updateChartReleaseNotes({ github, context, core, chartDir });
    } catch (err) {
      core.warning(`Could not update release notes for ${chartDir}: ${err.message}`);
      failed.push(chartDir);
    }
  }
  if (failed.length > 0) core.setFailed(`Release notes not updated for ${failed.join(', ')}`);
}

module.exports = {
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
};

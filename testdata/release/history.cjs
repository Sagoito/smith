// Run with the same release-please package as the pinned action. No network.
const assert = require('node:assert/strict')
const fs = require('node:fs')
const {Manifest} = require('release-please')
const config = JSON.parse(fs.readFileSync('release-please-config.json'))

async function proposal(previous, message) {
  const github = {
    repository: {owner: 'example', repo: 'sample', defaultBranch: 'main'},
    getFileJson: async path => path === 'release-please-config.json' ? config : {'.': previous},
    async *tagIterator() {},
    async *releaseIterator() {
      if (previous !== '0.0.0') yield {sha: 'abc1234', tagName: 'v'+previous}
    },
    async *mergeCommitIterator() {
      yield {sha: '123abcd', message, files: ['main.go']}
      yield {sha: previous === '0.0.0' ? config['bootstrap-sha'] : 'abc1234', message: 'feat: old', files: ['main.go']}
    }
  }
  const manifest = await Manifest.fromManifest(github, 'main')
  return manifest.buildPullRequests()
}

async function check() {
  for (const [previous, message, next] of [
    ['0.0.0', 'feat: identify builds', '0.1.0'],
    ['0.1.0', 'fix: handle missing identity', '0.1.1']
  ]) {
    const proposals = await proposal(previous, message)
    assert.equal(proposals.length, 1)
    const [pr] = proposals
    console.log(pr.headRefName, String(pr.title), pr.updates.map(u => u.path))
    const changelog = pr.updates.find(u => u.path === 'CHANGELOG.md').updater.updateContent('')
    assert.ok(changelog.includes(next) && changelog.includes(message.split(': ')[1]))
    const manifest = pr.updates.find(u => u.path === '.release-please-manifest.json')
    assert.deepEqual(JSON.parse(manifest.updater.updateContent('{}')), {'.': next})
    assert.equal(pr.headRefName, 'release-please--branches--main')
    assert.equal(String(pr.title), 'chore(main): release '+next)
    assert.ok(pr.updates.some(u => u.path === '.release-please-manifest.json'))
    assert.ok(!String(pr.body).includes('old'))
  }
  assert.equal((await proposal('0.1.1', 'docs: explain builds')).length, 0)
}
check().catch(error => { console.error(error); process.exitCode = 1 })

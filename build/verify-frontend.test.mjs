import assert from 'node:assert/strict'
import {mkdirSync, mkdtempSync, rmSync, writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {join} from 'node:path'
import test from 'node:test'
import {verifyFrontend} from './verify-frontend.mjs'

test('a valid index alone cannot pass the Docker frontend check', t => {
	const dist = mkdtempSync(join(tmpdir(), 'vikunja-dist-'))
	t.after(() => rmSync(dist, {recursive: true, force: true}))
	const index = '<script type="module" src="/assets/app.js"></script>'
	const shell = 'dist/index.html\0' + index
	writeFileSync(join(dist, 'index.html'), index)
	assert.throws(() => verifyFrontend(Buffer.from(shell), dist), /referenced by index.html: assets\/app.js/)

	mkdirSync(join(dist, 'assets'))
	writeFileSync(join(dist, 'assets/app.js'), '')
	assert.throws(() => verifyFrontend(Buffer.from(shell), dist), /Empty frontend script/)
	writeFileSync(join(dist, 'assets/app.js'), 'app()')
	const binary = Buffer.from(shell + '\0dist/assets/app.js\0app()')
	verifyFrontend(binary, dist)
	assert.throws(() => verifyFrontend(Buffer.from(shell), dist), /embedded file: assets\/app.js/)
	writeFileSync(join(dist, 'assets/app.js'), 'newApp()')
	assert.throws(() => verifyFrontend(binary, dist), /embedded file: assets\/app.js/)
})

test('rejects a placeholder index and missing lazy chunks', t => {
	const dist = mkdtempSync(join(tmpdir(), 'vikunja-dist-'))
	t.after(() => rmSync(dist, {recursive: true, force: true}))
	writeFileSync(join(dist, 'index.html'), '')
	assert.throws(() => verifyFrontend(Buffer.alloc(0), dist), /No Vite entry script/)

	const index = '<script type="module" src="/assets/app.js"></script>'
	writeFileSync(join(dist, 'index.html'), index)
	mkdirSync(join(dist, 'assets'))
	writeFileSync(join(dist, 'assets/app.js'), 'app()')
	writeFileSync(join(dist, 'assets/_lazy.js'), 'lazy()')
	const binary = Buffer.from('dist/index.html\0' + index + '\0dist/assets/app.js\0app()')
	assert.throws(() => verifyFrontend(binary, dist), /embedded file: assets\/_lazy.js/)
})

import {readFileSync, readdirSync} from 'node:fs'
import {join, relative} from 'node:path'

// Go embeds the paths and uncompressed contents of embed.FS. Check the linked
// binary against Vite's original output without executing a foreign architecture.
export function verifyFrontend(binary, dist) {
	const index = readFileSync(join(dist, 'index.html'), 'utf8')
	if (!/<script\b[^>]*\bsrc=["']\/assets\/[^"']+\.js["']/.test(index)) {
		throw new Error('No Vite entry script in index.html')
	}

	const files = readdirSync(dist, {recursive: true, withFileTypes: true})
		.filter(entry => entry.isFile())
		.map(entry => relative(dist, join(entry.parentPath, entry.name)))
	for (const [, path] of index.matchAll(/(?:src|href)=["']\/(assets\/[^"']+)["']/g)) {
		if (!files.includes(path)) {
			throw new Error(`Missing frontend file referenced by index.html: ${path}`)
		}
	}

	for (const path of files) {
		const data = readFileSync(join(dist, path))
		if (path.endsWith('.js') && data.length === 0) {
			throw new Error(`Empty frontend script: ${path}`)
		}
		if (!binary.includes('dist/' + path) || !binary.includes(data)) {
			throw new Error(`Missing or stale embedded file: ${path}`)
		}
	}
}

if (import.meta.main) {
	verifyFrontend(readFileSync(process.argv[2]), process.argv[3])
}

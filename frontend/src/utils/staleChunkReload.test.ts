import assert from 'node:assert/strict'
import { test } from 'node:test'

import { isStaleChunkError } from './staleChunkReload.ts'

test('recognises a chunk that no longer exists after a deployment', () => {
  assert.equal(isStaleChunkError(new TypeError('Failed to fetch dynamically imported module: https://app/assets/x.js')), true)
  assert.equal(isStaleChunkError(new TypeError('Importing a module script failed.')), true)
  assert.equal(isStaleChunkError(new Error('Unable to preload CSS for /assets/y.css')), true)
})

test('leaves other errors alone', () => {
  assert.equal(isStaleChunkError(new Error('Network Error')), false)
  assert.equal(isStaleChunkError(undefined), false)
})

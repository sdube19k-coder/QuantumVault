const crypto = require('node:crypto')
const raw = Buffer.from(process.argv[2], 'hex')
const key = crypto.createPublicKey({
  format: 'der', type: 'spki',
  key: Buffer.concat([Buffer.from('308207b2300b0609608648016503040312038207a100','hex'), raw])
})
const id = crypto.createHash('sha256').update(raw).digest('hex')
const parts = [Buffer.from('QUANTUMVAULT/TX/V1\0')]
for (const field of ['dev','alice','bob',id,'ML-DSA-65']) {
  const size = Buffer.alloc(2)
  size.writeUInt16BE(field.length)
  parts.push(size, Buffer.from(field))
}
for (const n of [25n,2n,1n,50n]) {
  const value = Buffer.alloc(8)
  value.writeBigUInt64BE(n)
  parts.push(value)
}
if (!crypto.verify(null, Buffer.concat(parts), key, Buffer.from(process.argv[3],'hex'))) process.exit(1)

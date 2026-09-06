/**
 * API Key MLE：浏览器端生成加密密钥对（私钥永不上传）。
 * - RSA：RSA-OAEP-256 + A256GCM（默认）
 * - EC：P-256 → ECDH-ES+A256KW + A256GCM
 */

export const MLE_ALG_RSA = 'RSA-OAEP-256'
export const MLE_ALG_ECDH = 'ECDH-ES+A256KW'

function bufToBase64Url(buf) {
  const bytes = buf instanceof ArrayBuffer ? new Uint8Array(buf) : buf
  let s = ''
  for (let i = 0; i < bytes.length; i += 1) s += String.fromCharCode(bytes[i])
  return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function spkiToPem(spkiBuf) {
  const b64 = btoa(String.fromCharCode(...new Uint8Array(spkiBuf)))
  const lines = b64.match(/.{1,64}/g) || []
  return `-----BEGIN PUBLIC KEY-----\n${lines.join('\n')}\n-----END PUBLIC KEY-----\n`
}

function pkcs8ToPem(pkcs8Buf) {
  const b64 = btoa(String.fromCharCode(...new Uint8Array(pkcs8Buf)))
  const lines = b64.match(/.{1,64}/g) || []
  return `-----BEGIN PRIVATE KEY-----\n${lines.join('\n')}\n-----END PRIVATE KEY-----\n`
}

/**
 * @param {'RSA-OAEP-256'|'ECDH-ES+A256KW'} [alg]
 * @returns {Promise<{ alg: string, publicJwk: object, publicJwkJson: string, privatePem: string, publicPem: string }>}
 */
export async function generateMleKeyPair(alg = MLE_ALG_RSA) {
  const useEcdh = alg === MLE_ALG_ECDH
  let keyPair
  if (useEcdh) {
    keyPair = await crypto.subtle.generateKey(
      { name: 'ECDH', namedCurve: 'P-256' },
      true,
      ['deriveBits'],
    )
  } else {
    keyPair = await crypto.subtle.generateKey(
      {
        name: 'RSA-OAEP',
        modulusLength: 2048,
        publicExponent: new Uint8Array([1, 0, 1]),
        hash: 'SHA-256',
      },
      true,
      ['encrypt', 'decrypt'],
    )
  }

  const publicJwk = await crypto.subtle.exportKey('jwk', keyPair.publicKey)
  publicJwk.alg = useEcdh ? MLE_ALG_ECDH : MLE_ALG_RSA
  publicJwk.use = 'enc'
  delete publicJwk.key_ops
  const publicJwkJson = JSON.stringify(publicJwk)

  const spki = await crypto.subtle.exportKey('spki', keyPair.publicKey)
  const pkcs8 = await crypto.subtle.exportKey('pkcs8', keyPair.privateKey)

  return {
    alg: publicJwk.alg,
    publicJwk,
    publicJwkJson,
    privatePem: pkcs8ToPem(pkcs8),
    publicPem: spkiToPem(spki),
  }
}

export function downloadTextFile(filename, content, mime = 'application/x-pem-file') {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.rel = 'noopener'
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

export { bufToBase64Url }

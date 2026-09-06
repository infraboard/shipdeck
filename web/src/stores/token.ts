import { useStorage } from '@vueuse/core'
import type { RemovableRef } from '@vueuse/core'

export interface Token {
  access_token?: string
  [key: string]: unknown
}

const token: RemovableRef<Token> = useStorage('token', {}, localStorage, {
  mergeDefaults: true,
})

export default token

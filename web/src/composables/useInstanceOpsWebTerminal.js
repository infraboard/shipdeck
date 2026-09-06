import { computed, nextTick, onBeforeUnmount, ref, unref } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import { instanceOpsWsUrl } from '@/api/instanceOps'

/** @typedef {'idle'|'connecting'|'connected'|'disconnected'|'error'} InstanceOpsConnStatus */

/**
 * WebSocket + xterm 会话（实例 shell / logs）
 * @param {{ instanceId: import('vue').MaybeRefOrGetter<string>, mode: import('vue').MaybeRefOrGetter<string> }} options
 */
export function useInstanceOpsWebTerminal(options) {
  const containerRef = ref(null)

  /** @type {import('vue').Ref<InstanceOpsConnStatus>} */
  const status = ref('idle')
  const errorMessage = ref('')
  const connectedAt = ref(null)

  const instanceIdRef = computed(() => String(unref(options.instanceId) || ''))
  const modeRef = computed(() => unref(options.mode) || 'logs')

  let term = null
  let fitAddon = null
  let resizeObserver = null
  let ws = null
  let disposed = false
  let userDisconnected = false

  const isShell = computed(() => modeRef.value === 'shell')
  const isConnected = computed(() => status.value === 'connected')
  const isConnecting = computed(() => status.value === 'connecting')

  const statusLabel = computed(() => {
    const map = {
      idle: '未连接',
      connecting: '连接中',
      connected: '已连接',
      disconnected: '已断开',
      error: '连接失败',
    }
    return map[status.value] || status.value
  })

  const statusColor = computed(() => {
    const map = {
      idle: 'gray',
      connecting: 'arcoblue',
      connected: 'green',
      disconnected: 'gray',
      error: 'red',
    }
    return map[status.value] || 'gray'
  })

  const canDisconnect = computed(() => status.value === 'connected' || status.value === 'connecting')
  const canReconnect = computed(
    () => status.value === 'disconnected' || status.value === 'error' || status.value === 'idle',
  )

  const fit = () => {
    if (!term || !fitAddon || !containerRef.value) return
    try {
      fitAddon.fit()
      if (isShell.value && ws?.readyState === WebSocket.OPEN) {
        const dims = fitAddon.proposeDimensions()
        if (dims) {
          ws.send(JSON.stringify({ type: 'resize', cols: dims.cols, rows: dims.rows }))
        }
      }
    } catch {
      // ignore zero-size panel
    }
  }

  const teardown = () => {
    disposed = true
    resizeObserver?.disconnect()
    resizeObserver = null
    if (ws) {
      ws.onclose = null
      ws.onerror = null
      ws.onmessage = null
      ws.onopen = null
      try {
        ws.close()
      } catch {
        // ignore
      }
      ws = null
    }
    term?.dispose()
    term = null
    fitAddon = null
    connectedAt.value = null
  }

  const writeln = (text) => {
    if (term && !disposed) term.writeln(text)
  }

  const ensureTerminal = async () => {
    await nextTick()
    if (!containerRef.value || term) return

    term = new Terminal({
      convertEol: !isShell.value,
      disableStdin: !isShell.value,
      cursorBlink: isShell.value,
      fontSize: 12,
      lineHeight: 1.35,
      fontFamily:
        'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace',
      theme: {
        background: '#0f172a',
        foreground: '#e2e8f0',
        cursor: '#e2e8f0',
        selectionBackground: '#334155',
      },
      scrollback: 10000,
    })
    fitAddon = new FitAddon()
    term.loadAddon(fitAddon)
    term.open(containerRef.value)

    if (isShell.value) {
      term.onData((data) => {
        if (ws?.readyState === WebSocket.OPEN) ws.send(data)
      })
    }

    resizeObserver = new ResizeObserver(() => fit())
    resizeObserver.observe(containerRef.value)
    fit()
  }

  const connect = async () => {
    if (!instanceIdRef.value) {
      status.value = 'error'
      errorMessage.value = '缺少实例 ID'
      return
    }
    if (status.value === 'connecting') return

    userDisconnected = false
    errorMessage.value = ''
    status.value = 'connecting'
    disposed = false

    teardown()
    disposed = false
    status.value = 'connecting'

    await ensureTerminal()
    if (!containerRef.value) {
      status.value = 'error'
      errorMessage.value = '终端容器未就绪'
      return
    }

    const channel = isShell.value ? 'exec' : 'logs'
    const query = isShell.value ? '' : '?tail=300&follow=true'
    ws = new WebSocket(instanceOpsWsUrl(instanceIdRef.value, channel) + query)
    ws.binaryType = 'arraybuffer'

    ws.onopen = () => {
      if (disposed) return
      status.value = 'connected'
      connectedAt.value = new Date()
      writeln('\x1b[90m已连接，等待输出…\x1b[0m')
      fit()
    }

    ws.onmessage = (ev) => {
      if (disposed || !term) return
      if (typeof ev.data === 'string') {
        if (ev.data.startsWith('ERROR:')) {
          writeln(`\x1b[31m${ev.data}\x1b[0m`)
        } else {
          term.write(ev.data)
        }
        return
      }
      if (ev.data instanceof ArrayBuffer) {
        term.write(new Uint8Array(ev.data))
      }
    }

    ws.onerror = () => {
      if (disposed || userDisconnected) return
      status.value = 'error'
      errorMessage.value = 'WebSocket 连接失败'
      writeln('\x1b[31mWebSocket 连接失败\x1b[0m')
    }

    ws.onclose = () => {
      if (disposed) return
      connectedAt.value = null
      if (userDisconnected) {
        status.value = 'disconnected'
        writeln('\x1b[90m连接已断开\x1b[0m')
        return
      }
      if (status.value !== 'error') {
        status.value = 'disconnected'
        writeln('\x1b[90m连接已关闭\x1b[0m')
      }
    }

    fit()
  }

  const disconnect = () => {
    userDisconnected = true
    if (ws) {
      try {
        ws.close()
      } catch {
        // ignore
      }
      ws = null
    }
    status.value = 'disconnected'
    connectedAt.value = null
    writeln('\x1b[90m已手动断开连接\x1b[0m')
  }

  const reconnect = async () => {
    term?.reset()
    await connect()
  }

  onBeforeUnmount(() => {
    userDisconnected = true
    teardown()
    status.value = 'idle'
  })

  return {
    containerRef,
    status,
    statusLabel,
    statusColor,
    errorMessage,
    connectedAt,
    isConnected,
    isConnecting,
    canDisconnect,
    canReconnect,
    connect,
    disconnect,
    reconnect,
    fit,
  }
}

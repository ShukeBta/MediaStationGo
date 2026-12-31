import { pollStatus } from './pollStatus'
import { useEffect, useRef, useState } from 'react'
import { Loader2, QrCode } from 'lucide-react'
import toast from 'react-hot-toast'

import { cloudAPI, type QRSession, type StorageType } from '../api/storage_config'

interface QRLoginPanelProps {
  type: StorageType
  onCookie: (cookie: string) => void
}

export function QRLoginPanel({ type, onCookie }: QRLoginPanelProps) {
  const [sess, setSess] = useState<QRSession | null>(null)
  const [state, setState] = useState<string>('')
  const [busy, setBusy] = useState(false)

  const pending = useRef<AbortController | null>(null)
  const stopPoll = useRef<(() => void) | null>(null)
  const callback = useRef(onCookie)
  useEffect(() => { callback.current = onCookie }, [onCookie])
  useEffect(() => () => pending.current?.abort(), [])

  useEffect(() => {
    if (!sess) return
    const poll = pollStatus(
      signal => cloudAPI.qrPoll(type, sess, signal),
      st => {
        setState(st.state)
        if (st.state === 'confirmed' && st.cookie) {
          poll.stop()
          setSess(null)
          callback.current(st.cookie)
          toast.success('扫码登录成功,Cookie 已填入,请点击保存')
        } else if (st.state === 'expired') {
          poll.stop()
          setSess(null)
          toast.error('二维码已过期,请重新获取')
        }
      },
      () => setState('retrying'),
      2000, 2000,
    )
    stopPoll.current = poll.stop
    return poll.stop
  }, [sess, type])

  const start = async () => {
    stopPoll.current?.()
    setSess(null)
    pending.current?.abort()
    const controller = new AbortController()
    pending.current = controller
    setBusy(true)
    try {
      const nextSession = await cloudAPI.qrStart(type, controller.signal)
      if (controller.signal.aborted) return
      setSess(nextSession)
      setState('waiting')
    } catch (err: unknown) {
      if (controller.signal.aborted) return
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error ?? '获取二维码失败'
      toast.error(msg)
    } finally {
      if (!controller.signal.aborted) setBusy(false)
    }
  }

  return (
    <div className="rounded-lg border border-gray-200 p-3">
      <button
        type="button"
        onClick={start}
        disabled={busy}
        className="flex items-center gap-2 rounded-lg border border-gray-200 px-3 py-2 text-sm text-ink-100 hover:bg-gray-50"
      >
        {busy ? <Loader2 size={14} className="animate-spin" /> : <QrCode size={14} />}
        使用 115 App 扫码登录
      </button>
      {sess && (
        <div className="mt-3 flex items-center gap-3">
          <img src={sess.qr_image_url} alt="115 QR" className="h-40 w-40 rounded bg-white p-1" />
          <span className="text-sm text-ink-50">
            {state === 'retrying' ? '暂时无法读取扫码状态，正在重试…' : state === 'scanned' ? '已扫描,请在手机上确认登录…' : '请使用 115 手机 App 扫描二维码…'}
          </span>
        </div>
      )}
    </div>
  )
}

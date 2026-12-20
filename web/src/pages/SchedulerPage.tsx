import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { Clock, Play } from 'lucide-react'

import { schedulerAPI, type JobStatus } from '../api/scheduler'
import { pollSchedulerStatus } from './schedulerStatusPoll'
import { StartupProgress, useStartupStatus } from './StartupProgress'

const jobLabels: Record<string, string> = {
  douban_enrichment: '豆瓣评分与详情补齐',
  tmdb_episode_recheck: 'TMDb 季集复查（按播出时间分档）',
  tmdb_snapshot_backfill: 'TMDb 原始快照补全',
}

export function SchedulerPage() {
  const startup = useStartupStatus()
  const [jobs, setJobs] = useState<JobStatus[] | null>(null)
  const [statusError, setStatusError] = useState(false)
  const [submitting, setSubmitting] = useState<Set<string>>(() => new Set())
  const [awaitingStatus, setAwaitingStatus] = useState<Set<string>>(() => new Set())
  const pending = useRef(new Set<string>())
  const refresh = useRef<(() => Promise<void>) | null>(null)

  useEffect(() => {
    const poll = pollSchedulerStatus(schedulerAPI.status, snapshot => {
      setJobs(snapshot)
      setAwaitingStatus(names => names.size ? new Set() : names)
      setStatusError(false)
    }, () => setStatusError(true))
    refresh.current = poll.refresh
    return () => { refresh.current = null; poll.stop() }
  }, [])

  const ready = startup.status?.state === 'ready' && !startup.error
  const statusErrorID = 'scheduler-status-error'
  const isBlocked = (job: JobStatus) => submitting.has(job.name) || awaitingStatus.has(job.name) || job.running || !ready || statusError
  const runNow = async (job: JobStatus) => {
    // aria-disabled keeps the focused control in place. This guard blocks activation.
    if (isBlocked(job) || pending.current.has(job.name)) return
    pending.current.add(job.name)
    setSubmitting(new Set(pending.current))
    try {
      await schedulerAPI.run(job.name)
      if (!refresh.current) return
      // A 202 only confirms acceptance, not completion. The next GET is authoritative.
      toast.success(`${jobLabels[job.name] || job.name} 已提交到后台`)
    } catch (err: unknown) {
      if (!refresh.current) return
      const message = (err as { response?: { data?: { error?: string } } })?.response?.data?.error
      toast.error(message || '未能确认任务是否已提交，请核对状态后再试')
    } finally {
      pending.current.delete(job.name)
      if (refresh.current) {
        setSubmitting(new Set(pending.current))
        // Re-read after success, a conflict, or a lost reply; never retry the POST automatically.
        setAwaitingStatus(names => new Set(names).add(job.name))
        void refresh.current()
      }
    }
  }

  return (
    <div className="space-y-6">
      <header className="flex items-center gap-3">
        <Clock aria-hidden="true" className="h-6 w-6 shrink-0 text-brand-500" />
        <div>
          <h1 className="font-display text-3xl font-bold text-ink-600">定时任务</h1>
          <p className="text-sm text-ink-50">
            状态每 5 秒自动刷新。查看进度与结果请前往<Link className="text-[color:var(--app-brand-text)] underline" to="/tasks">系统任务</Link>。
          </p>
        </div>
      </header>

      <StartupProgress {...startup} />

      <div className="glass-panel space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-x-3">
          <div className="min-w-0 text-sm">
            {statusError && (
              <p id={statusErrorID} role="alert" className="border-l-2 border-[color:var(--app-accent)] pl-2 text-ink-100">
                {jobs === null ? '暂时无法读取任务状态。' : '状态刷新失败，当前显示上次读取的结果。'}
              </p>
            )}
            {jobs === null && !statusError && <p role="status">正在读取任务状态…</p>}
            {jobs?.length === 0 && <p>暂无已注册的定时任务。</p>}
          </div>
          <button
            type="button"
            className="min-h-11 rounded-lg px-2 text-sm text-[color:var(--app-brand-text)] underline lg:min-h-8"
            onClick={() => void refresh.current?.()}
          >
            重新读取状态
          </button>
        </div>
        {jobs && jobs.length > 0 && <table className="w-full table-fixed text-left text-sm">
          <caption className="sr-only">定时任务状态</caption>
          <thead className="text-xs uppercase tracking-wider text-ink-100">
            <tr>
              <th scope="col" className="py-2 lg:w-[26%]">任务</th>
              <th scope="col" className="hidden lg:table-cell lg:w-[12%]">间隔</th>
              <th scope="col" className="hidden lg:table-cell lg:w-[20%]">上次结束</th>
              <th scope="col" className="hidden lg:table-cell">上次错误</th>
              <th scope="col" className="w-24 text-right lg:w-[15%]">操作</th>
            </tr>
          </thead>
          <tbody>
            {jobs.map((job) => {
              const label = jobLabels[job.name] || job.name
              const lastRun = job.last_run && new Date(job.last_run).getFullYear() > 2000
                ? new Date(job.last_run).toLocaleString()
                : '尚无记录'
              const lastError = job.last_err || '—'
              const sending = submitting.has(job.name)
              const checking = awaitingStatus.has(job.name)
              const blocked = isBlocked(job)
              const action = sending ? '正在提交…' : checking ? '核对状态中' : job.running ? '运行中' : '立即运行'
              return (
                <tr key={job.name} className="border-t border-gray-200 align-top">
                  <th scope="row" aria-label={label} className="py-2 pr-2 font-normal [overflow-wrap:anywhere]">
                    <span className="font-medium text-ink-600">{label}</span>
                    <dl className="mt-1 space-y-1 text-xs text-ink-100 lg:hidden">
                      <div><dt className="inline">间隔：</dt><dd className="inline">{job.interval}</dd></div>
                      <div><dt className="inline">上次结束：</dt><dd className="inline">{lastRun}</dd></div>
                      <div><dt className="inline">上次错误：</dt><dd className="inline text-ink-100">{lastError}</dd></div>
                    </dl>
                  </th>
                  <td className="hidden py-2 pr-2 text-ink-100 [overflow-wrap:anywhere] lg:table-cell">{job.interval}</td>
                  <td className="hidden py-2 pr-2 text-ink-50 [overflow-wrap:anywhere] lg:table-cell">{lastRun}</td>
                  <td className="hidden py-2 pr-2 text-ink-100 [overflow-wrap:anywhere] lg:table-cell">{lastError}</td>
                  <td className="py-2 text-right">
                    <button
                      type="button"
                      onClick={() => void runNow(job)}
                      aria-disabled={blocked}
                      aria-label={`${action}：${label}`}
                      aria-describedby={statusError ? statusErrorID : undefined}
                      className="inline-flex min-h-11 items-center gap-1 rounded-lg border border-primary-400/40 px-2 text-xs text-[color:var(--app-brand-text)] hover:bg-[color:var(--app-hover)] aria-disabled:cursor-not-allowed aria-disabled:bg-[color:var(--app-panel-soft)] aria-disabled:text-[color:var(--app-subtle)] lg:min-h-8"
                    >
                      <Play size={12} aria-hidden="true" className="shrink-0" /> {action}
                    </button>
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>}
      </div>
    </div>
  )
}
